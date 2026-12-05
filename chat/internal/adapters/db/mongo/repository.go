package mongo

import (
	"context"
	"errors"
	"fmt"

	"github.com/moonlander101/c8-chat/internal/domain"
	"github.com/moonlander101/c8-chat/internal/ports"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/writeconcern"
)

type Repository struct {
	client   *mongo.Client
	database *mongo.Database
}

func NewRepository(client *mongo.Client) *Repository {
	return &Repository{client: client, database: client.Database("c8-chat")}
}

func (r *Repository) EnsureIndexes(ctx context.Context) error {
	users := r.database.Collection("users")
	scopedProfiles := bson.D{{Key: "workspace_id", Value: bson.D{{Key: "$exists", Value: true}}}}
	_, err := users.Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "workspace_id", Value: 1}, {Key: "auth_user_id", Value: 1}},
			Options: options.Index().SetUnique(true).SetName("workspace_auth_user_unique").
				SetPartialFilterExpression(scopedProfiles),
		},
		{
			Keys: bson.D{{Key: "workspace_id", Value: 1}, {Key: "username", Value: 1}},
			Options: options.Index().SetUnique(true).SetName("workspace_username_unique").
				SetPartialFilterExpression(scopedProfiles),
		},
	})
	if err != nil {
		return mapInfraError(err)
	}
	if err := users.Indexes().DropOne(ctx, "username_unique"); err != nil && !isIndexNotFound(err) {
		return mapInfraError(err)
	}

	_, err = r.database.Collection("roles").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "workspace_id", Value: 1}, {Key: "key", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return mapInfraError(err)
	}

	_, err = r.database.Collection("message_reactions").Indexes().CreateMany(ctx, []mongo.IndexModel{
		{
			Keys: bson.D{
				{Key: "message_id", Value: 1},
				{Key: "user_id", Value: 1},
			},
			Options: options.Index().SetName("message_user_unique").SetUnique(true),
		},
		{
			Keys: bson.D{
				{Key: "message_id", Value: 1},
				{Key: "reaction_id", Value: 1},
				{Key: "created_at", Value: 1},
				{Key: "_id", Value: 1},
			},
			Options: options.Index().SetName("reaction_users_pagination"),
		},
		{
			Keys: bson.D{
				{Key: "channel_id", Value: 1},
				{Key: "message_id", Value: 1},
			},
			Options: options.Index().SetName("channel_message_cleanup"),
		},
	})
	if err != nil {
		return mapInfraError(err)
	}

	err = r.database.Collection("message_reactions").Indexes().DropOne(ctx, "message_user_reaction_unique")
	if err != nil && !isIndexNotFound(err) {
		return mapInfraError(err)
	}
	return nil
}

func isIndexNotFound(err error) bool {
	var commandError mongo.CommandError
	return errors.As(err, &commandError) && commandError.Code == 27
}

func (r *Repository) GetAllCategoriesByServerID(ctx context.Context, serverID string) ([]domain.CategoryWithChannels, error) {
	collection := r.database.Collection("categories")
	pipeline := bson.A{
		bson.D{{Key: "$match", Value: bson.D{{Key: "server_id", Value: serverID}}}},
		bson.D{{Key: "$lookup", Value: bson.D{
			{Key: "from", Value: "channels"},
			{Key: "localField", Value: "_id"},
			{Key: "foreignField", Value: "category_id"},
			{Key: "as", Value: "channels"},
		}}},
	}

	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, mapInfraError(err)
	}
	defer cursor.Close(ctx)

	var results []CategoryWithChannelsDTO
	if err = cursor.All(ctx, &results); err != nil {
		return nil, mapInfraError(err)
	}

	domains := make([]domain.CategoryWithChannels, len(results))
	for i, cat := range results {
		domains[i] = *cat.ToDomain()
	}

	return domains, nil
}

