package service

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"log/slog"
	"time"

	"github.com/moonlander101/c8-auth/internal/domain"
	"github.com/moonlander101/c8-auth/internal/ports"
)

type TicketService struct {
	repo        ports.TicketRepository
	jwtProvider ports.AuthTokenProvider
	logger      *slog.Logger
}

func NewTicketService(repo ports.TicketRepository, jwtProvider ports.AuthTokenProvider, logger *slog.Logger) ports.TicketService {
	if logger == nil {
		logger = slog.Default()
	}
	return &TicketService{
		repo:        repo,
		jwtProvider: jwtProvider,
		logger:      logger.With(slog.String("component", "ticket_service")),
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

	s.logger.DebugContext(ctx, "ticket issued", slog.String("ticket_id", ticketID), slog.String("issued_by", authToken.Subject))
	return ticket, nil
}

func (s *TicketService) ClaimTicket(ctx context.Context, cmd ports.ClaimTicketCommand) (*domain.Ticket, error) {
	ticket, err := s.repo.FindByID(ctx, cmd.Ticket)
	if err != nil {
		return nil, err
	}
	if ticket == nil {
		return nil, domain.ErrTicketNotFound
	}

	now := time.Now().Unix()
	if ticket.ExpiresAt < now {
		return nil, domain.ErrTicketExpired
	}

	if ticket.Claimed {
		return nil, domain.ErrTicketClaimed
	}

	ticket.Claimed = true
	err = s.repo.Update(ctx, ticket)
	if err != nil {
		return nil, err
	}

	s.logger.DebugContext(ctx, "ticket claimed", slog.String("ticket_id", ticket.ID))
	return ticket, nil
}
