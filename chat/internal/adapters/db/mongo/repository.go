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

func (r *Repository) GetAllCatagoriesByServerID(ctx context.Context, serverID string) ([]domain.Catagory, error) {
	collection := r.database.Collection("catagories")
	filter := bson.D{
		{Key: "ServerID", Value: serverID},
	}

	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var catagories []CategoryDTO
	if err = cursor.All(ctx, &catagories); err != nil {
		return nil, err
	}

	var domains []domain.Catagory
	for _, cat := range catagories {
		domains = append(domains, *cat.ToDomain())
	}

	return domains, nil
}

func (r *Repository) GetAllChannelsByCatagoryID(ctx context.Context, serverID, catagoryID string) ([]domain.Channel, error) {
	collection := r.database.Collection("channels")
	filter := bson.D{
		{Key: "ServerID", Value: serverID},
		{Key: "CatagoryID", Value: catagoryID},
	}

	cursor, err := collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var channels []ChannelDTO
	if err = cursor.All(ctx, &channels); err != nil {
		return nil, err
	}

	var domains []domain.Channel
	for _, ch := range channels {
		domains = append(domains, *ch.ToDomain())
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
