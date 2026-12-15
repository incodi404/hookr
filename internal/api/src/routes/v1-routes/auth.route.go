package v1routes

import (
	"github.com/gin-gonic/gin"
	"github.com/incodi404/hookr.git/internal/api/src/controllers"
)

func AuthRoutes(
	rg *gin.RouterGroup,
	authControler *controllers.AuthController,
) {
	rg.GET("/signup/otp/generate", authControler.GenerateOtpForNewAccount)
}
