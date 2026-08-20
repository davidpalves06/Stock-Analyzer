package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"StockAnalyzer/internal/model"
)

var ErrUserNotFound = errors.New("user not found")
var ErrUsernameTaken = errors.New("username already taken")
var ErrEmailTaken = errors.New("email already taken")

const PostgresDuplicateError = "23505"

// QueryRower is the database operation required by UserRepository.
// It keeps the repository easy to test and decoupled from a concrete pool.
type QueryRower interface {
	QueryRow(ctx context.Context, query string, args ...any) pgx.Row
	Exec(ctx context.Context, query string, args ...any) (pgconn.CommandTag, error)
}

// UserRepository reads users from PostgreSQL.
type UserRepository struct {
	db QueryRower
}

func NewUserRepository(db QueryRower) (*UserRepository, error) {
	if db == nil {
		return nil, fmt.Errorf("database connection is required")
	}
	return &UserRepository{db: db}, nil
}

func (repository *UserRepository) CreateUser(ctx context.Context, user model.User) (model.User, error) {
	id := uuid.New()
	const query = `
INSERT INTO users (id, username, email, password)
VALUES ($1, $2, $3, $4)
RETURNING id, username, email, password, created_at, modified_at, deleted, deleted_at, last_login_at`

	var created model.User
	username := strings.ToLower(strings.TrimSpace(user.Username))
	err := repository.db.QueryRow(ctx, query, id, username, user.Email, user.Password).Scan(
		&created.ID,
		&created.Username,
		&created.Email,
		&created.Password,
		&created.CreatedAt,
		&created.ModifiedAt,
		&created.Deleted,
		&created.DeletedAt,
		&created.LastLoginAt,
	)
	if err != nil {
		var postgresError *pgconn.PgError
		if errors.As(err, &postgresError) && postgresError.Code == PostgresDuplicateError {
			switch postgresError.ConstraintName {
			case "users_username_key":
				return model.User{}, fmt.Errorf("%w", ErrUsernameTaken)
			case "users_email_key":
				return model.User{}, fmt.Errorf("%w", ErrEmailTaken)
			}
		}
		return model.User{}, fmt.Errorf("create user: %w", err)
	}
	return created, nil
}

func (repository *UserRepository) GetByUsername(ctx context.Context, username string) (model.User, error) {
	return repository.get(ctx, "username = LOWER($1)", strings.ToLower(strings.TrimSpace(username)))
}

func (repository *UserRepository) GetByIdentifier(ctx context.Context, identifier string) (model.User, error) {
	return repository.get(ctx, "(username = LOWER($1) OR email = $1)", strings.TrimSpace(identifier))
}

func (repository *UserRepository) get(ctx context.Context, whereClause, value string) (model.User, error) {
	query := fmt.Sprintf(`
SELECT id, username, email, password, created_at, modified_at, deleted, deleted_at, last_login_at
FROM users
WHERE %s AND deleted = FALSE`, whereClause)

	var user model.User
	err := repository.db.QueryRow(ctx, query, value).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.Password,
		&user.CreatedAt,
		&user.ModifiedAt,
		&user.Deleted,
		&user.DeletedAt,
		&user.LastLoginAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, fmt.Errorf("get user: %w", ErrUserNotFound)
	}
	if err != nil {
		return model.User{}, fmt.Errorf("get user: %w", err)
	}
	return user, nil
}

func (repository *UserRepository) UpdateLastLogin(ctx context.Context, id uuid.UUID, lastLoginAt time.Time) error {
	const query = `UPDATE users SET last_login_at = $2 WHERE id = $1`
	_, err := repository.db.Exec(ctx, query, id, lastLoginAt)
	if err != nil {
		return fmt.Errorf("update last login: %w", err)
	}
	return nil
}
