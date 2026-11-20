package authclient

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"net/http"
	"sync"
	"time"
)

const jwksCacheTTL = 5 * time.Minute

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

type jwksCache struct {
	keys      map[string]ed25519.PublicKey
	fetchedAt time.Time
	mu        sync.Mutex
}

// keyFor returns the public key for kid, invoking fetch to populate or refresh
// the cache when it is empty, stale, or missing the requested kid.
func (c *jwksCache) keyFor(kid string, fetch func() (map[string]ed25519.PublicKey, error)) (ed25519.PublicKey, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.fresh() {
		if key, ok := c.keys[kid]; ok {
			return key, nil
		}
	}

	keys, err := fetch()
	if err != nil {
		return nil, err
	}
	c.keys = keys
	c.fetchedAt = time.Now()

	if key, ok := c.keys[kid]; ok {
		return key, nil
	}
	return nil, tokenError("INVALID_TOKEN", fmt.Errorf("%w: no key for kid %q", ErrAuthFailed, kid))
}

func (c *jwksCache) fresh() bool {
	return c.keys != nil && time.Since(c.fetchedAt) <= jwksCacheTTL
}

func (c *Client) publicKeyFor(ctx context.Context, kid string) (ed25519.PublicKey, error) {
	return c.jwks.keyFor(kid, func() (map[string]ed25519.PublicKey, error) {
		return c.fetchJWKS(ctx)
	})
}

func (c *Client) fetchJWKS(ctx context.Context) (map[string]ed25519.PublicKey, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url("/.well-known/jwks.json"), nil)
	if err != nil {
		return nil, &ClientError{Operation: OperationFetchJWKS, Cause: err}
	}

	var jwks jwksResponse
	if err := c.doJSON(OperationFetchJWKS, req, &jwks); err != nil {
		return nil, err
	}

	keys := make(map[string]ed25519.PublicKey, len(jwks.Keys))
	for _, k := range jwks.Keys {
		if k.Kid == "" {
			continue
		}
		pubBytes, err := base64.RawURLEncoding.DecodeString(k.X)
		if err != nil || len(pubBytes) != ed25519.PublicKeySize {
			continue
		}
		keys[k.Kid] = ed25519.PublicKey(pubBytes)
	}
	if len(keys) == 0 {
		return nil, &ClientError{Operation: OperationFetchJWKS, StatusCode: http.StatusOK, Cause: fmt.Errorf("JWKS contains no usable keys")}
	}
	return keys, nil
}
