package auth

import (
	"c8/modules/auth/internal/adapters/db"
	"c8/modules/auth/internal/services"
	"c8/modules/auth/ports"
)

func BuildModule() ports.AuthService {
	repo := db.NewDB()
	authService := services.NewAuthService(repo)

	return authService
}
