package mongo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/moonlander101/c8-workspace/internal/domain"
	"github.com/moonlander101/c8-workspace/internal/ports"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readconcern"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
	"go.mongodb.org/mongo-driver/v2/mongo/writeconcern"
)

const dbName = "workspace"
const collectionName = "workspaces"
const membersCollectionName = "workspace_members"
const mediaCollectionName = "workspace_media"

type Repository struct {
	collection        *mongo.Collection
	membersCollection *mongo.Collection
}

func NewRepository(ctx context.Context, client *mongo.Client) (ports.WorkspaceRepository, error) {
	db := client.Database(dbName)
	// State read-backs must reflect committed writes after an ambiguous timeout.
	committed := committedCollectionOptions()
	membersCol := db.Collection(membersCollectionName, committed)
	workspaces := db.Collection(collectionName, committed)
	_, err := membersCol.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{
			{Key: "workspace_id", Value: 1},
			{Key: "user_id", Value: 1},
		},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return nil, classifyInfraErr(err)
	}
	return &Repository{
		collection:        workspaces,
		membersCollection: membersCol,
	}, nil
}

func committedCollectionOptions() *options.CollectionOptionsBuilder {
	return options.Collection().
		SetReadPreference(readpref.Primary()).SetReadConcern(readconcern.Majority()).SetWriteConcern(writeconcern.Majority())
}

func activeStatusFilter() bson.E {
	return bson.E{Key: "status", Value: bson.D{{Key: "$in", Value: bson.A{domain.StatusActive, "", nil}}}}
}

func (r *Repository) Create(ctx context.Context, workspace *domain.Workspace) error {
	_, err := r.collection.InsertOne(ctx, toDTO(workspace))
	if err != nil {
		return classifyInfraErr(err)
	}
	_, err = r.membersCollection.InsertOne(ctx, memberToDTO(&domain.Member{
		UserID:      workspace.OwnerID,
		WorkspaceID: workspace.ID,
		Role:        domain.RoleOwner,
	}))
	return classifyInfraErr(err)
}

func (r *Repository) FindByID(ctx context.Context, id string) (*domain.Workspace, error) {
	var dto workspaceDTO
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&dto)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, classifyInfraErr(err)
	}
	return toDomain(&dto), nil
}

func (r *Repository) FindAll(ctx context.Context) ([]*domain.Workspace, error) {
	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, classifyInfraErr(err)
	}
	defer cursor.Close(ctx)

	var dtos []workspaceDTO
	if err := cursor.All(ctx, &dtos); err != nil {
		return nil, classifyInfraErr(err)
	}

	workspaces := make([]*domain.Workspace, len(dtos))
	for i, dto := range dtos {
		workspaces[i] = toDomain(&dto)
	}

	return workspaces, nil
}

func (r *Repository) GetAllPublic(ctx context.Context, limit, skip int64) ([]*domain.Workspace, error) {
	cursor, err := r.collection.Find(ctx, bson.D{{Key: "access", Value: "public"}}, options.Find().SetLimit(limit).SetSkip(skip))
	if err != nil {
		return nil, classifyInfraErr(err)
	}
	defer cursor.Close(ctx)

	var dtos []workspaceDTO
	if err := cursor.All(ctx, &dtos); err != nil {
		return nil, classifyInfraErr(err)
	}

	workspaces := make([]*domain.Workspace, len(dtos))
	for i, dto := range dtos {
		workspaces[i] = toDomain(&dto)
	}

	return workspaces, nil
}

func (r *Repository) FindByUserID(ctx context.Context, userID string, limit, skip int64) ([]*domain.Workspace, error) {
	pipeline := mongo.Pipeline{
		{{
			Key: "$lookup",
			Value: bson.D{
				{Key: "from", Value: "workspace_members"},
				{Key: "localField", Value: "_id"},
				{Key: "foreignField", Value: "workspace_id"},
				{Key: "as", Value: "members"},
			},
		}},
		{{
			Key: "$match",
			Value: bson.D{
				{Key: "members", Value: bson.D{{Key: "$elemMatch", Value: bson.D{
					{Key: "user_id", Value: userID},
					activeStatusFilter(),
				}}}},
			},
		}},
		{{
			Key: "$project",
			Value: bson.D{
				{Key: "members", Value: 0},
			},
		}},
		{{
			Key:   "$skip",
			Value: skip,
		}},
		{{
			Key:   "$limit",
			Value: limit,
		}},
	}

	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, classifyInfraErr(err)
	}
	defer cursor.Close(ctx)

	var dtos []workspaceDTO
	if err := cursor.All(ctx, &dtos); err != nil {
		return nil, classifyInfraErr(err)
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
			return fmt.Errorf("%w: %w", domain.ErrMemberExists, err)
		}
		return classifyInfraErr(err)
	}
	return nil
}

func (r *Repository) IsMember(ctx context.Context, workspaceID, userID string) (bool, error) {
	member, err := r.FindMember(ctx, workspaceID, userID)
	return member.IsActive(), err
}

func (r *Repository) FindMember(ctx context.Context, workspaceID, userID string) (*domain.Member, error) {
	var member memberDTO
	err := r.membersCollection.FindOne(ctx, bson.D{
		{Key: "workspace_id", Value: workspaceID},
		{Key: "user_id", Value: userID},
	}).Decode(&member)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, classifyInfraErr(err)
	}
	return member.toDomain(), nil
}

func (r *Repository) ClaimJoin(ctx context.Context, member domain.Member, now time.Time) (bool, error) {
	dto := memberToDTO(&member)
	filter := bson.D{
		{Key: "workspace_id", Value: member.WorkspaceID},
		{Key: "user_id", Value: member.UserID},
		{Key: "$or", Value: bson.A{
			bson.D{{Key: "status", Value: domain.StatusFailed}},
			bson.D{
				{Key: "status", Value: domain.StatusPending},
				{Key: "join_attempt_deadline", Value: bson.D{{Key: "$lte", Value: now}}},
			},
		}},
	}
	update := bson.D{
		{Key: "$setOnInsert", Value: bson.D{{Key: "_id", Value: dto.ID}}},
		{Key: "$set", Value: bson.D{
			{Key: "role", Value: member.Role},
			{Key: "status", Value: domain.StatusPending},
			{Key: "join_attempt_id", Value: member.AttemptID},
			{Key: "join_attempt_deadline", Value: member.AttemptDeadline},
		}},
	}
	_, err := r.membersCollection.UpdateOne(ctx, filter, update, options.UpdateOne().SetUpsert(true))
	if mongo.IsDuplicateKeyError(err) {
		return false, nil
	}
	return err == nil, classifyInfraErr(err)
}

func (r *Repository) SetJoinStatus(ctx context.Context, member domain.Member, status domain.Status) (bool, error) {
	result, err := r.membersCollection.UpdateOne(ctx, bson.D{
		{Key: "workspace_id", Value: member.WorkspaceID},
		{Key: "user_id", Value: member.UserID},
		{Key: "status", Value: domain.StatusPending},
		{Key: "join_attempt_id", Value: member.AttemptID},
	}, bson.D{{Key: "$set", Value: bson.D{{Key: "status", Value: status}}}})
	if err != nil {
		return false, classifyInfraErr(err)
	}
	return result.MatchedCount == 1, nil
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
	return classifyInfraErr(err)
}

func (r *MediaRepository) FindByID(ctx context.Context, id string) (*ports.MediaFile, error) {
	var dto mediaFileDTO
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&dto)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, classifyInfraErr(err)
	}
	return mediaFileToDomain(&dto), nil
}
