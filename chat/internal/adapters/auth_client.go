package adapters

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/moonlander101/c8-chat/internal/ports"
)

type AuthClient struct {
	BaseURL string
}

type authToken struct {
	Subject string `json:"sub"`
}

type authClientError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func NewAuthClient(BaseURL string) *AuthClient {
	return &AuthClient{BaseURL: BaseURL}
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
