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
		return ports.User{}, &ports.AuthClientError{
			Code:    "MISSING_AUTHORIZATION",
			Message: "missing authorization header",
		}
	}

	token := normalizeAuthorizationToken(cmd.TokenHeader)
	if token == "" {
		return ports.User{}, &ports.AuthClientError{
			Code:    "INVALID_TOKEN",
			Message: "invalid token format",
		}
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
		var errRes struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		}
		json.NewDecoder(res.Body).Decode(&errRes)
		if errRes.Code == "" {
			errRes.Code = "AUTH_ERROR"
			errRes.Message = fmt.Sprintf("auth service error: %d", res.StatusCode)
		}
		return ports.User{}, &ports.AuthClientError{
			Code:    errRes.Code,
			Message: errRes.Message,
		}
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
