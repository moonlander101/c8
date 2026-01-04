package auth

import (
	"time"

	"c8/modules/auth/config"
	"c8/modules/auth/internal/adapters/db"
	"c8/modules/auth/internal/adapters/token_provider"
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

	authService := services.NewAuthService(repo, tokenProvider)

	return authService
}
