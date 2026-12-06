package mongo

import (
	"context"
	"errors"
	"fmt"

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
	client            *mongo.Client
	collection        *mongo.Collection
	membersCollection *mongo.Collection
	mediaCollection   *mongo.Collection
}

func NewRepository(ctx context.Context, client *mongo.Client) (ports.WorkspaceRepository, error) {
	db := client.Database(dbName)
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
	_, err = workspaces.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "provisioning_status", Value: 1}, {Key: "provisioning_next_attempt_at", Value: 1}},
	})
	if err != nil {
		return nil, classifyInfraErr(err)
	}
	return &Repository{
		client:            client,
		collection:        workspaces,
		membersCollection: membersCol,
		mediaCollection:   db.Collection(mediaCollectionName),
	}, nil
}

func committedCollectionOptions() *options.CollectionOptionsBuilder {
	return options.Collection().
		SetReadPreference(readpref.Primary()).SetReadConcern(readconcern.Majority()).SetWriteConcern(writeconcern.Majority())
}

func activeStatusFilter() bson.E {
	return bson.E{Key: "status", Value: bson.D{{Key: "$in", Value: bson.A{domain.StatusActive, "", nil}}}}
}

func activeWorkspaceFilter() bson.E {
	return bson.E{Key: "provisioning_status", Value: bson.D{{Key: "$in", Value: bson.A{domain.StatusActive, "", nil}}}}
}

func (r *Repository) FindByID(ctx context.Context, id string) (*domain.Workspace, error) {
	var dto workspaceDTO
	err := r.collection.FindOne(ctx, bson.D{{Key: "_id", Value: id}, activeWorkspaceFilter()}).Decode(&dto)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, classifyInfraErr(err)
	}
	return toDomain(&dto), nil
}

func (r *Repository) UpdateSettings(ctx context.Context, workspaceID, ownerID string, changes domain.WorkspaceSettingsChanges, media []ports.MediaFile) (*domain.Workspace, error) {
	set := bson.D{}
	if changes.Description != nil {
		set = append(set, bson.E{Key: "metadata.description", Value: *changes.Description})
	}
	if changes.Access != nil {
		set = append(set, bson.E{Key: "access", Value: *changes.Access})
	}
	if changes.BannerID != nil {
		set = append(set, bson.E{Key: "metadata.banner_id", Value: *changes.BannerID})
	}
	if changes.Icon != nil {
		set = append(set,
			bson.E{Key: "metadata.icon_ref", Value: changes.Icon.Ref},
			bson.E{Key: "metadata.icon_type", Value: changes.Icon.Type},
			bson.E{Key: "metadata.background_color", Value: changes.Icon.BackgroundColor},
		)
	}

	session, err := r.client.StartSession()
	if err != nil {
		return nil, classifyInfraErr(err)
	}
	defer session.EndSession(ctx)

	filter := bson.D{{Key: "_id", Value: workspaceID}, {Key: "owner_id", Value: ownerID}, activeWorkspaceFilter()}
	result, err := session.WithTransaction(ctx, func(txCtx context.Context) (any, error) {
		var dto workspaceDTO
		err := r.collection.FindOneAndUpdate(txCtx, filter, bson.D{{Key: "$set", Value: set}},
			options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&dto)
		if err != nil {
			return nil, err
		}
		for i := range media {
			if _, err := r.mediaCollection.InsertOne(txCtx, mediaFileToDTO(&media[i])); err != nil {
				return nil, err
			}
		}
		return toDomain(&dto), nil
	}, options.Transaction().SetWriteConcern(writeconcern.Majority()))
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, domain.ErrWorkspaceNotFound
	}
	if err != nil {
		return nil, classifyInfraErr(err)
	}
	return result.(*domain.Workspace), nil
}

func (r *Repository) FindAll(ctx context.Context) ([]*domain.Workspace, error) {
	cursor, err := r.collection.Find(ctx, bson.D{activeWorkspaceFilter()})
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
	cursor, err := r.collection.Find(ctx, bson.D{{Key: "access", Value: domain.AccessPublic}, activeWorkspaceFilter()}, options.Find().SetLimit(limit).SetSkip(skip))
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
		{{Key: "$match", Value: bson.D{activeWorkspaceFilter()}}},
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

func (r *Repository) ActivateJoin(ctx context.Context, member domain.Member) error {
	session, err := r.client.StartSession()
	if err != nil {
		return classifyInfraErr(err)
	}
	defer session.EndSession(ctx)

	membershipID := memberToDTO(&member).ID
	_, err = session.WithTransaction(ctx, func(txCtx context.Context) (any, error) {
		var workspace workspaceDTO
		// Write the workspace document so visibility changes and join activation contend on the same lock.
		err := r.collection.FindOneAndUpdate(txCtx,
			bson.D{{Key: "_id", Value: member.WorkspaceID}, activeWorkspaceFilter()},
			bson.D{{Key: "$inc", Value: bson.D{{Key: "join_revision", Value: 1}}}},
			options.FindOneAndUpdate().
				SetProjection(bson.D{{Key: "access", Value: 1}}).
				SetReturnDocument(options.After),
		).Decode(&workspace)
		if err != nil {
			return nil, err
		}
		if workspace.Access != domain.AccessPublic {
			return nil, domain.ErrWorkspaceNotPublic
		}

		membershipFilter := bson.D{
			{Key: "workspace_id", Value: member.WorkspaceID},
			{Key: "user_id", Value: member.UserID},
			{Key: "status", Value: bson.D{
				{Key: "$in", Value: bson.A{domain.StatusPending, domain.StatusFailed}},
			}},
		}
		activateMembership := bson.D{
			{Key: "$setOnInsert", Value: bson.D{{Key: "_id", Value: membershipID}}},
			{Key: "$set", Value: bson.D{
				{Key: "role", Value: member.Role},
				{Key: "status", Value: domain.StatusActive},
			}},
			{Key: "$unset", Value: bson.D{
				{Key: "join_attempt_id", Value: ""},
				{Key: "join_attempt_deadline", Value: ""},
			}},
		}
		_, err = r.membersCollection.UpdateOne(txCtx, membershipFilter, activateMembership, options.UpdateOne().SetUpsert(true))
		return nil, err
	}, options.Transaction().SetReadConcern(readconcern.Snapshot()).SetWriteConcern(writeconcern.Majority()))

	var joinErr error
	switch {
	case err == nil:
		return nil
	case errors.Is(err, mongo.ErrNoDocuments):
		return domain.ErrWorkspaceNotFound
	case errors.Is(err, domain.ErrWorkspaceNotPublic):
		joinErr = err
	case mongo.IsDuplicateKeyError(err):
		joinErr = fmt.Errorf("%w: %w", domain.ErrRepositoryTransient, err)
	default:
		return classifyInfraErr(err)
	}

	// A concurrent join or owner add may have already activated the member.
	// TODO: Add request-level idempotency so retries can replay the original join result.
	isMember, readErr := r.IsMember(ctx, member.WorkspaceID, member.UserID)
	if readErr != nil {
		return readErr
	}
	if isMember {
		return nil
	}
	return joinErr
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
