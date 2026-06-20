package adapters

import (
	"errors"

	authclient "github.com/moonlander101/c8-auth/pkg/client"
	"github.com/moonlander101/c8-workspace/internal/ports"
)

type AuthClient struct {
	client *authclient.Client
}

func NewAuthClient(BaseURL string) *AuthClient {
	return &AuthClient{client: authclient.New(BaseURL)}
}

func (a *AuthClient) VerifyToken(cmd ports.VerifyTokenCmd) (ports.User, error) {
	principal, err := a.client.VerifyToken(cmd.TokenHeader)
	if err != nil {
		return ports.User{}, mapAuthClientError(err)
	}

	userType := ports.UserTypeUser
	if principal.Type == authclient.PrincipalTypeServiceAccount {
		userType = ports.UserTypeServiceAccount
	}

	return ports.User{ID: principal.Subject, Type: userType, Scopes: principal.Scopes}, nil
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
