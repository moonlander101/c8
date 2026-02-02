package adapters

import (
	authPorts "c8/modules/auth/ports"
	chatPorts "c8/modules/chat/ports"
	"context"
)

type AuthProvider struct {
	client authPorts.AuthService
}

func (ap AuthProvider) Verify(ctx context.Context, token string) (chatPorts.Principal, error) {
	res, err := ap.client.Verify(ctx, authPorts.VerifyRequest{EncryptedTokenToken: token})
	if err != nil {
		return chatPorts.Principal{}, err
	}

	return chatPorts.Principal{
		ID: res.UserID,
	}, nil
}

func NewAuthProvider(client authPorts.AuthService) chatPorts.AuthProvider {
	return AuthProvider{
		client: client,
	}
}
