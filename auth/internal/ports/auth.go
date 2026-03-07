package ports

import "context"

type RegisterCommand struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginCommand struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResult struct {
	UserID      string `json:"user_id"`
	AccessToken string `json:"access_token"`
}

type AuthService interface {
	Register(ctx context.Context, cmd RegisterCommand) error
	Login(ctx context.Context, cmd LoginCommand) (*LoginResult, error)
}
