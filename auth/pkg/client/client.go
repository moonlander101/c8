package authclient

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

var (
	ErrMissingAuthorization = errors.New("missing authorization header")
	ErrInvalidToken         = errors.New("invalid token format")
	ErrAuthFailed           = errors.New("authentication failed")
)

type PrincipalType string

const (
	PrincipalTypeUser           PrincipalType = "user"
	PrincipalTypeServiceAccount PrincipalType = "service_account"
)

type Client struct {
	BaseURL  string
	clientID string
	secret   string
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
	CreatedAt int64  `json:"created_at"`
	ExpiresAt int64  `json:"expires_at"`
}

type authPublicKey struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Alg string `json:"alg"`
	Use string `json:"use"`
	Crv string `json:"crv"`
	X   string `json:"x"`
}

type jwksResponse struct {
	Keys []authPublicKey `json:"keys"`
}

type authClientError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type claimTicketRequest struct {
	Ticket string `json:"ticket"`
}

func New(baseURL string) *Client {
	return &Client{BaseURL: strings.TrimRight(baseURL, "/")}
}

func (c *Client) VerifyToken(authorizationHeader string) (Principal, error) {
	if authorizationHeader == "" {
		return Principal{}, ErrMissingAuthorization
	}

	token := normalizeAuthorizationToken(authorizationHeader)
	if token == "" {
		return Principal{}, ErrInvalidToken
	}

	parser := jwt.NewParser()
	jwtToken, _, err := parser.ParseUnverified(token, jwt.MapClaims{})
	if err != nil {
		return Principal{}, ErrInvalidToken
	}

	kid, _ := jwtToken.Header["kid"].(string)
	if kid != "" {
		return c.verifyWithJWKS(token, kid)
	}

	return c.verifyWithRemote(token)
}

func (c *Client) ClaimTicket(ticket string) (Ticket, error) {
	bodyBytes, err := json.Marshal(claimTicketRequest{Ticket: ticket})
	if err != nil {
		return Ticket{}, err
	}

	req, err := http.NewRequest(http.MethodPost, c.url("/tickets/claim"), bytes.NewBuffer(bodyBytes))
	if err != nil {
		return Ticket{}, err
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return Ticket{}, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		var errContent authClientError
		if err := json.NewDecoder(res.Body).Decode(&errContent); err != nil {
			return Ticket{}, fmt.Errorf("auth service error: %d", res.StatusCode)
		}

		return Ticket{}, fmt.Errorf("auth service error: %s", errContent.Message)
	}

	var claimedTicket Ticket
	if err := json.NewDecoder(res.Body).Decode(&claimedTicket); err != nil {
		return Ticket{}, err
	}

	return claimedTicket, nil
}

func (c *Client) verifyWithJWKS(token string, kid string) (Principal, error) {
	res, err := http.Get(c.url("/.well-known/jwks.json"))
	if err != nil {
		log.Println("Error fetching JWKS: ", err)
		return Principal{}, ErrAuthFailed
	}
	defer res.Body.Close()

	var jwks jwksResponse
	if err := json.NewDecoder(res.Body).Decode(&jwks); err != nil {
		log.Println("Error decoding JWKS response: ", err)
		return Principal{}, ErrAuthFailed
	}

	var matchingKey string
	for _, key := range jwks.Keys {
		if key.Kid == kid {
			matchingKey = key.X
			break
		}
	}

	if matchingKey == "" {
		log.Println("No matching key found for kid: ", kid)
		return Principal{}, ErrAuthFailed
	}

	pubKeyBytes, err := base64.RawURLEncoding.DecodeString(matchingKey)
	if err != nil {
		log.Println("Error decoding public key: ", err)
		return Principal{}, ErrAuthFailed
	}

	if len(pubKeyBytes) != ed25519.PublicKeySize {
		log.Println("Invalid public key size: ", len(pubKeyBytes))
		return Principal{}, ErrAuthFailed
	}

	pubKey := ed25519.PublicKey(pubKeyBytes)

	parsedToken, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodEd25519); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return pubKey, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return Principal{}, ErrInvalidToken
		}
		log.Println("Error verifying token: ", err)
		return Principal{}, ErrAuthFailed
	}

	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok {
		return Principal{}, ErrInvalidToken
	}

	subject, _ := claims["sub"].(string)

	return Principal{
		Subject: subject,
		Type:    PrincipalTypeServiceAccount,
		Scopes:  stringClaimSlice(claims["scopes"]),
	}, nil
}

func (c *Client) verifyWithRemote(token string) (Principal, error) {
	req, err := http.NewRequest(http.MethodGet, c.url("/verify"), nil)
	if err != nil {
		return Principal{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return Principal{}, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		var errContent authClientError
		if err := json.NewDecoder(res.Body).Decode(&errContent); err != nil {
			return Principal{}, ErrAuthFailed
		}
		log.Println("auth client response : ", errContent)
		return Principal{}, ErrAuthFailed
	}

	var authToken authTokenResponse
	if err := json.NewDecoder(res.Body).Decode(&authToken); err != nil {
		return Principal{}, err
	}

	return Principal{Subject: authToken.Subject, Type: PrincipalTypeUser, Scopes: []string{}}, nil
}

func (c *Client) url(path string) string {
	return c.BaseURL + path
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

func stringClaimSlice(value any) []string {
	switch typed := value.(type) {
	case []string:
		return append([]string(nil), typed...)
	case []interface{}:
		scopes := make([]string, 0, len(typed))
		for _, scope := range typed {
			text, ok := scope.(string)
			if ok {
				scopes = append(scopes, text)
			}
		}
		return scopes
	default:
		return []string{}
	}
}
