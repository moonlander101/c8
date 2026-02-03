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
	res, err := ap.client.Verify(ctx, authPorts.VerifyRequest{EncryptedToken: token})
	if err != nil {
		return chatPorts.Principal{}, err
	}

	return chatPorts.Principal{
		ID: res.UserID,
	}, nil
}

func (ap AuthProvider) VerifyTicket(ctx context.Context, ticket string, token string) error {
	err := ap.client.ClaimTicket(ctx, authPorts.ClaimTicketCommand{
		SignedTicket:   ticket,
		EncryptedToken: token,
	})
	if err != nil {
		return err
	}

	return nil
}

func NewAuthProvider(client authPorts.AuthService) chatPorts.AuthProvider {
	return AuthProvider{
		client: client,
	}
}
