package mongo

import (
	"context"
	"errors"

	"github.com/moonlander101/c8-workspace/internal/domain"
	"github.com/moonlander101/c8-workspace/internal/ports"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

const dbName = "workspace"
const collectionName = "workspaces"
const membersCollectionName = "workspace_members"

type Repository struct {
	collection        *mongo.Collection
	membersCollection *mongo.Collection
}

func NewRepository(client *mongo.Client) ports.WorkspaceRepository {
	db := client.Database(dbName)
	membersCol := db.Collection(membersCollectionName)
	membersCol.Indexes().CreateOne(context.Background(), mongo.IndexModel{
		Keys: bson.D{
			{Key: "workspace_id", Value: 1},
			{Key: "user_id", Value: 1},
		},
		Options: options.Index().SetUnique(true),
	})

	return &Repository{
		collection:        db.Collection(collectionName),
		membersCollection: membersCol,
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

func (r *Repository) FindAll(ctx context.Context) ([]*domain.Workspace, error) {
	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var dtos []workspaceDTO
	if err := cursor.All(ctx, &dtos); err != nil {
		return nil, err
	}

	workspaces := make([]*domain.Workspace, len(dtos))
	for i, dto := range dtos {
		workspaces[i] = toDomain(&dto)
	}

	return workspaces, nil
}

func (r *Repository) AddMember(ctx context.Context, member *domain.Member) error {
	_, err := r.membersCollection.InsertOne(ctx, memberToDTO(member))
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return errors.New("member already exists in workspace")
		}
		return err
	}
	return nil
}
