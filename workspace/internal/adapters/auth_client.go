package adapters

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/moonlander101/c8-workspace/internal/ports"
)

type AuthClient struct {
	BaseURL string
}

type AuthToken struct {
	Subject   string `json:"sub"`
	CreatedAt int64  `json:"created_at"`
	ExpiresAt int64  `json:"expires_at"`
}

type AuthClientError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func NewAuthClient(BaseURL string) *AuthClient {
	return &AuthClient{BaseURL: BaseURL}
}

func (a *AuthClient) VerifyToken(cmd ports.VerifyTokenCmd) (ports.User, error) {
	if cmd.TokenHeader == "" {
		return ports.User{}, ports.ErrMissingAuthorization
	}

	token := normalizeAuthorizationToken(cmd.TokenHeader)
	if token == "" {
		return ports.User{}, ports.ErrInvalidToken
	}

	url := strings.Join([]string{a.BaseURL, "/verify"}, "")
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return ports.User{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return ports.User{}, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		var errContent AuthClientError

		if err := json.NewDecoder(res.Body).Decode(&errContent); err != nil {
			return ports.User{}, ports.ErrAuthFailed
		}
		log.Println("auth client response : ", errContent)

		return ports.User{}, ports.ErrAuthFailed
	}

	var authToken AuthToken
	err = json.NewDecoder(res.Body).Decode(&authToken)
	if err != nil {
		return ports.User{}, err
	}

	return ports.User{ID: authToken.Subject}, nil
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
