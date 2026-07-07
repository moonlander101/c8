package mongo

import (
	"context"
	"errors"

	"github.com/moonlander101/c8-auth/internal/domain"
	"github.com/moonlander101/c8-auth/internal/ports"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type TicketRepository struct {
	client   *mongo.Client
	database *mongo.Database
}

func NewTicketRepository(client *mongo.Client) ports.TicketRepository {
	return &TicketRepository{
		client:   client,
		database: client.Database("c8-auth"),
	}
}

func (r *TicketRepository) Create(ctx context.Context, ticket *domain.Ticket) error {
	collection := r.database.Collection("tickets")
	_, err := collection.InsertOne(ctx, TicketToDTO(ticket))
	return classifyInfraErr(err)
}

func (r *TicketRepository) FindByID(ctx context.Context, id string) (*domain.Ticket, error) {
	collection := r.database.Collection("tickets")
	var dto TicketDTO
	err := collection.FindOne(ctx, bson.M{"_id": id}).Decode(&dto)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, classifyInfraErr(err)
	}
	return TicketToDomain(&dto), nil
}

func (r *TicketRepository) Update(ctx context.Context, ticket *domain.Ticket) error {
	collection := r.database.Collection("tickets")
	_, err := collection.ReplaceOne(ctx, bson.M{"_id": ticket.ID}, TicketToDTO(ticket))
	return classifyInfraErr(err)
}