func (r *Repository) GetMessagesByChannelID(ctx context.Context, workspaceID, channelID, userID string, page int, count int) ([]domain.MessageWithUser, int, error) {
	collection := r.database.Collection("messages")

	skip := (page - 1) * count
	limit := count

	matchFilter := bson.D{
		{Key: "channel_id", Value: channelID},
	}

	pipeline := bson.A{
		bson.D{{Key: "$match", Value: matchFilter}},
		chatUserLookup(workspaceID),
		bson.D{{Key: "$unwind", Value: bson.D{{Key: "path", Value: "$user"}}}},
		bson.D{{Key: "$sort", Value: bson.D{{Key: "created_at", Value: -1}}}},
		bson.D{{Key: "$skip", Value: skip}},
		bson.D{{Key: "$limit", Value: limit}},
		bson.D{{Key: "$lookup", Value: bson.D{
			{Key: "from", Value: "message_reactions"},
			{Key: "let", Value: bson.D{{Key: "message_id", Value: "$_id"}}},
			{Key: "pipeline", Value: bson.A{
				bson.D{{Key: "$match", Value: bson.D{
					{Key: "$expr", Value: bson.D{
						{Key: "$and", Value: bson.A{
							bson.D{{Key: "$eq", Value: bson.A{"$message_id", "$$message_id"}}},
							bson.D{{Key: "$eq", Value: bson.A{"$user_id", userID}}},
						}},
					}},
				}}},
				bson.D{{Key: "$project", Value: bson.D{
					{Key: "_id", Value: 0},
					{Key: "reaction_id", Value: 1},
				}}},
				bson.D{{Key: "$limit", Value: 1}},
			}},
			{Key: "as", Value: "my_reaction"},
		}}},
		bson.D{{Key: "$set", Value: bson.D{
			{Key: "my_reaction", Value: bson.D{
				{Key: "$arrayElemAt", Value: bson.A{"$my_reaction.reaction_id", 0}},
			}},
		}}},
	}

	cursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, 0, mapInfraError(err)
	}
	defer cursor.Close(ctx)

	var results []MessageWithUserDTO
	if err = cursor.All(ctx, &results); err != nil {
		return nil, 0, mapInfraError(err)
	}

	domains := make([]domain.MessageWithUser, len(results))
	for i, msg := range results {
		domains[i] = *msg.ToDomain()
	}

	totalCount, err := collection.CountDocuments(ctx, matchFilter)
	if err != nil {
		return nil, 0, mapInfraError(err)
	}

	return domains, int(totalCount), nil
}

func (r *Repository) CreateMessage(ctx context.Context, message domain.Message) (domain.Message, error) {
	collection := r.database.Collection("messages")

	messageRec := MessageFromDomain(&message)

	_, err := collection.InsertOne(ctx, messageRec)
	if err != nil {
		return domain.Message{}, mapInfraError(err)
	}
	return message, nil
}

func (r *Repository) GetMessageByID(ctx context.Context, messageID string) (domain.Message, error) {
	var message MessageDTO
	err := r.database.Collection("messages").FindOne(ctx, bson.D{{Key: "_id", Value: messageID}}).Decode(&message)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return domain.Message{}, domain.ErrMessageNotFound
		}
		return domain.Message{}, mapInfraError(err)
	}
	return *message.ToDomain(), nil
}

func (r *Repository) EnsureUser(ctx context.Context, user domain.User) (domain.User, bool, error) {
	collection := r.database.Collection("users")
	filter := bson.D{
		{Key: "workspace_id", Value: user.WorkspaceID},
		{Key: "auth_user_id", Value: user.ID},
	}
	userRec := UserFromDomain(&user)
	userRec.ID = bson.NewObjectID().Hex()

	result, err := collection.UpdateOne(ctx, filter, bson.D{{Key: "$setOnInsert", Value: userRec}},
		options.UpdateOne().SetUpsert(true))
	duplicate := mongo.IsDuplicateKeyError(err)
	if err != nil && !duplicate {
		return domain.User{}, false, mapInfraError(err)
	}
	if err == nil && result.UpsertedCount == 1 {
		return user, true, nil
	}

	// A competing request may have created this profile or claimed the username.
	var existing UserDTO
	readErr := collection.FindOne(ctx, filter).Decode(&existing)
	if duplicate && errors.Is(readErr, mongo.ErrNoDocuments) {
		return domain.User{}, false, domain.ErrUsernameTaken
	}
	if readErr != nil {
		return domain.User{}, false, mapInfraError(readErr)
	}
	return *existing.ToDomain(), false, nil
}

