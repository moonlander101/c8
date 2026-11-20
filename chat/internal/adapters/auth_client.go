package adapters

import (
	"context"
	"errors"
	"log/slog"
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

func (a *AuthClient) VerifyToken(ctx context.Context, cmd ports.VerifyTokenCmd) (ports.AuthUser, error) {
	principal, err := a.client.VerifyToken(ctx, cmd.TokenHeader)
	if err != nil {
		return ports.AuthUser{}, mapAuthClientError(err)
	}

	return ports.AuthUser{ID: principal.Subject}, nil
}

func (a *AuthClient) ExecuteWithAuth(ctx context.Context, req *http.Request) (*http.Response, error) {
	return a.client.ExecuteWithAuth(ctx, req)
}

// TODO: Adopt workspace/internal/adapters/auth_client.go's ClientError translation:
// inspect operation/status/code, preserve causes, and translate to domain
// sentinels, including transport failures after response headers arrive.
func mapAuthClientError(err error) error {
	switch {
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
