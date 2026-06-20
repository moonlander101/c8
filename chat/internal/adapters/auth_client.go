package adapters

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	authclient "github.com/moonlander101/c8-auth/pkg/client"
	"github.com/moonlander101/c8-chat/internal/ports"
)

type AuthClient struct {
	BaseURL    string
	client     *authclient.Client
	clientID   string
	secret     string
	tokenCache *TokenCache
}

type authClientError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type loginServiceAccountRequest struct {
	ClientID string `json:"client_id"`
	Secret   string `json:"secret"`
}

type loginServiceAccountResponse struct {
	ClientID    string `json:"service_account_id"`
	AccessToken string `json:"access_token"`
}

func NewAuthClient(BaseURL string) *AuthClient {
	return &AuthClient{BaseURL: BaseURL, client: authclient.New(BaseURL)}
}

func NewAuthClientWithCredentials(BaseURL, clientID, secret string, tokenCache *TokenCache) *AuthClient {
	return &AuthClient{
		BaseURL:    BaseURL,
		client:     authclient.New(BaseURL),
		clientID:   clientID,
		secret:     secret,
		tokenCache: tokenCache,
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

func (a *AuthClient) LoginServiceAccount() (string, error) {
	if a.clientID == "" || a.secret == "" {
		return "", fmt.Errorf("client credentials not configured")
	}

	url := strings.Join([]string{a.BaseURL, "/login/service"}, "")
	reqBody := loginServiceAccountRequest{
		ClientID: a.clientID,
		Secret:   a.secret,
	}
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return "", err
	}

	res, err := http.Post(url, "application/json", bytes.NewBuffer(bodyBytes))
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		var errContent authClientError
		if err := json.NewDecoder(res.Body).Decode(&errContent); err != nil {
			return "", fmt.Errorf("auth service error: %d", res.StatusCode)
		}
		return "", fmt.Errorf("auth service error: %s", errContent.Message)
	}

	var loginResp loginServiceAccountResponse
	err = json.NewDecoder(res.Body).Decode(&loginResp)
	if err != nil {
		return "", err
	}

	if a.tokenCache != nil {
		a.tokenCache.SetToken(loginResp.AccessToken, time.Now().Add(24*time.Hour))
	}

	return loginResp.AccessToken, nil
}

func (a *AuthClient) GetServiceAccessToken() (string, error) {
	if a.tokenCache == nil {
		return a.LoginServiceAccount()
	}

	token := a.tokenCache.GetToken()
	if token == "" || a.tokenCache.IsExpired() {
		return a.LoginServiceAccount()
	}

	return token, nil
}

func (a *AuthClient) ExecuteWithServiceAuth(req *http.Request) (*http.Response, error) {
	return a.ExecuteWithServiceAuthRetry(req, true)
}

func (a *AuthClient) ExecuteWithServiceAuthRetry(req *http.Request, retry bool) (*http.Response, error) {
	token, err := a.GetServiceAccessToken()
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "Bearer "+token)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}

	if res.StatusCode == http.StatusUnauthorized && retry {
		res.Body.Close()
		a.tokenCache.Clear()
		return a.ExecuteWithServiceAuthRetry(req, false)
	}

	return res, nil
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
