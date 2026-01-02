package auth

import (
	"c8/modules/auth/api"
	"c8/modules/auth/internal/adapters"
	"c8/modules/auth/internal/adapters/db"
	"c8/modules/auth/internal/services"
)

func BuildModule() api.AuthService {
	repo := db.NewDB()
	internalService := services.NewAuthService(repo)
	publicService := adapters.NewPublicAuthService(internalService)

	return publicService
}
