package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/moonlander101/c8-workspace/internal/domain"
	"github.com/moonlander101/c8-workspace/internal/ports"
)

type chatClientStub struct {
	ensureProfile       func(context.Context, string, string, string) error
	initializeWorkspace func(context.Context, string, string, string) error
}

func (s chatClientStub) EnsureWorkspaceProfile(ctx context.Context, workspaceID, userID, username string) error {
	return s.ensureProfile(ctx, workspaceID, userID, username)
}

func (s chatClientStub) InitializeWorkspace(ctx context.Context, workspaceID, ownerID, ownerUsername string) error {
	return s.initializeWorkspace(ctx, workspaceID, ownerID, ownerUsername)
}

type workspaceRepositoryStub struct {
	ports.WorkspaceRepository
	workspace *domain.Workspace
	err       error
}

func (r workspaceRepositoryStub) FindByID(context.Context, string) (*domain.Workspace, error) {
	return r.workspace, r.err
}

func TestGetWorkspaceErrorPropagation(t *testing.T) {
	repositoryFailure := errors.New("classified repository failure")
	for _, tt := range []struct {
		name string
		repo workspaceRepositoryStub
		want error
	}{
		{"missing", workspaceRepositoryStub{}, domain.ErrWorkspaceNotFound},
		{"repository", workspaceRepositoryStub{err: repositoryFailure}, repositoryFailure},
		{"found", workspaceRepositoryStub{workspace: &domain.Workspace{ID: "workspace-1"}}, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			service := NewWorkspaceService(tt.repo, nil, nil, nil, nil)
			workspace, err := service.GetWorkspace(context.Background(), "workspace-1")
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
			if tt.want == nil && workspace.ID != "workspace-1" {
				t.Fatalf("result changed: %+v", workspace)
			}
		})
	}
}

func TestWorkspaceCommandsRejectInvalidIconInput(t *testing.T) {
	workspace := &domain.Workspace{ID: "team", OwnerID: "owner"}
	owner := ports.User{ID: workspace.OwnerID}
	service := NewWorkspaceService(workspaceRepositoryStub{workspace: workspace}, nil, nil, nil, nil)
	image := &ports.WorkspaceFile{Data: []byte("\x89PNG\r\n\x1a\n")}
	color, empty := "#3B82F6", ""

	for _, tt := range []struct {
		name string
		icon ports.WorkspaceIconInput
		want error
	}{
		{"upload and preset", ports.WorkspaceIconInput{Upload: image, PresetURN: domain.IconStar}, domain.ErrIconMutuallyExclusive},
		{"upload and background", ports.WorkspaceIconInput{Upload: image, BackgroundColor: &color}, domain.ErrIconColorNeedsPreset},
		{"background only", ports.WorkspaceIconInput{BackgroundColor: &color}, domain.ErrIconColorNeedsPreset},
		{"explicit empty background", ports.WorkspaceIconInput{BackgroundColor: &empty}, domain.ErrIconColorNeedsPreset},
		{"unknown preset", ports.WorkspaceIconInput{PresetURN: "urn:icon:unknown"}, domain.ErrInvalidIconURN},
		{"empty icon change", ports.WorkspaceIconInput{}, domain.ErrIconRequired},
	} {
		t.Run(tt.name, func(t *testing.T) {
			create := ports.CreateWorkspaceCommand{Name: "Team", Icon: &tt.icon}
			if _, err := service.CreateWorkspace(t.Context(), owner, create); !errors.Is(err, tt.want) {
				t.Errorf("create error = %v, want %v", err, tt.want)
			}
			update := ports.UpdateWorkspaceSettingsCommand{Icon: &tt.icon}
			if _, err := service.UpdateWorkspaceSettings(t.Context(), owner, workspace.ID, update); !errors.Is(err, tt.want) {
				t.Errorf("update error = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestUpdateWorkspaceSettingsRejectsExplicitEmptyAccess(t *testing.T) {
	workspace := &domain.Workspace{ID: "team", OwnerID: "owner"}
	service := NewWorkspaceService(workspaceRepositoryStub{workspace: workspace}, nil, nil, nil, nil)
	cmd := ports.UpdateWorkspaceSettingsCommand{Access: new(string)}
	if _, err := service.UpdateWorkspaceSettings(t.Context(), ports.User{ID: workspace.OwnerID}, workspace.ID, cmd); !errors.Is(err, domain.ErrInvalidAccess) {
		t.Fatalf("update error = %v, want %v", err, domain.ErrInvalidAccess)
	}
}

type settingsRepositoryStub struct {
	workspaceRepositoryStub
	changes *domain.WorkspaceSettingsChanges
	media   []ports.MediaFile
}

func (r *settingsRepositoryStub) UpdateSettings(_ context.Context, _, _ string, changes domain.WorkspaceSettingsChanges, media []ports.MediaFile) (*domain.Workspace, error) {
	r.changes, r.media = &changes, media
	return r.workspace, nil
}

type settingsMediaStoreStub struct {
	ports.MediaPort
	paths []string
}

func (s *settingsMediaStoreStub) UploadMedia(_ context.Context, _ string, _ []byte, name string) (string, error) {
	s.paths = append(s.paths, name)
	return name, nil
}

func TestUpdateWorkspaceSettingsStagesBothImagesBeforeWriting(t *testing.T) {
	workspace := &domain.Workspace{ID: "team", OwnerID: "owner"}
	repo := &settingsRepositoryStub{workspaceRepositoryStub: workspaceRepositoryStub{workspace: workspace}}
	store := &settingsMediaStoreStub{}
	service := NewWorkspaceService(repo, nil, store, nil, nil)
	owner := ports.User{ID: workspace.OwnerID}
	access := domain.AccessPublic
	png := &ports.WorkspaceFile{Name: "image.png", Data: []byte("\x89PNG\r\n\x1a\n")}
	cmd := ports.UpdateWorkspaceSettingsCommand{
		Access: &access,
		Banner: png,
		Icon:   &ports.WorkspaceIconInput{Upload: &ports.WorkspaceFile{Name: "invalid.png", Data: []byte("plain text")}},
	}

	if _, err := service.UpdateWorkspaceSettings(t.Context(), owner, workspace.ID, cmd); !errors.Is(err, domain.ErrUnsupportedFileType) {
		t.Fatalf("invalid image error = %v", err)
	}
	if len(store.paths) != 0 || repo.changes != nil {
		t.Fatal("part of the settings was written before both images were validated")
	}

	cmd.Icon.Upload = png
	if _, err := service.UpdateWorkspaceSettings(t.Context(), owner, workspace.ID, cmd); err != nil {
		t.Fatal(err)
	}
	if repo.changes == nil || repo.changes.BannerID == nil || repo.changes.Icon == nil || repo.changes.Access == nil || len(repo.media) != 2 {
		t.Fatalf("settings = %+v, media = %+v", repo.changes, repo.media)
	}
	if *repo.changes.Access != domain.AccessPublic || *repo.changes.BannerID != repo.media[0].ID ||
		repo.changes.Icon.Ref != repo.media[1].ID || repo.changes.Icon.Type != domain.IconTypeUpload {
		t.Fatalf("settings references do not match the uploads: %+v", repo.changes)
	}
	for i, prefix := range []string{"workspace_banners_", "workspace_icons_"} {
		file := repo.media[i]
		if file.WorkspaceID != workspace.ID || !strings.HasPrefix(file.Path, prefix) || !strings.HasSuffix(file.Path, ".png") {
			t.Fatalf("media %d = %+v", i, file)
		}
	}
}
