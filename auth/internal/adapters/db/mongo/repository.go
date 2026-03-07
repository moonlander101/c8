package mongo

import (
	"context"
	"errors"

	"github.com/moonlander101/c8-auth/internal/domain"
	"github.com/moonlander101/c8-auth/internal/ports"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type AuthRepository struct {
	client   *mongo.Client
	database *mongo.Database
}

func NewRepository(client *mongo.Client) ports.AuthRepository {
	return &AuthRepository{
		client:   client,
		database: client.Database("c8-auth"),
	}
}

func (r *AuthRepository) Create(ctx context.Context, auth *domain.AuthUser) error {
	collection := r.database.Collection("users")
	_, err := collection.InsertOne(ctx, ToDTO(auth))
	return err
}

func (r *AuthRepository) FindByUsername(ctx context.Context, username string) (*domain.AuthUser, error) {
	collection := r.database.Collection("users")
	var auth domain.AuthUser
	err := collection.FindOne(ctx, bson.M{"username": username}).Decode(&auth)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &auth, nil
}
