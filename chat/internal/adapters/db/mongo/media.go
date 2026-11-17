package mongo

import (
	"context"
	"errors"
	"time"

	"github.com/moonlander101/c8-chat/internal/ports"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

const mediaCollectionName = "chat-media"

type MediaRepository struct {
	collection *mongo.Collection
}

func NewMediaRepository(client *mongo.Client) ports.MediaRepository {
	db := client.Database("c8-chat")
	return &MediaRepository{
		collection: db.Collection(mediaCollectionName),
	}
}

type mediaFileDTO struct {
	ID        string    `bson:"_id"`
	Bucket    string    `bson:"bucket"`
	Path      string    `bson:"path"`
	Type      string    `bson:"type"`
	ServerID  string    `bson:"server_id"`
	ChannelID string    `bson:"channel_id"`
	SenderID  string    `bson:"sender_id"`
	CreatedAt time.Time `bson:"created_at"`
}

func mediaFileToDTO(m *ports.MediaFile) *mediaFileDTO {
	return &mediaFileDTO{
		ID:        m.ID,
		Bucket:    m.Bucket,
		Path:      m.Path,
		Type:      m.Type,
		ServerID:  m.ServerID,
		ChannelID: m.ChannelID,
		SenderID:  m.SenderID,
		CreatedAt: m.CreatedAt,
	}
}

func mediaFileToDomain(dto *mediaFileDTO) *ports.MediaFile {
	return &ports.MediaFile{
		ID:        dto.ID,
		Bucket:    dto.Bucket,
		Path:      dto.Path,
		Type:      dto.Type,
		ServerID:  dto.ServerID,
		ChannelID: dto.ChannelID,
		SenderID:  dto.SenderID,
		CreatedAt: dto.CreatedAt,
	}
}

func (r *MediaRepository) Save(ctx context.Context, mediaFile *ports.MediaFile) error {
	_, err := r.collection.InsertOne(ctx, mediaFileToDTO(mediaFile))
	return mapInfraError(err)
}

func (r *MediaRepository) FindByID(ctx context.Context, id string) (*ports.MediaFile, error) {
	var dto mediaFileDTO
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&dto)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, mapInfraError(err)
	}
	return mediaFileToDomain(&dto), nil
}
