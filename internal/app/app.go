package app

import (
	"log/slog"
	"math-platform/internal/utils"

	"math-platform/internal/config"
	"math-platform/internal/db"
	"math-platform/internal/handler"
	"math-platform/internal/logger"
	"math-platform/internal/repository"
	"math-platform/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type App struct {
	Config       *config.Config
	DB           *pgxpool.Pool
	Redis        *redis.Client
	JWTValidator *utils.JWTValidator
	UserRepo     repository.UserRepository
	UserService  service.UserService
	UserHandler  *handler.UserHandler
}

func New(configPath string) (*App, error) {
	cfg, err := config.Load(configPath)
	if err != nil {
		return nil, err
	}

	if err := logger.Init(cfg); err != nil {
		return nil, err
	}

	logger.Slog(nil, slog.LevelInfo, "logger initialized")

	database, err := db.InitDB(cfg)
	if err != nil {
		return nil, err
	}

	logger.Slog(nil, slog.LevelInfo, "postgres connected")

	redisClient, err := db.InitRedis(cfg)
	if err != nil {
		return nil, err
	}

	logger.Slog(nil, slog.LevelInfo, "redis connected")

	jwtValidator := utils.NewJWTValidator(cfg.JWT.SecretKey)

	userRepo := repository.NewUserRepository(database, redisClient)

	userService := service.NewUserService(userRepo)

	userHandler := handler.NewUserHandler(userService, jwtValidator, cfg)

	logger.Slog(nil, slog.LevelInfo, "application initialized")

	return &App{
		Config:       cfg,
		DB:           database,
		Redis:        redisClient,
		JWTValidator: jwtValidator,
		UserRepo:     userRepo,
		UserService:  userService,
		UserHandler:  userHandler,
	}, nil
}

func (a *App) Close() error {
	logger.Slog(nil, slog.LevelInfo, "closing connections")

	if a.DB != nil {
		a.DB.Close()
	}

	if a.Redis != nil {
		a.Redis.Close()
	}

	return nil
}
