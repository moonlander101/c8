package authclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const defaultTimeout = 10 * time.Second

var (
	ErrMissingAuthorization = errors.New("missing authorization header")
	ErrInvalidToken         = errors.New("invalid token format")
	ErrAuthFailed           = errors.New("authentication failed")
	ErrConfigMissing        = errors.New("auth client credentials not configured")
)

type PrincipalType string

const (
	PrincipalTypeUser           PrincipalType = "user"
	PrincipalTypeServiceAccount PrincipalType = "service_account"
)

type Client struct {
	BaseURL    string
	clientID   string
	secret     string
	httpClient *http.Client
	jwks       *jwksCache
}

type Principal struct {
	Subject string
	Type    PrincipalType
	Scopes  []string
}

type Ticket struct {
	ID        string `json:"id"`
	IssuedBy  string `json:"issued_by"`
	CreatedAt int64  `json:"created_at"`
	ExpiresAt int64  `json:"expires_at"`
	Claimed   bool   `json:"claimed"`
}

type authTokenResponse struct {
	Subject   string `json:"sub"`
	Type      string `json:"typ"`
	CreatedAt int64  `json:"created_at"`
	ExpiresAt int64  `json:"expires_at"`
}

type authClientError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type claimTicketRequest struct {
	Ticket string `json:"ticket"`
}

func (c *Client) VerifyToken(ctx context.Context, authorizationHeader string) (Principal, error) {
	token, err := extractBearerToken(authorizationHeader)
	if err != nil {
		return Principal{}, err
	}

	kid, isEd25519, err := peekTokenHeader(token)
	if err != nil {
		return Principal{}, ErrInvalidToken
	}

	if isEd25519 || kid != "" {
		return c.verifyLocal(ctx, token, kid)
	}
	return c.verifyRemote(ctx, token)
}

func (c *Client) ClaimTicket(ctx context.Context, ticket string) (Ticket, error) {
	req, err := newJSONRequest(ctx, http.MethodPost, c.url("/tickets/claim"), claimTicketRequest{Ticket: ticket})
	if err != nil {
		return Ticket{}, err
	}

	var claimed Ticket
	if err := c.doJSON(req, &claimed); err != nil {
		return Ticket{}, err
	}
	return claimed, nil
}

func (c *Client) url(path string) string {
	return c.BaseURL + path
}

func (c *Client) verifyLocal(ctx context.Context, token, kid string) (Principal, error) {
	pubKey, err := c.publicKeyFor(ctx, kid)
	if err != nil {
		return Principal{}, err
	}

	parsed, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodEd25519); !ok {
			return nil, fmt.Errorf("%w: unexpected signing method", ErrInvalidToken)
		}
		return pubKey, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return Principal{}, ErrInvalidToken
		}
		return Principal{}, fmt.Errorf("%w: %s", ErrAuthFailed, err)
	}

	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return Principal{}, ErrInvalidToken
	}

	return Principal{
		Subject: claimString(claims, "sub"),
		Type:    resolvePrincipalType(claimString(claims, "typ"), PrincipalTypeServiceAccount),
		Scopes:  stringClaimSlice(claims["scopes"]),
	}, nil
}

func (c *Client) verifyRemote(ctx context.Context, token string) (Principal, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url("/verify"), nil)
	if err != nil {
		return Principal{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	var resp authTokenResponse
	if err := c.doJSON(req, &resp); err != nil {
		return Principal{}, err
	}

	return Principal{
		Subject: resp.Subject,
		Type:    resolvePrincipalType(resp.Type, PrincipalTypeUser),
	}, nil
}

func (c *Client) doJSON(req *http.Request, out any) error {
	res, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		var errContent authClientError
		if err := json.NewDecoder(res.Body).Decode(&errContent); err != nil {
			return fmt.Errorf("%w: status %d", ErrAuthFailed, res.StatusCode)
		}
		return fmt.Errorf("%w: %s", ErrAuthFailed, errContent.Message)
	}
	if out == nil {
		_, _ = io.Copy(io.Discard, res.Body)
		return nil
	}
	return json.NewDecoder(res.Body).Decode(out)
}
