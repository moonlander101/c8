package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/moonlander101/c8-common/upload"
	"github.com/moonlander101/c8-workspace/internal/domain"
	"github.com/moonlander101/c8-workspace/internal/ports"
)

func (s *WorkspaceService) UpdateWorkspaceSettings(ctx context.Context, user ports.User, workspaceID string, cmd ports.UpdateWorkspaceSettingsCommand) (*domain.Workspace, error) {
	if user.ID == "" || user.Type == ports.UserTypeServiceAccount {
		return nil, domain.ErrForbidden
	}
	if workspaceID == "" {
		return nil, domain.ErrInvalidInput
	}
	workspace, err := s.GetWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	if workspace.OwnerID != user.ID {
		return nil, domain.ErrForbidden
	}
	if cmd.Access != nil {
		if err := domain.ValidateWorkspaceAccess(*cmd.Access); err != nil {
			return nil, err
		}
	}
	if cmd.Banner != nil && cmd.RemoveBanner {
		return nil, domain.ErrInvalidInput
	}

	if cmd.Description == nil && cmd.Access == nil && cmd.Banner == nil && !cmd.RemoveBanner && cmd.Icon == nil {
		return nil, domain.ErrInvalidInput
	}

	changes := domain.WorkspaceSettingsChanges{Description: cmd.Description, Access: cmd.Access}
	if cmd.Banner != nil || cmd.RemoveBanner {
		changes.BannerID = new(string)
	}
	var iconRef *string
	var iconFile *ports.WorkspaceFile
	if cmd.Icon != nil {
		icon, err := workspaceIcon(*cmd.Icon)
		if err != nil {
			return nil, err
		}
		changes.Icon = &icon
		iconRef = &icon.Ref
		iconFile = cmd.Icon.Upload
	}
	uploads, err := workspaceImageUploads(cmd.Banner, iconFile, changes.BannerID, iconRef)
	if err != nil {
		return nil, err
	}
	media, err := s.uploadWorkspaceImages(ctx, workspaceID, uploads)
	if err != nil {
		return nil, err
	}
	return s.repo.UpdateSettings(ctx, workspaceID, user.ID, changes, media)
}

func workspaceIcon(input ports.WorkspaceIconInput) (domain.WorkspaceIcon, error) {
	hasUpload := input.Upload != nil
	if err := domain.ValidateWorkspaceIcon(hasUpload, input.PresetURN, input.BackgroundColor != nil); err != nil {
		return domain.WorkspaceIcon{}, err
	}
	if hasUpload {
		return domain.WorkspaceIcon{Type: domain.IconTypeUpload}, nil
	}
	icon := domain.WorkspaceIcon{Type: domain.IconTypePreset, Ref: input.PresetURN}
	if input.BackgroundColor != nil {
		icon.BackgroundColor = *input.BackgroundColor
	}
	return icon, nil
}

type workspaceImageUpload struct {
	file      *ports.WorkspaceFile
	prefix    string
	reference *string
	extension string
}

func workspaceImageUploads(banner, icon *ports.WorkspaceFile, bannerID, iconRef *string) ([]workspaceImageUpload, error) {
	uploads := []workspaceImageUpload{
		{file: banner, prefix: "workspace_banners_", reference: bannerID},
		{file: icon, prefix: "workspace_icons_", reference: iconRef},
	}
	for i := range uploads {
		if uploads[i].file == nil {
			continue
		}
		extension, ok := upload.DetectImageType(uploads[i].file.Data)
		if !ok || !domain.AllowedImageTypes[extension] {
			return nil, domain.ErrUnsupportedFileType
		}
		uploads[i].extension = extension
	}
	return uploads, nil
}

func (s *WorkspaceService) uploadWorkspaceImages(ctx context.Context, workspaceID string, uploads []workspaceImageUpload) ([]ports.MediaFile, error) {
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
	return media, nil
}
