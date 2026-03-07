package adapters

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/moonlander101/c8-chat/internal/ports"
)

type AuthClient struct {
	BaseURL string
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
