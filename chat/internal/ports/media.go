package ports

import (
	"context"
	"time"
)

type MediaStore interface {
	UploadMedia(ctx context.Context, bucket string, fileData []byte, fileName string) (string, error)
	GetMedia(ctx context.Context, bucket string, path string, expiresIn int) (string, error)
}

type MediaRepository interface {
	Save(ctx context.Context, mediaFile *MediaFile) error
	FindByID(ctx context.Context, id string) (*MediaFile, error)
}

type MediaFile struct {
	ID        string
	Bucket    string
	Path      string
	Type      string
	ServerID  string
	ChannelID string
	SenderID  string
	CreatedAt time.Time
}

type MediaInput struct {
	Name string
	Data []byte
}

type UploadMediaCommand struct {
	ServerID  string
	ChannelID string
	File      MediaInput
	AuthDetails
}

type UploadMediaResponse struct {
	MediaID string
}

type GetMediaCommand struct {
	MediaID string
	AuthDetails
}
