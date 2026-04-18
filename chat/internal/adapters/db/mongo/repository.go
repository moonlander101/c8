package mongo

import (
	"context"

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
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []CategoryWithChannelsDTO
	if err = cursor.All(ctx, &results); err != nil {
		return nil, err
	}

	domains := make([]domain.CategoryWithChannels, len(results))
	for i, cat := range results {
		domains[i] = *cat.ToDomain()
	}

	return domains, nil
}

func (r *Repository) CreateMessage(ctx context.Context, message domain.Message) (domain.Message, error) {
	collection := r.database.Collection("messages")

	messageRec := MessageFromDomain(&message)

	_, err := collection.InsertOne(ctx, messageRec)
	if err != nil {
		return domain.Message{}, err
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
		return domain.User{}, err
	}

	return *user.ToDomain(), nil
}
