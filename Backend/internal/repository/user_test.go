package repository

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"StockAnalyzer/internal/model"
)

type fakeQueryRower struct {
	query string
	args  []any
	row   pgx.Row
}

func (fake *fakeQueryRower) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	fake.query = query
	fake.args = args
	return fake.row
}

func (fake *fakeQueryRower) Exec(_ context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	fake.query = query
	fake.args = args
	return pgconn.CommandTag{}, nil
}

type fakeRow struct {
	err error
}

func (row fakeRow) Scan(dest ...any) error {
	if row.err != nil {
		return row.err
	}
	createdAt := time.Date(2026, time.January, 1, 12, 0, 0, 0, time.UTC)
	modifiedAt := createdAt.Add(time.Hour)
	deletedAt := (*time.Time)(nil)
	lastLoginAt := (*time.Time)(nil)
	values := []any{uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8"), "alice", "alice@example.com", "bcrypt-hash", createdAt, modifiedAt, false, deletedAt, lastLoginAt}
	for index := range dest {
		switch value := dest[index].(type) {
		case *uuid.UUID:
			*value = values[index].(uuid.UUID)
		case *string:
			*value = values[index].(string)
		case *time.Time:
			*value = values[index].(time.Time)
		case *bool:
			*value = values[index].(bool)
		case **time.Time:
			*value = values[index].(*time.Time)
		default:
			return errors.New("unexpected scan destination")
		}
	}
	return nil
}

func TestNewUserRepositoryRequiresDatabase(t *testing.T) {
	if _, err := NewUserRepository(nil); err == nil {
		t.Fatal("expected database validation error")
	}
}

func TestGetUserByUsername(t *testing.T) {
	fake := &fakeQueryRower{row: fakeRow{}}
	repository, err := NewUserRepository(fake)
	if err != nil {
		t.Fatalf("NewUserRepository returned error: %v", err)
	}

	user, err := repository.GetByUsername(context.Background(), "ALICE")
	if err != nil {
		t.Fatalf("GetByUsername returned error: %v", err)
	}
	assertUser(t, user)
	if fake.args[0] != "alice" || !strings.Contains(fake.query, "username = LOWER($1)") || !strings.Contains(fake.query, "deleted = FALSE") {
		t.Fatalf("unexpected query: %q args=%v", fake.query, fake.args)
	}
}

func TestCreateUser(t *testing.T) {
	fake := &fakeQueryRower{row: fakeRow{}}
	repository, _ := NewUserRepository(fake)
	user, err := repository.CreateUser(context.Background(), model.User{
		Username: " Alice ", Email: "alice@example.com", Password: "bcrypt-hash",
	})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	assertUser(t, user)
	if !strings.Contains(fake.query, "INSERT INTO users") || fake.args[1] != "alice" || fake.args[2] != "alice@example.com" || fake.args[3] != "bcrypt-hash" {
		t.Fatalf("unexpected insert query: %q args=%v", fake.query, fake.args)
	}
	if _, ok := fake.args[0].(uuid.UUID); !ok {
		t.Fatalf("expected uuid argument, got %T", fake.args[0])
	}
}

func TestCreateUserReturnsDatabaseError(t *testing.T) {
	repository, _ := NewUserRepository(&fakeQueryRower{row: fakeRow{err: errors.New("insert failed")}})
	if _, err := repository.CreateUser(context.Background(), model.User{}); err == nil {
		t.Fatal("expected database error")
	}
}

func TestCreateUserMapsUniqueConstraints(t *testing.T) {
	for name, constraint := range map[string]string{
		"username": "users_username_key",
		"email":    "users_email_key",
	} {
		t.Run(name, func(t *testing.T) {
			repository, _ := NewUserRepository(&fakeQueryRower{row: fakeRow{err: &pgconn.PgError{Code: "23505", ConstraintName: constraint}}})
			_, err := repository.CreateUser(context.Background(), model.User{})
			if err == nil {
				t.Fatal("expected duplicate error")
			}
			if name == "username" && !errors.Is(err, ErrUsernameTaken) {
				t.Fatalf("error = %v, want ErrUsernameTaken", err)
			}
			if name == "email" && !errors.Is(err, ErrEmailTaken) {
				t.Fatalf("error = %v, want ErrEmailTaken", err)
			}
		})
	}
}

func TestGetUserByIdentifier(t *testing.T) {
	for name, input := range map[string]string{
		"username": "alice",
		"email":    "alice@example.com",
	} {
		t.Run(name, func(t *testing.T) {
			fake := &fakeQueryRower{row: fakeRow{}}
			repository, _ := NewUserRepository(fake)
			user, err := repository.GetByIdentifier(context.Background(), input)
			if err != nil {
				t.Fatalf("GetByIdentifier returned error: %v", err)
			}
			assertUser(t, user)
			if fake.args[0] != input || !strings.Contains(fake.query, "(username = LOWER($1) OR email = $1)") || !strings.Contains(fake.query, "deleted = FALSE") {
				t.Fatalf("unexpected query: %q args=%v", fake.query, fake.args)
			}
		})
	}
}

func TestGetUserErrors(t *testing.T) {
	for name, rowError := range map[string]error{
		"not found":      pgx.ErrNoRows,
		"database error": errors.New("database unavailable"),
	} {
		t.Run(name, func(t *testing.T) {
			repository, _ := NewUserRepository(&fakeQueryRower{row: fakeRow{err: rowError}})
			_, err := repository.GetByUsername(context.Background(), "alice")
			if err == nil {
				t.Fatal("expected error")
			}
			if name == "not found" && !errors.Is(err, ErrUserNotFound) {
				t.Fatalf("error = %v, want ErrUserNotFound", err)
			}
		})
	}
}

func TestUpdateLastLogin(t *testing.T) {
	fake := &fakeQueryRower{}
	repository, _ := NewUserRepository(fake)
	id := uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")
	lastLoginAt := time.Date(2026, time.January, 2, 15, 30, 0, 0, time.UTC)

	if err := repository.UpdateLastLogin(context.Background(), id, lastLoginAt); err != nil {
		t.Fatalf("UpdateLastLogin returned error: %v", err)
	}
	if !strings.Contains(fake.query, "UPDATE users") || !strings.Contains(fake.query, "last_login_at") || fake.args[0] != id || fake.args[1] != lastLoginAt {
		t.Fatalf("unexpected update query: %q args=%v", fake.query, fake.args)
	}
}

func assertUser(t *testing.T, user model.User) {
	t.Helper()
	if user.ID != uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8") || user.Username != "alice" || user.Email != "alice@example.com" || user.Password != "bcrypt-hash" || user.Deleted || user.DeletedAt != nil {
		t.Fatalf("unexpected user: %+v", user)
	}
}
