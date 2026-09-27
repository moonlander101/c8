package mongo

import (
	"context"
	"errors"

	"github.com/moonlander101/c8-chat/internal/domain"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Repository struct {
	client   *mongo.Client
	database *mongo.Database
}

func NewRepository(client *mongo.Client) *Repository {
	return &Repository{client: client, database: client.Database("c8-chat")}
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

func (r *Repository) GetMessagesByChannelID(ctx context.Context, channelID string, page int, count int) ([]domain.MessageWithUser, int, error) {
	collection := r.database.Collection("messages")

	skip := (page - 1) * count
	limit := count

	matchFilter := bson.D{
		{Key: "channel_id", Value: channelID},
	}

	pipeline := bson.A{
		bson.D{{Key: "$match", Value: matchFilter}},
		bson.D{{Key: "$lookup", Value: bson.D{
			{Key: "from", Value: "users"},
			{Key: "localField", Value: "user_id"},
			{Key: "foreignField", Value: "_id"},
			{Key: "as", Value: "user"},
		}}},
		bson.D{{Key: "$unwind", Value: bson.D{{Key: "path", Value: "$user"}}}},
		bson.D{{Key: "$sort", Value: bson.D{{Key: "created_at", Value: -1}}}},
		bson.D{{Key: "$skip", Value: skip}},
		bson.D{{Key: "$limit", Value: limit}},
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

func (r *Repository) GetChatUserByID(ctx context.Context, userID string) (domain.User, error) {
	collection := r.database.Collection("users")
	filter := bson.D{
		{Key: "_id", Value: userID},
	}

	var user UserDTO
	err := collection.FindOne(ctx, filter).Decode(&user)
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
