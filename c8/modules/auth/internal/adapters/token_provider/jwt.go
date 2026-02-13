package token_provider

import (
	"c8/modules/auth/internal/domain"
	"c8/modules/auth/ports"
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWTProvider struct {
	secretKey string
	issuer    string
	tokenTTL  time.Duration
	ticketTTL time.Duration
}

type jwtClaims struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}

type jwtTicketClaims struct {
	TicketID string `json:"ticket_id"`
	UserID   string `json:"user_id"`
	Claimed  bool   `json:"claimed"`
	jwt.RegisteredClaims
}

func NewJWTProvider(secretKey, issuer string, tokenTTL time.Duration, ticketTTL time.Duration) *JWTProvider {
	return &JWTProvider{
		secretKey: secretKey,
		issuer:    issuer,
		tokenTTL:  tokenTTL,
		ticketTTL: ticketTTL,
	}
}

func (p *JWTProvider) Generate(ctx context.Context, claims ports.TokenClaims) (ports.Token, error) {
	jwtClaims := jwtClaims{
		UserID: claims.UserID,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    p.issuer,
			Subject:   claims.UserID,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(p.tokenTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwtClaims)
	tokenString, err := token.SignedString([]byte(p.secretKey))
	if err != nil {
		return ports.Token{}, err
	}

	return ports.Token{Token: domain.Token{
		EncryptedToken: tokenString,
		TokenClaims: domain.TokenClaims{
			UserID: claims.UserID,
		},
	}}, nil
}

func (p *JWTProvider) Verify(ctx context.Context, tokenString string) (ports.Token, error) {
	token, err := jwt.ParseWithClaims(tokenString, &jwtClaims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(p.secretKey), nil
	})

	if err != nil {
		return ports.Token{}, err
	}

	if claims, ok := token.Claims.(*jwtClaims); ok && token.Valid {
		return ports.Token{
			Token: domain.Token{
				EncryptedToken: tokenString,
				TokenClaims: domain.TokenClaims{
					UserID: claims.UserID,
				},
			},
		}, nil
	}

	return ports.Token{}, errors.New("invalid token")
}

func (p *JWTProvider) GenerateTicket(ctx context.Context, claims ports.TicketClaims) (ports.Ticket, error) {
	ticketId := uuid.NewString()
	jwtClaims := jwtTicketClaims{
		TicketID: ticketId,
		UserID:   claims.UserID,
		Claimed:  false,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    p.issuer,
			Subject:   ticketId,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(p.ticketTTL)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwtClaims)
	tokenString, err := token.SignedString([]byte(p.secretKey))
	if err != nil {
		return ports.Ticket{}, err
	}

	return ports.Ticket{Ticket: domain.Ticket{
		ID:           ticketId,
		SignedTicket: tokenString,
		Claims: domain.TicketClaims{
			ID:      ticketId,
			UserID:  claims.UserID,
			Claimed: false,
		},
	}}, nil
}

func (p *JWTProvider) VerifyTicket(ctx context.Context, ticketString string) (ports.Ticket, error) {
	ticket, err := jwt.ParseWithClaims(ticketString, &jwtTicketClaims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(p.secretKey), nil
	})

	if err != nil {
		return ports.Ticket{}, err
	}

	if claims, ok := ticket.Claims.(*jwtTicketClaims); ok && ticket.Valid {
		return ports.Ticket{
			Ticket: domain.Ticket{
				ID:           claims.TicketID,
				SignedTicket: ticketString,
				Claims: domain.TicketClaims{
					ID:      claims.TicketID,
					UserID:  claims.UserID,
					Claimed: claims.Claimed,
				},
			},
		}, nil
	}

	return ports.Ticket{}, errors.New("invalid ticket")
}
