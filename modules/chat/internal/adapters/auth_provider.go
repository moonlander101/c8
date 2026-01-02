package adapters

import (
	"c8/modules/auth/api"
	"c8/modules/chat/internal/ports"
	"context"
)

type AuthProvider struct {
	client api.AuthService
}

func (ap AuthProvider) Verify(ctx context.Context, token string) (ports.TokenValue, error) {
	res, err := ap.client.Verify(ctx, token)
	if err != nil {
		return ports.TokenValue{}, err
	}

	return ports.TokenValue{
		ID: res.ID,
	}, nil
}

func NewAuthProvider(client api.AuthService) ports.AuthProvider {
	return AuthProvider{
		client: client,
	}
}
