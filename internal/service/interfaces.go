package service

import (
	"context"
	"math-platform/internal/dto/request"
	"math-platform/internal/models"
)

type UserService interface {
	RegisterStart(ctx context.Context, req *request.RegisterRequest) error
	VerifyEmail(ctx context.Context, email, code string) (*models.User, error)
	Login(ctx context.Context, username, password string) (*models.User, error)
	GetUserById(ctx context.Context, id uint64) (*models.User, error)
}
