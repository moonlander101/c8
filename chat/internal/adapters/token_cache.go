package adapters

import (
	"sync"
	"time"
)

type TokenCache struct {
	AccessToken string
	ExpiresAt   time.Time
	mu          sync.RWMutex
}

func NewTokenCache() *TokenCache {
	return &TokenCache{}
}

func (tc *TokenCache) GetToken() string {
	tc.mu.RLock()
	defer tc.mu.RUnlock()
	return tc.AccessToken
}

func (tc *TokenCache) SetToken(accessToken string, expiresAt time.Time) {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	tc.AccessToken = accessToken
	tc.ExpiresAt = expiresAt
}

func (tc *TokenCache) IsExpired() bool {
	tc.mu.RLock()
	defer tc.mu.RUnlock()
	return time.Now().After(tc.ExpiresAt)
}

func (tc *TokenCache) Clear() {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	tc.AccessToken = ""
	tc.ExpiresAt = time.Time{}
}
