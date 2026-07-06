package authclient

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

type serviceAccountLoginRequest struct {
	ClientID string `json:"client_id"`
	Secret   string `json:"secret"`
}

type serviceAccountLoginResponse struct {
	ClientID    string `json:"service_account_id"`
	AccessToken string `json:"access_token"`
}

func NewWithServiceAccount(baseURL, clientID, secret string) *Client {
	return &Client{
		BaseURL:  strings.TrimRight(baseURL, "/"),
		clientID: clientID,
		secret:   secret,
	}
}

func (c *Client) loginServiceAccount() (string, error) {
	if c.clientID == "" || c.secret == "" {
		return "", fmt.Errorf("service account credentials not configured")
	}

	body, err := json.Marshal(serviceAccountLoginRequest{
		ClientID: c.clientID,
		Secret:   c.secret,
	})
	if err != nil {
		return "", err
	}

	req, err := http.NewRequest(http.MethodPost, c.url("/login/service"), bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("auth service error: %d", res.StatusCode)
	}

	var loginResp serviceAccountLoginResponse
	if err := json.NewDecoder(res.Body).Decode(&loginResp); err != nil {
		return "", err
	}

	return loginResp.AccessToken, nil
}

func (c *Client) ExecuteWithAuth(req *http.Request) (*http.Response, error) {
	token, err := c.loginServiceAccount()
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	return http.DefaultClient.Do(req)
}
