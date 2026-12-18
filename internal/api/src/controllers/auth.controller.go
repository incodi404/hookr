package controllers

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/incodi404/hookr.git/internal/api/src/middlewares"
	"github.com/incodi404/hookr.git/internal/api/src/services"
	"github.com/incodi404/hookr.git/pkg/models/dto"
	"github.com/incodi404/hookr.git/pkg/utils"
)

type AuthController struct {
	AuthService *services.AuthService
}

func NewAuthController(
	authService *services.AuthService,
) *AuthController {
	return &AuthController{
		AuthService: authService,
	}
}

func (a *AuthController) GenerateOtpForNewAccount(c *gin.Context) {
	var reqBody dto.GenerateOTPReq

	if err := c.ShouldBindJSON(&reqBody); err != nil {
		c.Error(&middlewares.ApiError{
			Status:  http.StatusBadRequest,
			Message: "Email is required",
			Code:    "BAD_REQUEST",
		})
		return
	}

	fmt.Println("Email: ", reqBody.Email)

	utils.OK(c, nil, "OTP has been generated", nil)
}
