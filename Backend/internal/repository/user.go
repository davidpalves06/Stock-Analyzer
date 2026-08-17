package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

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
RETURNING id, username, email, password, created_at, modified_at, deleted, deleted_at`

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
	return repository.get(ctx, "username", strings.ToLower(strings.TrimSpace(username)))
}

func (repository *UserRepository) GetByEmail(ctx context.Context, email string) (model.User, error) {
	return repository.get(ctx, "email", email)
}

func (repository *UserRepository) get(ctx context.Context, field, value string) (model.User, error) {
	queryField := field
	if field == "username" {
		queryField = "username = LOWER($1)"
	} else {
		queryField = "email = $1"
	}
	query := fmt.Sprintf(`
SELECT id, username, email, password, created_at, modified_at, deleted, deleted_at
FROM users
WHERE %s AND deleted = FALSE`, queryField)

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
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, fmt.Errorf("get user by %s: %w", field, ErrUserNotFound)
	}
	if err != nil {
		return model.User{}, fmt.Errorf("get user by %s: %w", field, err)
	}
	return user, nil
}
