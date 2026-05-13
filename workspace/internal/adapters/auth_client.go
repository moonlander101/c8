package adapters

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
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

type AuthPublicKey struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Alg string `json:"alg"`
	Use string `json:"use"`
	Crv string `json:"crv"`
	X   string `json:"x"`
}

type JWKS struct {
	Keys []AuthPublicKey `json:"keys"`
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

	parser := jwt.NewParser()
	jwtToken, _, err := parser.ParseUnverified(token, jwt.MapClaims{})
	if err != nil {
		return ports.User{}, ports.ErrInvalidToken
	}

	kid, _ := jwtToken.Header["kid"].(string)

	if kid != "" {
		return a.verifyWithJWKS(token, kid)
	}

	return a.verifyWithRemote(token)
}

func (a *AuthClient) verifyWithJWKS(token string, kid string) (ports.User, error) {
	jwksURL := strings.Join([]string{a.BaseURL, "/.well-known/jwks.json"}, "")
	res, err := http.Get(jwksURL)
	if err != nil {
		log.Println("Error fetching JWKS: ", err)
		return ports.User{}, ports.ErrAuthFailed
	}
	defer res.Body.Close()

	var jwks JWKS
	if err := json.NewDecoder(res.Body).Decode(&jwks); err != nil {
		log.Println("Error decoding JWKS response: ", err)
		return ports.User{}, ports.ErrAuthFailed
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
		return ports.User{}, ports.ErrAuthFailed
	}

	pubKeyBytes, err := base64.RawURLEncoding.DecodeString(matchingKey)
	if err != nil {
		log.Println("Error decoding public key: ", err)
		return ports.User{}, ports.ErrAuthFailed
	}

	if len(pubKeyBytes) != ed25519.PublicKeySize {
		log.Println("Invalid public key size: ", len(pubKeyBytes))
		return ports.User{}, ports.ErrAuthFailed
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
			return ports.User{}, ports.ErrInvalidToken
		}
		log.Println("Error verifying token: ", err)
		return ports.User{}, ports.ErrAuthFailed
	}

	claims, ok := parsedToken.Claims.(jwt.MapClaims)
	if !ok {
		return ports.User{}, ports.ErrInvalidToken
	}

	subject, _ := claims["sub"].(string)
	scopes, _ := claims["scopes"].([]string)

	return ports.User{ID: subject, Type: ports.UserTypeServiceAccount, Scopes: scopes}, nil
}

func (a *AuthClient) verifyWithRemote(token string) (ports.User, error) {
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

	return ports.User{ID: authToken.Subject, Type: ports.UserTypeUser, Scopes: []string{}}, nil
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
