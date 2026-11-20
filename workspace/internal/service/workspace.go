package service

import (
	"context"
	"log"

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
}

func NewWorkspaceService(repo ports.WorkspaceRepository, mediaRepo ports.MediaRepository, mediaStore ports.MediaPort) ports.WorkspaceService {
	return &WorkspaceService{
		repo:       repo,
		mediaRepo:  mediaRepo,
		mediaStore: mediaStore,
	}
}

func (s *WorkspaceService) CreateWorkspace(ctx context.Context, user ports.User, cmd ports.CreateWorkspaceCommand) (*domain.Workspace, error) {
	cmd.OwnerID = user.ID

	if cmd.Access != domain.AccessPublic && cmd.Access != domain.AccessPrivate {
		return nil, domain.ErrInvalidAccess
	}

	workspaceID := uuid.New().String()

	var bannerID string
	if cmd.Metadata.Banner != nil && len(cmd.Metadata.Banner.Data) > 0 {
		bannerExt, err := validateImageType(cmd.Metadata.Banner.Data)
		if err != nil {
			return nil, err
		}

		bannerPath, err := s.mediaStore.UploadMedia(ctx, "workspace-metadata", cmd.Metadata.Banner.Data, "workspace_banners_"+uuid.NewString()+bannerExt)
		if err != nil {
			return nil, err
		}

		bannerID = uuid.New().String()
		if err := s.mediaRepo.Save(ctx, &ports.MediaFile{
			ID:          bannerID,
			Bucket:      "workspace-metadata",
			Path:        bannerPath,
			Type:        bannerExt,
			WorkspaceID: workspaceID,
		}); err != nil {
			return nil, err
		}
	}

	var iconRef string
	var iconType string
	var iconBgColor string

	if cmd.Metadata.Icon != nil && len(cmd.Metadata.Icon.Data) > 0 {
		iconExt, err := validateImageType(cmd.Metadata.Icon.Data)
		if err != nil {
			return nil, err
		}

		iconPath, err := s.mediaStore.UploadMedia(ctx, "workspace-metadata", cmd.Metadata.Icon.Data, "workspace_icons_"+uuid.NewString()+iconExt)
		if err != nil {
			return nil, err
		}

		iconID := uuid.New().String()
		if err := s.mediaRepo.Save(ctx, &ports.MediaFile{
			ID:          iconID,
			Bucket:      "workspace-metadata",
			Path:        iconPath,
			Type:        iconExt,
			WorkspaceID: workspaceID,
		}); err != nil {
			return nil, err
		}

		iconRef = iconID
		iconType = domain.IconTypeUpload
	} else if cmd.Metadata.IconURN != "" {
		if !domain.IsValidIcon(cmd.Metadata.IconURN) {
			return nil, domain.ErrInvalidIconURN
		}
		iconRef = cmd.Metadata.IconURN
		iconType = domain.IconTypePreset
		iconBgColor = cmd.Metadata.IconBackgroundColor
	}

	dMetadata := domain.WorkSpaceMetadata{
		Description:         cmd.Metadata.Description,
		BannerID:            bannerID,
		IconRef:             iconRef,
		IconType:            iconType,
		IconBackgroundColor: iconBgColor,
		Categories:          cmd.Metadata.Categories,
	}

	workspace := &domain.Workspace{
		ID:       workspaceID,
		Name:     cmd.Name,
		Metadata: dMetadata,
		OwnerID:  cmd.OwnerID,
		Access:   cmd.Access,
	}

	if err := s.repo.Create(ctx, workspace); err != nil {
		return nil, err
	}

	return workspace, nil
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

func (s *WorkspaceService) JoinWorkspace(ctx context.Context, user ports.User, workspaceID string) error {
	workspace, err := s.repo.FindByID(ctx, workspaceID)
	if err != nil {
		return err
	}
	if workspace == nil {
		return domain.ErrWorkspaceNotFound
	}

	log.Println("Fetched workspace : ", workspace)
	if workspace.Access != domain.AccessPublic {
		return domain.ErrWorkspaceNotPublic
	}

	isMember, err := s.repo.IsMember(ctx, workspaceID, user.ID)
	if err != nil {
		return err
	}
	if isMember {
		return domain.ErrMemberExists
	}

	member := &domain.Member{
		UserID:      user.ID,
		WorkspaceID: workspaceID,
		Role:        domain.RoleMember,
	}

	return s.repo.AddMember(ctx, member)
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

	return s.repo.IsMember(ctx, workspaceID, userID)
}
