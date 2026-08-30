package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/moonlander101/c8-chat/internal/domain"
	"github.com/moonlander101/c8-chat/internal/ports"
	"github.com/moonlander101/c8-common/upload"
)

const chatMediaBucket = "chat_media"

func (s *ChatService) UploadMedia(ctx context.Context, req ports.UploadMediaCommand) (ports.UploadMediaResponse, error) {
	if req.ServerID == "" || req.ChannelID == "" || len(req.File.Data) == 0 {
		return ports.UploadMediaResponse{}, domain.ErrInvalidInput
	}

	isMember, err := s.workspaceProvider.IsUserInServer(ctx, req.UserID, req.ServerID)
	if err != nil {
		return ports.UploadMediaResponse{}, err
	}
	if !isMember {
		return ports.UploadMediaResponse{}, domain.ErrNotMember
	}

	channelServerID, err := s.repo.GetChannelServerID(ctx, req.ChannelID)
	if err != nil {
		return ports.UploadMediaResponse{}, err
	}
	if channelServerID == "" {
		return ports.UploadMediaResponse{}, domain.ErrChannelNotFound
	}
	if channelServerID != req.ServerID {
		return ports.UploadMediaResponse{}, domain.ErrChannelNotInServer
	}

	if len(req.File.Data) > upload.MaxImageUploadBytes {
		return ports.UploadMediaResponse{}, domain.ErrMediaTooLarge
	}

	ext, ok := upload.DetectImageType(req.File.Data)
	if !ok || !domain.AllowedImageTypes[ext] {
		return ports.UploadMediaResponse{}, domain.ErrUnsupportedFileType
	}

	mediaID := uuid.NewString()
	path := req.ServerID + "/" + req.ChannelID + "/" + mediaID + ext

	_, err = s.mediaStore.UploadMedia(ctx, chatMediaBucket, req.File.Data, path)
	if err != nil {
		return ports.UploadMediaResponse{}, err
	}

	mediaFile := &ports.MediaFile{
		ID:        mediaID,
		Bucket:    chatMediaBucket,
		Path:      path,
		Type:      ext,
		ServerID:  req.ServerID,
		ChannelID: req.ChannelID,
		SenderID:  req.UserID,
		CreatedAt: time.Now(),
	}
	if err := s.mediaRepo.Save(ctx, mediaFile); err != nil {
		return ports.UploadMediaResponse{}, err
	}

	return ports.UploadMediaResponse{MediaID: mediaID}, nil
}

func (s *ChatService) GetMediaURL(ctx context.Context, req ports.GetMediaCommand) (string, error) {
	mediaFile, err := s.mediaRepo.FindByID(ctx, req.MediaID)
	if err != nil {
		return "", err
	}
	if mediaFile == nil {
		return "", domain.ErrMediaNotFound
	}

	isMember, err := s.workspaceProvider.IsUserInServer(ctx, req.UserID, mediaFile.ServerID)
	if err != nil {
		return "", err
	}
	if !isMember {
		return "", domain.ErrNotMember
	}

	return s.mediaStore.GetMedia(ctx, mediaFile.Bucket, mediaFile.Path, 300)
}
