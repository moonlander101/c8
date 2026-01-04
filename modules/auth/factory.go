package auth

import (
	"net/http"
	"time"

	"c8/modules/auth/config"
	"c8/modules/auth/internal/adapters/db"
	"c8/modules/auth/internal/adapters/password"
	"c8/modules/auth/internal/adapters/token_provider"
	"c8/modules/auth/internal/adapters/web_server"
	"c8/modules/auth/internal/services"
	"c8/modules/auth/ports"
)

func BuildModule() ports.AuthService {
	repo := db.NewDB()
	settings := config.LoadFromEnv()
	tokenProvider := token_provider.NewJWTProvider(
		settings.JWTSecret,
		"c8-auth",
		time.Duration(settings.JWTDuration)*time.Minute,
	)

	passwordProvider := password.NewPasswordProvider(
		password.Params{
			Memory:      settings.PasswordHashMemory,
			Time:        settings.PasswordHashTime,
			Parallelism: settings.PasswordHashParallelism,
			SaltLength:  settings.SaltLength,
			KeyLength:   settings.KeyLength,
		},
	)

	authService := services.NewAuthService(repo, tokenProvider, passwordProvider)
	return authService
}

func BuildRouter(authService ports.AuthService) http.Handler {
	mux := http.NewServeMux()

	authRouteBuilder := web_server.NewRouteBuilder(authService)
	mux.Handle("/", authRouteBuilder.Build())

	return mux
}
