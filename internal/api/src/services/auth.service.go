package services

import (
	"context"
	"crypto/rand"
	"math/big"
	"strconv"

	"github.com/incodi404/hookr.git/internal/api/src/repositories"
	argoncrypto "github.com/incodi404/hookr.git/pkg/argon-crypto"
	"github.com/incodi404/hookr.git/pkg/models"
)

type AuthService struct {
	AuthRepo repositories.AuthRepository
	OTPRepo  repositories.OTPRepository
}

func NewAuthService(
	authRepo repositories.AuthRepository,
	otpRepo repositories.OTPRepository,
) *AuthService {
	return &AuthService{
		AuthRepo: authRepo,
		OTPRepo:  otpRepo,
	}
}

func (a *AuthService) generateOtpNumber() (int, error) {
	max := big.NewInt(100000)

	n, err := rand.Int(rand.Reader, max)
	if err != nil {
		return 0, err
	}

	return int(n.Int64()), nil
}

func (a *AuthService) GenerateOtpForNewAccount(
	ctx context.Context,
	email_id string,
) *models.ServiceError {
	// already existed email
	user, err := a.AuthRepo.GetUserByEmailId(ctx, email_id)
	if err != nil {
		return &models.ServiceError{
			StatusCode: 500,
			Message:    "Cannot check the email address",
		}
	}

	if user != nil {
		return &models.ServiceError{StatusCode: 403, Message: "Email ID already exists"}
	}

	// new email id
	generatedOtp, err := a.generateOtpNumber()
	if err != nil {
		return &models.ServiceError{
			StatusCode: 500,
			Message:    "Cannot generate otp",
		}
	}

	hashed_otp, err := argoncrypto.HashString(strconv.Itoa(generatedOtp))
	if err != nil {
		return &models.ServiceError{
			StatusCode: 500,
			Message:    "Failed to hash the OTP",
		}
	}

	// saving in redis
	if err := a.OTPRepo.StoreOtp(ctx, email_id, hashed_otp); err != nil {
		return &models.ServiceError{
			StatusCode: 500,
			Message:    "Failed to save OTP",
		}
	}

	return nil
}
