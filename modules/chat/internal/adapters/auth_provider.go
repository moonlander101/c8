package adapters

import (
	authPorts "c8/modules/auth/ports"
	chatPorts "c8/modules/chat/ports"
	"context"
)

type AuthProvider struct {
	client authPorts.AuthService
}

func (ap AuthProvider) Verify(ctx context.Context, token string) (chatPorts.TokenValue, error) {
	res, err := ap.client.Verify(ctx, authPorts.VerifyRequest{Token: token})
	if err != nil {
		return chatPorts.TokenValue{}, err
	}

	return chatPorts.TokenValue{
		ID: res.UserID,
	}, nil
}

func NewAuthProvider(client authPorts.AuthService) chatPorts.AuthProvider {
	return AuthProvider{
		client: client,
	}
}
