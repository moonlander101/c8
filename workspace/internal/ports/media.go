package ports

import "context"

type MediaPort interface {
	UploadMedia(ctx context.Context, bucket string, fileData []byte, fileName string) (string, error)
	GetMedia(ctx context.Context, bucket string, path string, expiresIn int) (string, error)
}

type MediaFile struct {
	ID          string
	Bucket      string
	Path        string
	Type        string
	WorkspaceID string
}
