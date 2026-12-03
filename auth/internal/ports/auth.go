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

type LoginServiceAccountCommand struct {
	ClientID string `json:"client_id"`
	Secret   string `json:"secret"`
}

type LoginServiceAccountResult struct {
	ClientID    string `json:"service_account_id"`
	AccessToken string `json:"access_token"`
}

type LoginResult struct {
	UserID      string `json:"user_id"`
	AccessToken string `json:"access_token"`
}

type AuthService interface {
	Register(ctx context.Context, cmd RegisterCommand) error
	Login(ctx context.Context, cmd LoginCommand) (*LoginResult, error)
	LoginServiceAccount(ctx context.Context, cmd LoginServiceAccountCommand) (*LoginServiceAccountResult, error)
	GetUsername(ctx context.Context, userID string) (string, error)
}
