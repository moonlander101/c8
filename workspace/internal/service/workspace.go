package service

import (
	"context"
	"log"
	"strings"

	"github.com/google/uuid"
	"github.com/moonlander101/c8-common/upload"
	"github.com/moonlander101/c8-workspace/internal/domain"
	"github.com/moonlander101/c8-workspace/internal/ports"
)

func validateImageType(data []byte) (string, error) {
	ext, ok := upload.DetectImageType(data)
	if !ok || !domain.AllowedImageTypes[ext] {
		return "", domain.ErrUnsupportedFileType
	}
	return ext, nil
}

type WorkspaceService struct {
	repo       ports.WorkspaceRepository
	mediaRepo  ports.MediaRepository
	mediaStore ports.MediaPort
	usernames  ports.UsernameProvider
	chat       ports.ChatClient
}

func NewWorkspaceService(repo ports.WorkspaceRepository, mediaRepo ports.MediaRepository, mediaStore ports.MediaPort,
	usernames ports.UsernameProvider, chat ports.ChatClient) *WorkspaceService {
	return &WorkspaceService{
		repo:       repo,
		mediaRepo:  mediaRepo,
		mediaStore: mediaStore,
		usernames:  usernames,
		chat:       chat,
	}
}

func (s *WorkspaceService) CreateWorkspace(ctx context.Context, user ports.User, cmd ports.CreateWorkspaceCommand) (*domain.Workspace, error) {
	if strings.TrimSpace(cmd.Name) == "" || strings.TrimSpace(user.ID) == "" {
		return nil, domain.ErrNameRequired
	}
	if user.Type == ports.UserTypeServiceAccount {
		return nil, domain.ErrForbidden
	}
	if cmd.Access != domain.AccessPublic && cmd.Access != domain.AccessPrivate {
		return nil, domain.ErrInvalidAccess
	}
	if cmd.Metadata.Icon == nil && cmd.Metadata.IconURN == "" {
		return nil, domain.ErrIconRequired
	}
	if cmd.Metadata.Icon != nil && cmd.Metadata.IconURN != "" {
		return nil, domain.ErrIconMutuallyExclusive
	}
	if cmd.Metadata.IconURN != "" && !domain.IsValidIcon(cmd.Metadata.IconURN) {
		return nil, domain.ErrInvalidIconURN
	}

	metadata := domain.WorkSpaceMetadata{
		Description: cmd.Metadata.Description,
		Categories:  cmd.Metadata.Categories,
	}
	if cmd.Metadata.Icon != nil {
		metadata.IconType = domain.IconTypeUpload
	} else {
		metadata.IconType = domain.IconTypePreset
		metadata.IconRef = cmd.Metadata.IconURN
		metadata.IconBackgroundColor = cmd.Metadata.IconBackgroundColor
	}

	uploads := []struct {
		file      *ports.WorkspaceFile
		prefix    string
		reference *string
		extension string
	}{
		{file: cmd.Metadata.Banner, prefix: "workspace_banners_", reference: &metadata.BannerID},
		{file: cmd.Metadata.Icon, prefix: "workspace_icons_", reference: &metadata.IconRef},
	}
	for i := range uploads {
		if uploads[i].file == nil {
			continue
		}
		extension, err := validateImageType(uploads[i].file.Data)
		if err != nil {
			return nil, err
		}
		uploads[i].extension = extension
	}
	ownerUsername, err := s.usernames.GetUsername(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(ownerUsername) == "" {
		return nil, domain.ErrAuthProvider
	}

	workspaceID := uuid.NewString()
	var media []ports.MediaFile
	const bucket = "workspace-metadata"
	for _, upload := range uploads {
		if upload.file == nil {
			continue
		}
		path, err := s.mediaStore.UploadMedia(ctx, bucket, upload.file.Data, upload.prefix+uuid.NewString()+upload.extension)
		if err != nil {
			return nil, err
		}
		id := uuid.NewString()
		*upload.reference = id
		media = append(media, ports.MediaFile{ID: id, Bucket: bucket, Path: path, Type: upload.extension, WorkspaceID: workspaceID})
	}

	workspace := &domain.Workspace{
		ID:                 workspaceID,
		Name:               cmd.Name,
		Metadata:           metadata,
		OwnerID:            user.ID,
		Access:             cmd.Access,
		ProvisioningStatus: domain.StatusPending,
	}
	if err := s.repo.CreatePending(ctx, workspace, ownerUsername, media); err != nil {
		return nil, err
	}
	return workspace, nil
}

func (s *WorkspaceService) GetProvisioningStatus(ctx context.Context, user ports.User, workspaceID string) (domain.Status, error) {
	if user.ID == "" || user.Type == ports.UserTypeServiceAccount || workspaceID == "" {
		return "", domain.ErrWorkspaceNotFound
	}
	return s.repo.FindProvisioningStatus(ctx, workspaceID, user.ID)
}

func (s *WorkspaceService) AddMember(ctx context.Context, user ports.User, cmd ports.AddMemberCommand) error {
	if cmd.UserID == "" || cmd.WorkspaceID == "" {
		log.Println("Invalid input")
		return domain.ErrInvalidInput
	}

	if cmd.Role == "" {
		cmd.Role = domain.RoleMember
	}

	workspace, err := s.repo.FindByID(ctx, cmd.WorkspaceID)
	if err != nil {
		return err
	}
	if workspace == nil {
		return domain.ErrWorkspaceNotFound
	}

	if workspace.OwnerID != user.ID {
		log.Printf("Unauthorized: user %s is not the owner of workspace %s", user.ID, cmd.WorkspaceID)
		return domain.ErrUnauthorized
	}

	member := &domain.Member{
		UserID:      cmd.UserID,
		WorkspaceID: cmd.WorkspaceID,
		Role:        cmd.Role,
		Status:      domain.StatusActive,
	}

	return s.repo.AddMember(ctx, member)
}

func (s *WorkspaceService) GetWorkspaceDetails(ctx context.Context, user ports.User, workspaceID string) (*ports.WorkspaceDetailsResult, error) {
	workspace, err := s.repo.FindByID(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	if workspace == nil {
		return nil, domain.ErrWorkspaceNotFound
	}

	isMember, err := s.repo.IsMember(ctx, workspaceID, user.ID)
	if err != nil {
		return nil, err
	}
	if !isMember {
		return nil, domain.ErrAccessDenied
	}

	var bannerRef string
	if workspace.Metadata.BannerID != "" {
		url, err := s.GetMediaURL(ctx, user, workspace.Metadata.BannerID)
		if err != nil {
			log.Printf("failed to resolve banner URL for workspace %s: %v", workspaceID, err)
		} else {
			bannerRef = url
		}
	}

	return &ports.WorkspaceDetailsResult{
		ID:        workspace.ID,
		BannerRef: bannerRef,
	}, nil
}

func (s *WorkspaceService) GetWorkspace(ctx context.Context, id string) (*domain.Workspace, error) {
	workspace, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if workspace == nil {
		return nil, domain.ErrWorkspaceNotFound
	}

	return workspace, nil
}

func (s *WorkspaceService) GetMediaURL(ctx context.Context, user ports.User, mediaID string) (string, error) {
	mediaFile, err := s.mediaRepo.FindByID(ctx, mediaID)
	if err != nil {
		return "", err
	}
	if mediaFile == nil {
		return "", domain.ErrMediaNotFound
	}
	if mediaFile.WorkspaceID != "" {
		workspace, err := s.repo.FindByID(ctx, mediaFile.WorkspaceID)
		if err != nil {
			return "", err
		}
		if workspace == nil {
			return "", domain.ErrMediaNotFound
		}
	}

	signedURL, err := s.mediaStore.GetMedia(ctx, mediaFile.Bucket, mediaFile.Path, 300)
	if err != nil {
		return "", err
	}

	return signedURL, nil
}

func (s *WorkspaceService) GetAllPublicWorkspaces(ctx context.Context, user ports.User, query ports.PaginatedQuery) ([]*domain.Workspace, error) {
	limit := query.PageSize
	skip := query.Page * query.PageSize

	workspaces, err := s.repo.GetAllPublic(ctx, limit, skip)
	if err != nil {
		return nil, err
	}

	return workspaces, nil
}

func (s *WorkspaceService) GetWorkspacesByUserID(ctx context.Context, user ports.User, targetUserID string, query ports.PaginatedQuery) ([]*domain.Workspace, error) {
	if user.Type != ports.UserTypeServiceAccount && user.ID != targetUserID {
		return nil, domain.ErrForbidden
	}

	limit := query.PageSize
	skip := query.Page * query.PageSize

	workspaces, err := s.repo.FindByUserID(ctx, targetUserID, limit, skip)
	if err != nil {
		return nil, err
	}

	return workspaces, nil
}

func (s *WorkspaceService) IsMember(ctx context.Context, user ports.User, workspaceID, userID string) (bool, error) {
	if workspaceID == "" || userID == "" {
		return false, domain.ErrInvalidInput
	}

	if user.Type != ports.UserTypeServiceAccount && user.ID != userID {
		return false, domain.ErrForbidden
	}

	workspace, err := s.repo.FindByID(ctx, workspaceID)
	if err != nil || workspace == nil {
		return false, err
	}
	return s.repo.IsMember(ctx, workspaceID, userID)
}