func (r *Repository) InitializeWorkspace(ctx context.Context, owner domain.User) (domain.User, bool, error) {
	session, err := r.client.StartSession()
	if err != nil {
		return domain.User{}, false, mapInfraError(err)
	}
	defer session.EndSession(ctx)

	roles := r.database.Collection("roles")
	users := r.database.Collection("users")
	roleFilter := bson.D{{Key: "workspace_id", Value: owner.WorkspaceID}, {Key: "key", Value: domain.DefaultRoleKey}}
	ownerFilter := bson.D{{Key: "workspace_id", Value: owner.WorkspaceID}, {Key: "auth_user_id", Value: owner.ID}}
	defaultRole := roleDTO{
		ID:          bson.NewObjectID().Hex(),
		WorkspaceID: owner.WorkspaceID,
		Key:         domain.DefaultRoleKey,
		Name:        domain.DefaultRoleName,
		Permissions: []string{},
	}
	type initializationResult struct {
		profile domain.User
		created bool
	}

	var conflict error
	for range 3 {
		result, err := session.WithTransaction(ctx, func(txCtx context.Context) (any, error) {
			var role roleDTO
			err := roles.FindOneAndUpdate(txCtx, roleFilter,
				bson.D{{Key: "$setOnInsert", Value: defaultRole}},
				options.FindOneAndUpdate().SetUpsert(true).SetReturnDocument(options.After),
			).Decode(&role)
			if err != nil {
				return nil, err
			}

			var profile UserDTO
			err = users.FindOne(txCtx, ownerFilter).Decode(&profile)
			if errors.Is(err, mongo.ErrNoDocuments) {
				profile = *UserFromDomain(&owner)
				profile.ID = bson.NewObjectID().Hex()
				profile.RoleID = role.ID
				_, err := users.InsertOne(txCtx, profile)
				if mongo.IsDuplicateKeyError(err) {
					return nil, fmt.Errorf("%w: %w", errOwnerProfileConflict, err)
				}
				if err != nil {
					return nil, err
				}
				return initializationResult{profile: *profile.ToDomain(), created: true}, nil
			}
			if err != nil {
				return nil, err
			}
			if profile.RoleID == "" {
				_, err := users.UpdateByID(txCtx, profile.ID, bson.D{
					{Key: "$set", Value: bson.D{{Key: "role_id", Value: role.ID}}},
				})
				if err != nil {
					return nil, err
				}
				profile.RoleID = role.ID
			}
			return initializationResult{profile: *profile.ToDomain()}, nil
		}, options.Transaction().SetWriteConcern(writeconcern.Majority()))
		if err == nil {
			initialized := result.(initializationResult)
			return initialized.profile, initialized.created, nil
		}
		if !mongo.IsDuplicateKeyError(err) {
			return domain.User{}, false, mapInfraError(err)
		}
		if errors.Is(err, errOwnerProfileConflict) {
			// Check outside the aborted transaction whether a concurrent request created this owner.
			findErr := users.FindOne(ctx, ownerFilter).Err()
			if errors.Is(findErr, mongo.ErrNoDocuments) {
				return domain.User{}, false, domain.ErrUsernameTaken
			}
			if findErr != nil {
				return domain.User{}, false, mapInfraError(findErr)
			}
		}
		conflict = err
	}
	return domain.User{}, false, fmt.Errorf("%w: %w", ports.ErrRepositoryTransient, conflict)
}

