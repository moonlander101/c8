package authclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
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

type ClientTokens struct {
	AccessToken string `json:"access_token"`
}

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

type serviceAccountLoginRequest struct {
	ClientID string `json:"client_id"`
	Secret   string `json:"secret"`
}

type serviceAccountLoginResponse struct {
	ClientID    string `json:"service_account_id"`
	AccessToken string `json:"access_token"`
}

func New(baseURL, clientID, secret string) *Client {
	return &Client{
		BaseURL:    strings.TrimRight(baseURL, "/"),
		clientID:   clientID,
		secret:     secret,
		httpClient: &http.Client{Timeout: defaultTimeout},
		jwks:       &jwksCache{},
	}
}

func (c *Client) loginServiceAccount(ctx context.Context) (string, error) {
	if c.clientID == "" || c.secret == "" {
		return "", &ClientError{Operation: OperationLoginServiceAccount, Cause: ErrConfigMissing}
	}

	req, err := newJSONRequest(ctx, http.MethodPost, c.url("/login/service"), serviceAccountLoginRequest{
		ClientID: c.clientID,
		Secret:   c.secret,
	})
	if err != nil {
		return "", &ClientError{Operation: OperationLoginServiceAccount, Cause: err}
	}

	var loginResp serviceAccountLoginResponse
	if err := c.doJSON(OperationLoginServiceAccount, req, &loginResp); err != nil {
		return "", err
	}
	if loginResp.AccessToken == "" {
		return "", &ClientError{Operation: OperationLoginServiceAccount, StatusCode: http.StatusOK, Cause: fmt.Errorf("response is missing access_token")}
	}

	return loginResp.AccessToken, nil
}

func (c *Client) ExecuteWithAuth(ctx context.Context, req *http.Request) (*http.Response, error) {
	token, err := c.loginServiceAccount(ctx)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := c.httpClient.Do(req.WithContext(ctx))
	if err != nil {
		return nil, &ClientError{Operation: OperationExecuteWithAuth, Cause: err}
	}
	return res, nil
}

func (c *Client) VerifyToken(ctx context.Context, authorizationHeader string) (Principal, error) {
	token, err := extractBearerToken(authorizationHeader)
	if err != nil {
		code := "INVALID_TOKEN"
		if errors.Is(err, ErrMissingAuthorization) {
			code = "MISSING_AUTHORIZATION"
		}
		return Principal{}, tokenError(code, err)
	}

	kid, isEd25519, err := peekTokenHeader(token)
	if err != nil {
		return Principal{}, tokenError("INVALID_TOKEN", fmt.Errorf("%w: %w", ErrInvalidToken, err))
	}

	if isEd25519 || kid != "" {
		return c.verifyLocal(ctx, token, kid)
	}
	return c.verifyRemote(ctx, token)
}

func (c *Client) ClaimTicket(ctx context.Context, ticket string) (Ticket, error) {
	req, err := newJSONRequest(ctx, http.MethodPost, c.url("/tickets/claim"), claimTicketRequest{Ticket: ticket})
	if err != nil {
		return Ticket{}, &ClientError{Operation: OperationClaimTicket, Cause: err}
	}

	var claimed Ticket
	if err := c.doJSON(OperationClaimTicket, req, &claimed); err != nil {
		return Ticket{}, err
	}
	if claimed.ID == "" || claimed.IssuedBy == "" {
		return Ticket{}, &ClientError{Operation: OperationClaimTicket, StatusCode: http.StatusOK, Cause: fmt.Errorf("response is missing ticket identity")}
	}
	return claimed, nil
}

func (c *Client) GetUsername(ctx context.Context, userID string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url("/users/"+url.PathEscape(userID)+"/username"), nil)
	if err != nil {
		return "", &ClientError{Operation: OperationGetUsername, Cause: err}
	}
	res, err := c.ExecuteWithAuth(ctx, req)
	if err != nil {
		return "", err
	}
	var profile struct {
		Username string `json:"username"`
	}
	if err := readJSONResponse(OperationGetUsername, res, &profile); err != nil {
		return "", err
	}
	if strings.TrimSpace(profile.Username) == "" {
		return "", &ClientError{Operation: OperationGetUsername, StatusCode: res.StatusCode, Cause: fmt.Errorf("response is missing username")}
	}
	return profile.Username, nil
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
		if errors.Is(err, ErrInvalidToken) {
			return Principal{}, tokenError("UNEXPECTED_SIGNING_METHOD", fmt.Errorf("%w: %w", ErrAuthFailed, err))
		}
		if !errors.Is(err, jwt.ErrTokenSignatureInvalid) && errors.Is(err, jwt.ErrTokenExpired) {
			return Principal{}, tokenError("TOKEN_EXPIRED", fmt.Errorf("%w: %w", ErrInvalidToken, err))
		}
		if !errors.Is(err, jwt.ErrTokenSignatureInvalid) && errors.Is(err, jwt.ErrTokenInvalidClaims) {
			return Principal{}, tokenError("INVALID_CLAIMS", fmt.Errorf("%w: %w", ErrAuthFailed, err))
		}
		return Principal{}, tokenError("INVALID_TOKEN", fmt.Errorf("%w: %w", ErrAuthFailed, err))
	}

	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return Principal{}, tokenError("INVALID_CLAIMS", ErrInvalidToken)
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
		return Principal{}, &ClientError{Operation: OperationVerifyToken, Cause: err}
	}
	req.Header.Set("Authorization", "Bearer "+token)

	var resp authTokenResponse
	if err := c.doJSON(OperationVerifyToken, req, &resp); err != nil {
		return Principal{}, err
	}
	if resp.Subject == "" {
		return Principal{}, &ClientError{Operation: OperationVerifyToken, StatusCode: http.StatusOK, Cause: fmt.Errorf("response is missing subject")}
	}

	return Principal{
		Subject: resp.Subject,
		Type:    resolvePrincipalType(resp.Type, PrincipalTypeUser),
	}, nil
}

func (c *Client) doJSON(operation string, req *http.Request, out any) error {
	res, err := c.httpClient.Do(req)
	if err != nil {
		return &ClientError{Operation: operation, Cause: err}
	}
	return readJSONResponse(operation, res, out)
}

func readJSONResponse(operation string, res *http.Response, out any) error {
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode >= 300 {
		var errContent authClientError
		cause := error(ErrAuthFailed)
		if err := json.NewDecoder(res.Body).Decode(&errContent); err != nil {
			cause = fmt.Errorf("%w: %w", ErrAuthFailed, err)
		}
		return &ClientError{
			Operation: operation, StatusCode: res.StatusCode,
			Code: errContent.Code, Message: errContent.Message, Cause: cause,
		}
	}
	if out == nil {
		_, _ = io.Copy(io.Discard, res.Body)
		return nil
	}
	if err := json.NewDecoder(res.Body).Decode(out); err != nil {
		return &ClientError{Operation: operation, StatusCode: res.StatusCode, Cause: err}
	}
	return nil
}
