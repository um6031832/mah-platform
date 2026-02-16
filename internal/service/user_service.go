package service

import (
	"context"
	"crypto/subtle"
	"fmt"
	"log/slog"
	"math-platform/internal/apperrors"
	"math-platform/internal/dto/request"
	"math-platform/internal/logger"
	"math-platform/internal/models"
	"math-platform/internal/repository"
	"math-platform/internal/utils"
	"time"
)

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

// начинаем регистрацию ученика
func (r *userService) RegisterStart(ctx context.Context, req *request.RegisterRequest) error {
	exists, err := r.repo.UserExistByUsername(ctx, req.Username)
	if err != nil {
		logger.Slog(ctx, slog.LevelError, "failed to check username", "error", err)
		return fmt.Errorf("failed to check username: %w", err)
	}

	if exists {
		logger.Slog(ctx, slog.LevelError, "username already exists", "username", req.Username)
		return apperrors.ErrUsernameAlreadyExists
	}

	exists, err = r.repo.UserExistByEmail(ctx, req.Email)
	if err != nil {
		logger.Slog(ctx, slog.LevelError, "failed to check email", "error", err)
		return fmt.Errorf("failed to check email: %w", err)
	}

	if exists {
		logger.Slog(ctx, slog.LevelError, "email already exists", "email", req.Email)
		return apperrors.ErrEmailAlreadyExists
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		logger.Slog(ctx, slog.LevelError, "failed to hash password", "error", err)
		return fmt.Errorf("failed to hashed password: %w", err)
	}

	generatedCode := utils.GenerationCode()

	reqRedis := models.TempUser{
		Email:        req.Email,
		Username:     req.Username,
		PasswordHash: hashedPassword,
		FullName:     req.FullName,
		Code:         generatedCode,
		Class:        req.Class,
	}

	if err = r.repo.SaveTempUser(ctx, req.Email, &reqRedis, 15*time.Minute); err != nil {
		logger.Slog(ctx, slog.LevelError, "failed to Save temp user", req.Email, "error", err)
		return fmt.Errorf("failed to SaveTempUser: %w", err)
	}

	err = SendVerificationCode(ctx, req.Email, generatedCode)

	if err != nil {
		logger.Slog(ctx, slog.LevelError, "failed to send verification code", "error", err)
		return apperrors.ErrSendVerificationCode
	}

	logger.Slog(ctx, slog.LevelInfo, "verification code sent", "email", req.Email)

	return nil
}

// проверяем код для подвеождение email
func (r *userService) VerifyEmail(ctx context.Context, email, code string) (*models.User, error) {
	tempUser, err := r.repo.GetTempUser(ctx, email)
	if err != nil {
		logger.Slog(ctx, slog.LevelError, "failed to find temp user from redis", "error", err)
		return nil, apperrors.ErrFindTempUser
	}

	if subtle.ConstantTimeCompare([]byte(code), []byte(tempUser.Code)) == 0 {
		logger.Slog(ctx, slog.LevelError, "invalid verification code", "email", email)
		return nil, apperrors.ErrInvalidCode
	}

	user := &models.User{
		Username:     tempUser.Username,
		Email:        tempUser.Email,
		PasswordHash: tempUser.PasswordHash,
		FullName:     tempUser.FullName,
		Class:        tempUser.Class,
		Role:         "student",
	}

	if err = r.repo.CreateUser(ctx, user); err != nil {
		logger.Slog(ctx, slog.LevelError, "failed to create user", "email", email, "error", err)
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	if err = r.repo.DeleteTempUser(ctx, email); err != nil {
		logger.Slog(ctx, slog.LevelError, "failed to delete temp user", "email", email, "error", err)
		//todo так  как  уже пользовател создан в базу не возврашаем ошибку потом в ручную удалить
	}

	logger.Slog(ctx, slog.LevelInfo, "user created", "email", email)

	return user, nil
}

func (r *userService) Login(ctx context.Context, username, password string) (*models.User, error) {
	user, err := r.repo.GetUserByUsername(ctx, username)
	if err != nil {
		logger.Slog(ctx, slog.LevelWarn, "user not found", "username", username)
		return nil, apperrors.ErrInvalidCredentials // ne pokazhem kakaya imenno problema
	}

	if err = utils.CheckPassword(user.PasswordHash, password); err != nil {
		logger.Slog(ctx, slog.LevelWarn, "invalid password", "username", username)
		return nil, apperrors.ErrInvalidCredentials //ne pokazhem kakaya imenno problema
	}

	logger.Slog(ctx, slog.LevelInfo, "user fined", "username", username)
	return user, nil
}

func (r *userService) GetUserById(ctx context.Context, id uint64) (*models.User, error) {
	return r.repo.GetUserById(ctx, id)
}