func (r *Repository) ChangeReaction(ctx context.Context, reaction domain.MessageReaction, operation string) (domain.ReactionChange, error) {
	session, err := r.client.StartSession()
	if err != nil {
		return domain.ReactionChange{}, mapInfraError(err)
	}
	defer session.EndSession(ctx)

	result, err := session.WithTransaction(ctx, func(txCtx context.Context) (any, error) {
		reactions := r.database.Collection("message_reactions")
		userReactionFilter := bson.D{
			{Key: "message_id", Value: reaction.MessageID},
			{Key: "user_id", Value: reaction.UserID},
		}
		var existing MessageReactionDTO
		findErr := reactions.FindOne(txCtx, userReactionFilter).Decode(&existing)
		hasExisting := findErr == nil
		if findErr != nil && !errors.Is(findErr, mongo.ErrNoDocuments) {
			return nil, findErr
		}

		if operation == domain.ReactionOperationAdd {
			if hasExisting && existing.ReactionID == reaction.ReactionID {
				return domain.ReactionChange{CurrentReactionID: existing.ReactionID}, nil
			}

			if hasExisting {
				_, updateErr := reactions.UpdateOne(txCtx,
					bson.D{{Key: "_id", Value: existing.ID}},
					bson.D{{Key: "$set", Value: bson.D{
						{Key: "channel_id", Value: reaction.ChannelID},
						{Key: "reaction_id", Value: reaction.ReactionID},
						{Key: "created_at", Value: reaction.CreatedAt},
					}}},
				)
				if updateErr != nil {
					return nil, updateErr
				}
				if updateErr := r.applyReactionCountDeltas(txCtx, reaction.MessageID, map[string]int{
					existing.ReactionID: -1,
					reaction.ReactionID: 1,
				}); updateErr != nil {
					return nil, updateErr
				}
				return domain.ReactionChange{
					Changed:            true,
					PreviousReactionID: existing.ReactionID,
					CurrentReactionID:  reaction.ReactionID,
				}, nil
			}

			if _, insertErr := reactions.InsertOne(txCtx, MessageReactionFromDomain(&reaction)); insertErr != nil {
				return nil, insertErr
			}
			if updateErr := r.applyReactionCountDeltas(txCtx, reaction.MessageID, map[string]int{
				reaction.ReactionID: 1,
			}); updateErr != nil {
				return nil, updateErr
			}
			return domain.ReactionChange{
				Changed:           true,
				CurrentReactionID: reaction.ReactionID,
			}, nil
		}

		if !hasExisting || existing.ReactionID != reaction.ReactionID {
			change := domain.ReactionChange{}
			if hasExisting {
				change.CurrentReactionID = existing.ReactionID
			}
			return change, nil
		}
		if _, deleteErr := reactions.DeleteOne(txCtx, bson.D{{Key: "_id", Value: existing.ID}}); deleteErr != nil {
			return nil, deleteErr
		}
		if updateErr := r.applyReactionCountDeltas(txCtx, reaction.MessageID, map[string]int{
			existing.ReactionID: -1,
		}); updateErr != nil {
			return nil, updateErr
		}
		return domain.ReactionChange{
			Changed:            true,
			PreviousReactionID: existing.ReactionID,
		}, nil
	})
	if err != nil {
		if operation == domain.ReactionOperationAdd && mongo.IsDuplicateKeyError(err) {
			var existing MessageReactionDTO
			findErr := r.database.Collection("message_reactions").FindOne(ctx, bson.D{
				{Key: "message_id", Value: reaction.MessageID},
				{Key: "user_id", Value: reaction.UserID},
			}).Decode(&existing)
			if findErr == nil {
				return domain.ReactionChange{CurrentReactionID: existing.ReactionID}, nil
			}
		}
		if errors.Is(err, domain.ErrMessageNotFound) {
			return domain.ReactionChange{}, err
		}
		return domain.ReactionChange{}, mapInfraError(err)
	}

	change, ok := result.(domain.ReactionChange)
	if !ok {
		return domain.ReactionChange{}, mapInfraError(errors.New("reaction transaction returned an invalid result"))
	}
	return change, nil
}

func (r *Repository) applyReactionCountDeltas(ctx context.Context, messageID string, deltas map[string]int) error {
	increments := make(bson.D, 0, len(deltas))
	for reactionID, delta := range deltas {
		increments = append(increments, bson.E{Key: "reactions." + reactionID, Value: delta})
	}
	result, err := r.database.Collection("messages").UpdateOne(ctx,
		bson.D{{Key: "_id", Value: messageID}},
		bson.D{{Key: "$inc", Value: increments}},
	)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return domain.ErrMessageNotFound
	}

	for reactionID, delta := range deltas {
		if delta >= 0 {
			continue
		}
		field := "reactions." + reactionID
		if _, err := r.database.Collection("messages").UpdateOne(ctx,
			bson.D{
				{Key: "_id", Value: messageID},
				{Key: field, Value: bson.D{{Key: "$lte", Value: 0}}},
			},
			bson.D{{Key: "$unset", Value: bson.D{{Key: field, Value: ""}}}},
		); err != nil {
			return err
		}
	}
	return nil
}

func (r *Repository) GetReactionUsers(ctx context.Context, workspaceID, messageID, reactionID string, limit int, cursor *domain.ReactionCursor) ([]domain.ReactionUser, int, *domain.ReactionCursor, error) {
	collection := r.database.Collection("message_reactions")
	filter := bson.D{
		{Key: "message_id", Value: messageID},
		{Key: "reaction_id", Value: reactionID},
	}
	if cursor != nil {
		filter = append(filter, bson.E{Key: "$or", Value: bson.A{
			bson.D{{Key: "created_at", Value: bson.D{{Key: "$gt", Value: cursor.CreatedAt}}}},
			bson.D{
				{Key: "created_at", Value: cursor.CreatedAt},
				{Key: "_id", Value: bson.D{{Key: "$gt", Value: cursor.ID}}},
			},
		}})
	}

	pipeline := bson.A{
		bson.D{{Key: "$match", Value: filter}},
		bson.D{{Key: "$sort", Value: bson.D{
			{Key: "created_at", Value: 1},
			{Key: "_id", Value: 1},
		}}},
		bson.D{{Key: "$limit", Value: limit + 1}},
		chatUserLookup(workspaceID),
		bson.D{{Key: "$unwind", Value: "$user"}},
	}

	resultCursor, err := collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, 0, nil, mapInfraError(err)
	}
	defer resultCursor.Close(ctx)

	var results []ReactionUserDTO
	if err = resultCursor.All(ctx, &results); err != nil {
		return nil, 0, nil, mapInfraError(err)
	}

	totalCount, err := collection.CountDocuments(ctx, bson.D{
		{Key: "message_id", Value: messageID},
		{Key: "reaction_id", Value: reactionID},
	})
	if err != nil {
		return nil, 0, nil, mapInfraError(err)
	}

	var nextCursor *domain.ReactionCursor
	if len(results) > limit {
		results = results[:limit]
		last := results[len(results)-1]
		nextCursor = &domain.ReactionCursor{CreatedAt: last.CreatedAt, ID: last.ID}
	}

	users := make([]domain.ReactionUser, len(results))
	for i, result := range results {
		users[i] = result.ToDomain()
	}
	return users, int(totalCount), nextCursor, nil
}

