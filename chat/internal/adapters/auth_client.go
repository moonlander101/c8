package adapters

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"

	authclient "github.com/moonlander101/c8-auth/pkg/client"
	"github.com/moonlander101/c8-chat/internal/ports"
)

type AuthClient struct {
	BaseURL string
	client  *authclient.Client
	logger  *slog.Logger
}

func NewAuthClient(BaseURL, clientID, secret string, logger *slog.Logger) *AuthClient {
	if logger == nil {
		logger = slog.Default()
	}
	return &AuthClient{
		BaseURL: BaseURL,
		client:  authclient.New(BaseURL, clientID, secret),
		logger:  logger.With(slog.String("component", "auth_client")),
	}
}

func (a *AuthClient) ClaimTicket(ctx context.Context, cmd ports.ClaimTicketCommand) (ports.Ticket, error) {
	claimedTicket, err := a.client.ClaimTicket(ctx, cmd.Ticket)
	if err != nil {
		return ports.Ticket{}, err
	}

	return ports.Ticket{
		ID:        claimedTicket.ID,
		IssuedBy:  claimedTicket.IssuedBy,
		CreatedAt: claimedTicket.CreatedAt,
		ExpiresAt: claimedTicket.ExpiresAt,
		Claimed:   claimedTicket.Claimed,
	}, nil
}

func (a *AuthClient) VerifyToken(ctx context.Context, cmd ports.VerifyTokenCmd) (ports.AuthPrincipal, error) {
	principal, err := a.client.VerifyToken(ctx, cmd.TokenHeader)
	if err != nil {
		return ports.AuthPrincipal{}, mapAuthClientError(err)
	}
	return mapAuthPrincipal(principal)
}

func (a *AuthClient) ExecuteWithAuth(ctx context.Context, req *http.Request) (*http.Response, error) {
	return a.client.ExecuteWithAuth(ctx, req)
}

func mapAuthPrincipal(principal authclient.Principal) (ports.AuthPrincipal, error) {
	var principalType ports.AuthPrincipalType
	switch principal.Type {
	case authclient.PrincipalTypeUser:
		principalType = ports.AuthPrincipalTypeUser
	case authclient.PrincipalTypeServiceAccount:
		principalType = ports.AuthPrincipalTypeServiceAccount
	default:
		return ports.AuthPrincipal{}, ports.ErrInvalidToken
	}

	return ports.AuthPrincipal{ID: principal.Subject, Type: principalType, Scopes: principal.Scopes}, nil
}

// TODO: Preserve Auth's specific rejection codes for invalid or expired tokens.
func mapAuthClientError(err error) error {
	var upstream *authclient.ClientError
	var networkError net.Error
	var operationError *net.OpError
	switch {
	case errors.As(err, &upstream) && (upstream.StatusCode >= http.StatusInternalServerError ||
		upstream.StatusCode == http.StatusTooManyRequests):
		return ports.ErrAuthUnavailable
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled),
		errors.As(err, &operationError), errors.As(err, &networkError) && networkError.Timeout():
		return ports.ErrAuthUnavailable
	case errors.Is(err, authclient.ErrMissingAuthorization):
		return ports.ErrMissingAuthorization
	case errors.Is(err, authclient.ErrInvalidToken):
		return ports.ErrInvalidToken
	case errors.Is(err, authclient.ErrAuthFailed):
		return ports.ErrAuthFailed
	default:
		return err
	}
}
