package mongo

import (
	"context"
	"errors"

	"github.com/moonlander101/c8-workspace/internal/domain"
	"github.com/moonlander101/c8-workspace/internal/ports"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

const dbName = "workspace"
const collectionName = "workspaces"

type Repository struct {
	collection *mongo.Collection
}

func NewRepository(client *mongo.Client) ports.WorkspaceRepository {
	return &Repository{
		collection: client.Database(dbName).Collection(collectionName),
	}
}

func (r *Repository) Create(ctx context.Context, workspace *domain.Workspace) error {
	_, err := r.collection.InsertOne(ctx, toDTO(workspace))
	return err
}

func (r *Repository) FindByID(ctx context.Context, id string) (*domain.Workspace, error) {
	var dto workspaceDTO
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&dto)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return toDomain(&dto), nil
}