func chatUserLookup(workspaceID string) bson.D {
	// Workspace profiles take precedence over legacy profiles, whose _id is the auth user ID.
	workspaceProfile := bson.D{
		{Key: "workspace_id", Value: workspaceID},
		{Key: "$expr", Value: bson.D{{Key: "$eq", Value: bson.A{"$auth_user_id", "$$auth_user_id"}}}},
	}
	legacyProfile := bson.D{
		{Key: "workspace_id", Value: bson.D{{Key: "$exists", Value: false}}},
		{Key: "$expr", Value: bson.D{{Key: "$eq", Value: bson.A{"$_id", "$$auth_user_id"}}}},
	}
	return bson.D{{Key: "$lookup", Value: bson.D{
		{Key: "from", Value: "users"},
		{Key: "let", Value: bson.D{{Key: "auth_user_id", Value: "$user_id"}}},
		{Key: "pipeline", Value: bson.A{
			bson.D{{Key: "$match", Value: bson.D{{Key: "$or", Value: bson.A{workspaceProfile, legacyProfile}}}}},
			bson.D{{Key: "$sort", Value: bson.D{{Key: "workspace_id", Value: -1}}}},
			bson.D{{Key: "$limit", Value: 1}},
		}},
		{Key: "as", Value: "user"},
	}}}
}

func (r *Repository) GetChatUserByID(ctx context.Context, workspaceID, userID string) (domain.User, error) {
	collection := r.database.Collection("users")
	var user UserDTO
	err := collection.FindOne(ctx, bson.D{
		{Key: "workspace_id", Value: workspaceID},
		{Key: "auth_user_id", Value: userID},
	}).Decode(&user)
	if errors.Is(err, mongo.ErrNoDocuments) {
		err = collection.FindOne(ctx, bson.D{
			{Key: "_id", Value: userID},
			{Key: "workspace_id", Value: bson.D{{Key: "$exists", Value: false}}},
		}).Decode(&user)
	}
	if err != nil {
		return domain.User{}, mapInfraError(err)
	}

	return *user.ToDomain(), nil
}

func (r *Repository) CreateCategory(ctx context.Context, category domain.Category) error {
	collection := r.database.Collection("categories")

	catRec := CategoryFromDomain(&category)

	_, err := collection.InsertOne(ctx, catRec)
	if err != nil {
		return mapInfraError(err)
	}

	return nil
}

func (r *Repository) CreateChannel(ctx context.Context, channel domain.Channel) error {
	collection := r.database.Collection("channels")

	channelRec := ChannelFromDomain(&channel)

	_, err := collection.InsertOne(ctx, channelRec)
	if err != nil {
		return mapInfraError(err)
	}

	return nil
}

func (r *Repository) GetCategoryServerID(ctx context.Context, categoryID string) (string, error) {
	var category struct {
		ServerID string `bson:"server_id"`
	}
	err := r.database.Collection("categories").FindOne(ctx, bson.D{
		{Key: "_id", Value: categoryID},
	}).Decode(&category)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return "", nil
		}
		return "", mapInfraError(err)
	}

	return category.ServerID, nil
}

func (r *Repository) GetChannelServerID(ctx context.Context, channelID string) (string, error) {
	var channel struct {
		CategoryID string `bson:"category_id"`
	}
	err := r.database.Collection("channels").FindOne(ctx, bson.D{
		{Key: "_id", Value: channelID},
	}).Decode(&channel)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return "", nil
		}
		return "", mapInfraError(err)
	}

	var category struct {
		ServerID string `bson:"server_id"`
	}
	err = r.database.Collection("categories").FindOne(ctx, bson.D{
		{Key: "_id", Value: channel.CategoryID},
	}).Decode(&category)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return "", nil
		}
		return "", mapInfraError(err)
	}

	return category.ServerID, nil
}
