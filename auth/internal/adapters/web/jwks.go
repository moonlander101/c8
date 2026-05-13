package web

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"net/http"

	"github.com/moonlander101/c8-auth/internal/adapters/tokens"
)

type JWKSHandler struct {
	provider *tokens.JWTProvider
}

func NewJWKSHandler(provider *tokens.JWTProvider) *JWKSHandler {
	return &JWKSHandler{provider: provider}
}

type jwksResponse struct {
	Keys []jwk `json:"keys"`
}

type jwk struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Alg string `json:"alg"`
	Use string `json:"use"`
	Crv string `json:"crv"`
	X   string `json:"x"`
}

func (h *JWKSHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	pubKey, kid := h.provider.PublicKey()

	resp := jwksResponse{
		Keys: []jwk{
			{
				Kty: "OKP",
				Kid: kid,
				Alg: "EdDSA",
				Use: "sig",
				Crv: "Ed25519",
				X:   encodeBase64RawURL(pubKey),
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

func encodeBase64RawURL(key ed25519.PublicKey) string {
	return base64.RawURLEncoding.EncodeToString(key)
}
