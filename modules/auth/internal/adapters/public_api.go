package adapters

import (
	"c8/modules/auth/api"
	"c8/modules/auth/internal/ports"
	"context"
)

type PublicAuthService struct {
	internal ports.AuthService
}

func (p PublicAuthService) Verify(ctx context.Context, token string) (api.Token, error) {
	res, err := p.internal.Verify(ctx, token)
	if err != nil {
		return api.Token{}, err
	}
	return api.Token{
		ID: res.UserID,
	}, nil
}

func NewPublicAuthService(internal ports.AuthService) PublicAuthService {
	return PublicAuthService{
		internal: internal,
	}
}
