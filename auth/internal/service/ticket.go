package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"time"

	"github.com/moonlander101/c8-auth/internal/domain"
	"github.com/moonlander101/c8-auth/internal/ports"
)

type TicketService struct {
	repo        ports.TicketRepository
	jwtProvider ports.AuthTokenProvider
}

func NewTicketService(repo ports.TicketRepository, jwtProvider ports.AuthTokenProvider) ports.TicketService {
	return &TicketService{
		repo:        repo,
		jwtProvider: jwtProvider,
	}
}

func (s *TicketService) IssueTicket(ctx context.Context, token string) (*domain.Ticket, error) {
	authToken, err := s.jwtProvider.ValidateToken(token)
	if err != nil {
		return nil, err
	}

	randomBytes := make([]byte, 32)
	_, err = rand.Read(randomBytes)
	if err != nil {
		return nil, err
	}

	ticketID := base64.StdEncoding.EncodeToString(randomBytes)
	now := time.Now().Unix()

	ticket := &domain.Ticket{
		ID:        ticketID,
		IssuedBy:  authToken.Subject,
		CreatedAt: now,
		ExpiresAt: now + 60,
		Claimed:   false,
	}

	err = s.repo.Create(ctx, ticket)
	if err != nil {
		return nil, err
	}

	return ticket, nil
}

func (s *TicketService) ClaimTicket(ctx context.Context, cmd ports.ClaimTicketCommand) (*domain.Ticket, error) {
	ticket, err := s.repo.FindByID(ctx, cmd.Ticket)
	if err != nil {
		return nil, err
	}
	if ticket == nil {
		return nil, errors.New("ticket not found")
	}

	now := time.Now().Unix()
	if ticket.ExpiresAt < now {
		return nil, errors.New("ticket expired")
	}

	if ticket.Claimed {
		return nil, errors.New("ticket already claimed")
	}

	authToken, err := s.jwtProvider.ValidateToken(cmd.Token)
	if err != nil {
		return nil, errors.New("invalid token")
	}

	if ticket.IssuedBy != authToken.Subject {
		return nil, errors.New("ticket does not belong to user")
	}

	ticket.Claimed = true
	err = s.repo.Update(ctx, ticket)
	if err != nil {
		return nil, err
	}

	return ticket, nil
}
