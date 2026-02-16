package handler

import (
	"errors"
	"log/slog"
	"math-platform/internal/apperrors"
	"math-platform/internal/config"
	"math-platform/internal/dto/request"
	"math-platform/internal/dto/response"
	"math-platform/internal/logger"
	"math-platform/internal/service"
	"math-platform/internal/utils"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

type UserHandler struct {
	service service.UserService
	jwt     *utils.JWTValidator
	cfg     *config.Config
}

func NewUserHandler(service service.UserService, jwtValidator *utils.JWTValidator, cfg *config.Config) *UserHandler {
	return &UserHandler{service: service, jwt: jwtValidator, cfg: cfg}
}

func (h *UserHandler) RegisterStart(c *gin.Context) {
	var req request.RegisterRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Slog(c, slog.LevelWarn, "invalid request body", "error", err)
		utils.Error(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}

	if err := h.service.RegisterStart(c.Request.Context(), &req); err != nil {
		logger.Slog(c, slog.LevelError, "failed to start registration", "email", req.Email, "error", err)

		if errors.Is(err, apperrors.ErrUsernameAlreadyExists) {
			utils.Error(c, http.StatusConflict, "USERNAME_EXISTS", "Username already taken")
			return
		}

		if errors.Is(err, apperrors.ErrEmailAlreadyExists) {
			utils.Error(c, http.StatusConflict, "EMAIL_EXISTS", "Email already registered")
			return
		}

		utils.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to start registration")
		return
	}

	logger.Slog(c, slog.LevelInfo, "verification code sent", "email", req.Email)
	utils.Success(c, http.StatusOK, "Verification code sent to your email", nil)
}

func (h *UserHandler) VerifyEmail(c *gin.Context) {
	var req request.VerifyEmailRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Slog(c, slog.LevelWarn, "invalid request body", "error", err)
		utils.Error(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())

		return
	}

	user, err := h.service.VerifyEmail(c.Request.Context(), req.Email, req.Code)
	if err != nil {
		logger.Slog(c, slog.LevelError, "failed to verify email", "email", req.Email, "error", err)

		if errors.Is(err, apperrors.ErrCodeNotFound) || errors.Is(err, apperrors.ErrFindTempUser) {
			utils.Error(c, http.StatusNotFound, "CODE_NOT_FOUND", "Verification code not found")
			return
		}

		if errors.Is(err, apperrors.ErrInvalidCode) {
			utils.Error(c, http.StatusBadRequest, "INVALID_CODE", "Invalid verification code")
			return
		}

		utils.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to verify email")
		return
	}

	userResponse := &response.User{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		FullName:  user.FullName,
		Role:      user.Role,
		Class:     user.Class,
		CreatedAt: user.CreatedAt,
	}

	logger.Slog(c, slog.LevelInfo, "email verified successfully", "email", req.Email, "user_id", user.ID)
	utils.Success(c, http.StatusCreated, "Email verified successfully", userResponse)
}

func (h *UserHandler) Login(c *gin.Context) {
	var req request.Login

	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Slog(c, slog.LevelWarn, "invalid request", "error", err)
		utils.Error(c, http.StatusBadRequest, "INVALID_REQUEST", err.Error())
		return
	}

	user, err := h.service.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		logger.Slog(c, slog.LevelWarn, "login failed", "username", req.Username, "error", err)

		if errors.Is(err, apperrors.ErrInvalidCredentials) {
			utils.Error(c, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid username or password")
			return
		}

		utils.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Login failed")
		return
	}

	token, err := h.jwt.GenerateToken(user.ID, time.Duration(h.cfg.JWT.ExpirationTime)*time.Hour)
	if err != nil {
		logger.Slog(c.Request.Context(), slog.LevelError, "failed to generate token", "error", err)
		utils.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Login failed")

		return
	}
	userResponse := &response.User{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		FullName:  user.FullName,
		Role:      user.Role,
		Class:     user.Class,
		CreatedAt: user.CreatedAt,
	}

	utils.Success(c, http.StatusOK, "Login successful", gin.H{
		"token": token,
		"user":  userResponse,
	})

}

func (h *UserHandler) GetMe(c *gin.Context) {
	id, exists := c.Get("user_id")
	if !exists {
		logger.Slog(c, slog.LevelError, "user_id not exists")
		utils.Error(c, http.StatusInternalServerError, "user_id not exists", "try again")

		return
	}

	userID := id.(uint64)

	user, err := h.service.GetUserById(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			utils.Error(c, http.StatusNotFound, "USER_NOT_FOUND", "User not found")
			return
		}

		utils.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve user")
		return
	}

	userResponse := &response.User{
		ID:        user.ID,
		Username:  user.Username,
		Email:     user.Email,
		FullName:  user.FullName,
		Role:      user.Role,
		Class:     user.Class,
		CreatedAt: user.CreatedAt,
	}

	utils.Success(c, http.StatusOK, "User data", userResponse)
}
