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
const mediaCollectionName = "workspace_media"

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
	if err != nil {
		return err
	}
	_, err = r.membersCollection.InsertOne(ctx, memberToDTO(&domain.Member{
		UserID:      workspace.OwnerID,
		WorkspaceID: workspace.ID,
		Role:        domain.RoleOwner,
	}))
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

func (r *Repository) GetAllPublic(ctx context.Context, limit, skip int64) ([]*domain.Workspace, error) {
	cursor, err := r.collection.Find(ctx, bson.D{{"access", "public"}}, options.Find().SetLimit(limit).SetSkip(skip))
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

func (r *Repository) FindByUserID(ctx context.Context, userID string, limit, skip int64) ([]*domain.Workspace, error) {
	cursor, err := r.membersCollection.Find(ctx,
		bson.D{{"user_id", userID}},
		options.Find().SetLimit(limit).SetSkip(skip),
	)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var memberDtos []memberDTO
	if err := cursor.All(ctx, &memberDtos); err != nil {
		return nil, err
	}

	if len(memberDtos) == 0 {
		return []*domain.Workspace{}, nil
	}

	workspaceIDs := make([]string, len(memberDtos))
	for i, m := range memberDtos {
		workspaceIDs[i] = m.WorkspaceID
	}

	wsCursor, err := r.collection.Find(ctx,
		bson.D{{"_id", bson.D{{"$in", workspaceIDs}}}},
	)
	if err != nil {
		return nil, err
	}
	defer wsCursor.Close(ctx)

	var dtos []workspaceDTO
	if err := wsCursor.All(ctx, &dtos); err != nil {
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

func (r *Repository) IsMember(ctx context.Context, workspaceID, userID string) (bool, error) {
	err := r.membersCollection.FindOne(ctx, bson.D{
		{Key: "workspace_id", Value: workspaceID},
		{Key: "user_id", Value: userID},
	}).Err()
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

type MediaRepository struct {
	collection *mongo.Collection
}

func NewMediaRepository(client *mongo.Client) ports.MediaRepository {
	db := client.Database(dbName)
	return &MediaRepository{
		collection: db.Collection(mediaCollectionName),
	}
}

func (r *MediaRepository) Save(ctx context.Context, mediaFile *ports.MediaFile) error {
	_, err := r.collection.InsertOne(ctx, mediaFileToDTO(mediaFile))
	return err
}

func (r *MediaRepository) FindByID(ctx context.Context, id string) (*ports.MediaFile, error) {
	var dto mediaFileDTO
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&dto)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return mediaFileToDomain(&dto), nil
}
