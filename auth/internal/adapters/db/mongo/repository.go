package mongo

import (
	"context"
	"errors"
	"fmt"

	"github.com/moonlander101/c8-auth/internal/domain"
	"github.com/moonlander101/c8-auth/internal/ports"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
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
	if err == nil {
		return nil
	}
	if mongo.IsDuplicateKeyError(err) {
		return fmt.Errorf("%w: %w", domain.ErrUsernameExists, err)
	}
	return classifyInfraErr(err)
}

func (r *AuthRepository) FindByUsername(ctx context.Context, username string) (*domain.AuthUser, error) {
	collection := r.database.Collection("users")
	var auth domain.AuthUser
	err := collection.FindOne(ctx, bson.M{"username": username}).Decode(&auth)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, classifyInfraErr(err)
	}
	return &auth, nil
}

func (r *AuthRepository) FindUsernameByID(ctx context.Context, userID string) (string, error) {
	var user struct {
		Username string `bson:"username"`
	}
	err := r.database.Collection("users").FindOne(ctx, bson.D{{Key: "_id", Value: userID}},
		options.FindOne().SetProjection(bson.D{{Key: "username", Value: 1}})).Decode(&user)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return "", domain.ErrUserNotFound
	}
	return user.Username, classifyInfraErr(err)
}

func (r *AuthRepository) FindByClientID(ctx context.Context, clientID string) (*domain.ServiceAccount, error) {
	collection := r.database.Collection("service-accounts")
	var serviceAccount ServiceAccountDTO
	err := collection.FindOne(ctx, bson.M{"_id": clientID}).Decode(&serviceAccount)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, classifyInfraErr(err)
	}
	return ServiceAccountToDomain(&serviceAccount), nil
}

func (r *AuthRepository) CreateServiceAccount(ctx context.Context, sa *domain.ServiceAccount) error {
	collection := r.database.Collection("service-accounts")
	_, err := collection.InsertOne(ctx, ServiceAccountToDTO(sa))
	if err == nil {
		return nil
	}
	if mongo.IsDuplicateKeyError(err) {
		return fmt.Errorf("%w: %w", domain.ErrClientIDExists, err)
	}
	return classifyInfraErr(err)
}
