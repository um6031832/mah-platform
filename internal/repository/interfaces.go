package repository

import (
	"context"
	"math-platform/internal/models"
	"time"
)

type UserRepository interface {
	//Postgres

	UserExistByUsername(ctx context.Context, username string) (bool, error)
	UserExistByEmail(ctx context.Context, email string) (bool, error)
	CreateUser(ctx context.Context, user *models.User) error
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	GetUserByUsername(ctx context.Context, username string) (*models.User, error)
	GetUserById(ctx context.Context, id uint64) (*models.User, error)
	UpdateUser(ctx context.Context, user *models.User) error

	//redis

	SaveTempUser(ctx context.Context, email string, user *models.TempUser, ttl time.Duration) error
	GetTempUser(ctx context.Context, email string) (*models.TempUser, error)
	DeleteTempUser(ctx context.Context, email string) error
}
