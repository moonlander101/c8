package adapters

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"

	authclient "github.com/moonlander101/c8-auth/pkg/client"
	"github.com/moonlander101/c8-workspace/internal/domain"
	"github.com/moonlander101/c8-workspace/internal/ports"
)

type AuthClient struct {
	client *authclient.Client
}

func NewAuthClient(BaseURL, clientID, secret string) *AuthClient {
	return &AuthClient{client: authclient.New(BaseURL, clientID, secret)}
}

func (a *AuthClient) VerifyToken(ctx context.Context, cmd ports.VerifyTokenCmd) (ports.User, error) {
	principal, err := a.client.VerifyToken(ctx, cmd.TokenHeader)
	if err != nil {
		return ports.User{}, mapAuthClientError(err)
	}

	userType := ports.UserTypeUser
	if principal.Type == authclient.PrincipalTypeServiceAccount {
		userType = ports.UserTypeServiceAccount
	}

	return ports.User{ID: principal.Subject, Type: userType, Scopes: principal.Scopes}, nil
}

func (a *AuthClient) GetUsername(ctx context.Context, userID string) (string, error) {
	username, err := a.client.GetUsername(ctx, userID)
	return username, mapAuthClientError(err)
}

func (a *AuthClient) ExecuteWithAuth(ctx context.Context, req *http.Request) (*http.Response, error) {
	return a.client.ExecuteWithAuth(ctx, req)
}

func mapAuthClientError(err error) error {
	if err == nil {
		return nil
	}
	sentinel := domain.ErrAuthProvider
	var upstream *authclient.ClientError
	if errors.As(err, &upstream) {
		switch {
		case upstream.StatusCode >= http.StatusInternalServerError,
			upstream.StatusCode == http.StatusTooManyRequests:
			sentinel = domain.ErrAuthUnavailable
		case isAuthTransportFailure(err, upstream.StatusCode):
			sentinel = domain.ErrAuthUnavailable
		case upstream.Operation == authclient.OperationVerifyToken && upstream.StatusCode == http.StatusUnauthorized:
			sentinel = authCodeSentinel(upstream.Code)
		}
	} else {
		// Retain support for untyped errors from SDK consumers and older clients.
		switch {
		case errors.Is(err, authclient.ErrMissingAuthorization):
			sentinel = domain.ErrMissingAuthorization
		case errors.Is(err, authclient.ErrInvalidToken):
			sentinel = domain.ErrInvalidToken
		case errors.Is(err, authclient.ErrAuthFailed):
			sentinel = domain.ErrAuthFailed
		case isTransientTransportError(err):
			sentinel = domain.ErrAuthUnavailable
		}
	}
	return fmt.Errorf("%w: %w", sentinel, err)
}

func isAuthTransportFailure(err error, statusCode int) bool {
	if statusCode == 0 {
		return isTransientTransportError(err)
	}
	// After headers arrive, a bare EOF can mean empty or malformed JSON.
	// Typed network errors and cancellation still identify transport failures.
	var netErr net.Error
	return errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) ||
		errors.As(err, &netErr)
}

func authCodeSentinel(code string) error {
	switch code {
	case "MISSING_AUTHORIZATION":
		return domain.ErrMissingAuthorization
	case "TOKEN_EXPIRED":
		return domain.ErrTokenExpired
	case "INVALID_TOKEN":
		return domain.ErrInvalidToken
	case "INVALID_CLAIMS":
		return domain.ErrInvalidClaims
	case "UNEXPECTED_SIGNING_METHOD":
		return domain.ErrUnexpectedSigning
	default:
		return domain.ErrAuthFailed
	}
}
