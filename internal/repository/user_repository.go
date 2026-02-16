package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"math-platform/internal/models"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

type userRepository struct {
	db    *pgxpool.Pool
	redis *redis.Client
}

func NewUserRepository(db *pgxpool.Pool, redisClient *redis.Client) UserRepository {
	return &userRepository{db: db, redis: redisClient}
}

// сохранение временно в редис для подверждение email
func (r *userRepository) SaveTempUser(ctx context.Context, email string, user *models.TempUser, ttl time.Duration) error {
	key := "temp_user:" + email

	jsonData, err := json.Marshal(user)
	if err != nil {
		return fmt.Errorf("failed to marshal:%w", err)
	}

	return r.redis.Set(ctx, key, jsonData, ttl).Err()
}

// получение из редис для проверки кода и сохранение в бд
func (r *userRepository) GetTempUser(ctx context.Context, email string) (*models.TempUser, error) {
	key := "temp_user:" + email

	data, err := r.redis.Get(ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get TempUser from redis:%w", err)
	}

	var tempUser models.TempUser
	err = json.Unmarshal([]byte(data), &tempUser)
	if err != nil {
		return nil, fmt.Errorf("failed to Unmarshal temp user:%w", err)
	}

	return &tempUser, nil
}

// удаление из редис после успешной  сохранение в бд
func (r *userRepository) DeleteTempUser(ctx context.Context, email string) error {
	key := "temp_user:" + email

	if err := r.redis.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("failed to delete from redis after registration: %w", err)
	}

	return nil
}

// добавляем пользоватлея в бд
func (r *userRepository) CreateUser(ctx context.Context, user *models.User) error {
	query := `
        INSERT INTO users (username, full_name, address, email, password_hash, role, age, class)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
        RETURNING id, created_at, updated_at
    `

	err := r.db.QueryRow(
		ctx,
		query,
		user.Username,
		user.FullName,
		user.Address,
		user.Email,
		user.PasswordHash,
		user.Role,
		user.Age,
		user.Class,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

func (r *userRepository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `
        SELECT id, username, full_name, address, email, password_hash, role, age, class, created_at, updated_at
        FROM users
        WHERE email = $1
    `

	var user models.User
	err := r.db.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Username,
		&user.FullName,
		&user.Address,
		&user.Email,
		&user.PasswordHash,
		&user.Role,
		&user.Age,
		&user.Class,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	return &user, nil
}

func (r *userRepository) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	query := `
        SELECT id, username, full_name, address, email, password_hash, role, age, class, created_at, updated_at
        FROM users
        WHERE username = $1
        `

	var user models.User
	err := r.db.QueryRow(ctx, query, username).Scan(&user.ID, &user.Username, &user.FullName, &user.Address,
		&user.Email, &user.PasswordHash, &user.Role, &user.Age, &user.Class, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to get user by username: %w", err)
	}

	return &user, nil
}

func (r *userRepository) GetUserById(ctx context.Context, id uint64) (*models.User, error) {
	query := `
        SELECT id, username, full_name, address, email, password_hash, role, age, class, created_at, updated_at
        FROM users
        WHERE id = $1
        `

	var user models.User
	err := r.db.QueryRow(ctx, query, id).Scan(&user.ID, &user.Username, &user.FullName, &user.Address,
		&user.Email, &user.PasswordHash, &user.Role, &user.Age, &user.Class, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}

	return &user, nil
}

func (r *userRepository) UpdateUser(ctx context.Context, user *models.User) error {
	query := `
        UPDATE users
        SET username = $1, full_name = $2, address = $3, email = $4, age = $5, class = $6, updated_at = NOW()
        WHERE id = $7
    `

	_, err := r.db.Exec(ctx, query, user.Username, user.FullName,
		user.Address, user.Email, user.Age, user.Class, user.ID)

	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}

func (r *userRepository) UserExistByUsername(ctx context.Context, username string) (bool, error) {
	var count int
	query := "SELECT COUNT(*) FROM users WHERE username = $1"

	err := r.db.QueryRow(ctx, query, username).Scan(&count)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}

func (r *userRepository) UserExistByEmail(ctx context.Context, email string) (bool, error) {
	var count int
	query := "SELECT COUNT(*) FROM users WHERE email = $1"

	err := r.db.QueryRow(ctx, query, email).Scan(&count)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}
