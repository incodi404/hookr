package api

import (
	"github.com/incodi404/hookr.git/internal/api/src/controllers"
	"github.com/incodi404/hookr.git/internal/api/src/dependencies"
	"github.com/incodi404/hookr.git/internal/api/src/repositories"
	"github.com/incodi404/hookr.git/internal/api/src/services"
)

func Init(deps dependencies.Dependencies) dependencies.Controlles {
	// ---------------------- Auth ----------------------
	// repos
	otpRepo := repositories.NewRedisOTPRepository(deps.RedisClient)
	authRepo := repositories.NewPGAuthRepository(deps.Db, deps.Queries)

	// service
	authService := services.NewAuthService(authRepo, otpRepo)

	// controller
	authController := controllers.NewAuthController(authService)

	return dependencies.Controlles{
		AuthController: authController,
	}
}
