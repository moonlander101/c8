package adapters

import (
	"encoding/json"
	"fmt"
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

func NewAuthClient(BaseURL string) *AuthClient {
	return &AuthClient{BaseURL: BaseURL}
}

func (a *AuthClient) VerifyToken(cmd ports.VerifyTokenCmd) (ports.User, error) {
	if cmd.TokenHeader == "" {
		return ports.User{}, fmt.Errorf("empty token")
	}

	token := normalizeAuthorizationToken(cmd.TokenHeader)
	if token == "" {
		return ports.User{}, fmt.Errorf("invalid token")
	}

	url := strings.Join([]string{a.BaseURL, "/verify"}, "")
	req, err := http.NewRequest("POST", url, strings.NewReader(`{"token":"`+token+`"}`))
	if err != nil {
		return ports.User{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return ports.User{}, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return ports.User{}, fmt.Errorf("auth service error: %d", res.StatusCode)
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
