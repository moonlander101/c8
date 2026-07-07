package authclient

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

func newJSONRequest(ctx context.Context, method, url string, body any) (*http.Request, error) {
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewBuffer(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	return req, nil
}

func peekTokenHeader(token string) (kid string, isEd25519 bool, err error) {
	t, _, err := jwt.NewParser().ParseUnverified(token, jwt.MapClaims{})
	if err != nil {
		return "", false, err
	}
	kid, _ = t.Header["kid"].(string)
	alg, _ := t.Header["alg"].(string)
	return kid, alg == "EdDSA", nil
}

func extractBearerToken(header string) (string, error) {
	header = strings.TrimSpace(header)
	if header == "" {
		return "", ErrMissingAuthorization
	}

	token, found := strings.CutPrefix(header, "Bearer ")
	if !found {
		token, found = strings.CutPrefix(header, "bearer ")
	}
	if !found {
		return "", ErrInvalidToken
	}

	token = strings.Trim(token, `"`)
	if token == "" {
		return "", ErrInvalidToken
	}
	return token, nil
}

func resolvePrincipalType(read string, fallback PrincipalType) PrincipalType {
	switch PrincipalType(read) {
	case PrincipalTypeUser, PrincipalTypeServiceAccount:
		return PrincipalType(read)
	default:
		return fallback
	}
}

func claimString(claims jwt.MapClaims, key string) string {
	if v, ok := claims[key].(string); ok {
		return v
	}
	return ""
}

func stringClaimSlice(value any) []string {
	switch typed := value.(type) {
	case []string:
		return append([]string(nil), typed...)
	case []interface{}:
		scopes := make([]string, 0, len(typed))
		for _, scope := range typed {
			if text, ok := scope.(string); ok {
				scopes = append(scopes, text)
			}
		}
		return scopes
	default:
		return []string{}
	}
}
