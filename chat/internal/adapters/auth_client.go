package adapters

import (
	"errors"
	"net/http"

	authclient "github.com/moonlander101/c8-auth/pkg/client"
	"github.com/moonlander101/c8-chat/internal/ports"
)

type AuthClient struct {
	BaseURL string
	client  *authclient.Client
}

func NewAuthClient(BaseURL string) *AuthClient {
	return &AuthClient{BaseURL: BaseURL, client: authclient.New(BaseURL)}
}

func NewAuthClientWithCredentials(BaseURL, clientID, secret string) *AuthClient {
	return &AuthClient{
		BaseURL: BaseURL,
		client:  authclient.NewWithServiceAccount(BaseURL, clientID, secret),
	}
}

func (a *AuthClient) ClaimTicket(cmd ports.ClaimTicketCommand) (ports.Ticket, error) {
	claimedTicket, err := a.client.ClaimTicket(cmd.Ticket)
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

func (a *AuthClient) VerifyToken(cmd ports.VerifyTokenCmd) (ports.AuthUser, error) {
	principal, err := a.client.VerifyToken(cmd.TokenHeader)
	if err != nil {
		return ports.AuthUser{}, mapAuthClientError(err)
	}

	return ports.AuthUser{ID: principal.Subject}, nil
}

func (a *AuthClient) ExecuteWithAuth(req *http.Request) (*http.Response, error) {
	return a.client.ExecuteWithAuth(req)
}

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
