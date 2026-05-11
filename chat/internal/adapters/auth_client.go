package adapters

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/moonlander101/c8-chat/internal/ports"
)

type AuthClient struct {
	BaseURL    string
	clientID   string
	secret     string
	tokenCache *TokenCache
}

type authToken struct {
	Subject string `json:"sub"`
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
	return &AuthClient{BaseURL: BaseURL}
}

func NewAuthClientWithCredentials(BaseURL, clientID, secret string, tokenCache *TokenCache) *AuthClient {
	return &AuthClient{
		BaseURL:    BaseURL,
		clientID:   clientID,
		secret:     secret,
		tokenCache: tokenCache,
	}
}

func (a *AuthClient) ClaimTicket(cmd ports.ClaimTicketCommand) (ports.Ticket, error) {
	url := strings.Join([]string{a.BaseURL, "/tickets/claim"}, "")
	res, err := http.Post(url, "application/json", strings.NewReader(`{"ticket":"`+cmd.Ticket+`"}`))
	if err != nil {
		return ports.Ticket{}, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return ports.Ticket{}, fmt.Errorf("auth service error: %d", res.StatusCode)
	}

	var ticket ports.Ticket
	err = json.NewDecoder(res.Body).Decode(&ticket)
	if err != nil {
		return ports.Ticket{}, err
	}

	return ticket, nil
}

func (a *AuthClient) VerifyToken(cmd ports.VerifyTokenCmd) (ports.AuthUser, error) {
	if cmd.TokenHeader == "" {
		return ports.AuthUser{}, ports.ErrMissingAuthorization
	}

	token := normalizeAuthorizationToken(cmd.TokenHeader)
	if token == "" {
		return ports.AuthUser{}, ports.ErrInvalidToken
	}

	url := strings.Join([]string{a.BaseURL, "/verify"}, "")
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return ports.AuthUser{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return ports.AuthUser{}, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		var errContent authClientError
		if err := json.NewDecoder(res.Body).Decode(&errContent); err != nil {
			return ports.AuthUser{}, ports.ErrAuthFailed
		}
		log.Println("auth client response: ", errContent)
		return ports.AuthUser{}, ports.ErrAuthFailed
	}

	var auth authToken
	if err := json.NewDecoder(res.Body).Decode(&auth); err != nil {
		return ports.AuthUser{}, err
	}

	return ports.AuthUser{ID: auth.Subject}, nil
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

func normalizeAuthorizationToken(authorizationHeader string) string {
	authorizationHeader = strings.TrimSpace(authorizationHeader)
	if authorizationHeader == "" {
		return ""
	}

	parts := strings.Fields(authorizationHeader)
	if len(parts) >= 2 && strings.EqualFold(parts[0], "Bearer") {
		return strings.Trim(parts[1], "\"")
	}

	return strings.TrimPrefix(strings.Trim(authorizationHeader, "\""), " ")
}
