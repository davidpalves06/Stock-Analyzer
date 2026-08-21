package service

import (
	"context"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"StockAnalyzer/internal/model"
)

// UserCreator persists a newly registered user.
type UserCreator interface {
	CreateUser(ctx context.Context, user model.User) (model.User, error)
}

// UserReader retrieves persisted users.
type UserReader interface {
	GetByUsername(ctx context.Context, username string) (model.User, error)
	GetByIdentifier(ctx context.Context, identifier string) (model.User, error)
}

// LastLoginUpdater records the timestamp of a successful login.
type LastLoginUpdater interface {
	UpdateLastLogin(ctx context.Context, id uuid.UUID, lastLoginAt time.Time) error
}

// UserStore provides the persistence operations required by authentication.
type UserStore interface {
	UserCreator
	UserReader
	LastLoginUpdater
}

// AuthenticationService contains registration and profile business logic.
type AuthenticationService struct {
	userStore UserStore
}

func NewAuthenticationService(userStore UserStore) (*AuthenticationService, error) {
	if userStore == nil {
		return nil, fmt.Errorf("user store is required")
	}
	return &AuthenticationService{userStore: userStore}, nil
}

func (service *AuthenticationService) Register(ctx context.Context, email, username, password string) (model.User, error) {
	email = strings.TrimSpace(email)
	username = strings.ToLower(strings.TrimSpace(username))
	if email == "" {
		return model.User{}, fmt.Errorf("email is invalid")
	}
	if !validEmail(email) {
		return model.User{}, fmt.Errorf("email has an invalid format")
	}
	if !validUsername(username) {
		return model.User{}, fmt.Errorf("username is invalid")
	}
	if password == "" {
		return model.User{}, fmt.Errorf("password is invalid")
	}
	if !validPassword(password) {
		return model.User{}, fmt.Errorf("password must contain at least one uppercase letter and one digit")
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return model.User{}, fmt.Errorf("hash password: %w", err)
	}

	user, err := service.userStore.CreateUser(ctx, model.User{
		Email:    email,
		Username: username,
		Password: string(passwordHash),
	})
	if err != nil {
		return model.User{}, fmt.Errorf("%w", err)
	}
	user.Password = ""
	service.recordLastLogin(user.ID)
	return user, nil
}

func validUsername(username string) bool {
	return !(username == "" || len(username) < 6 || len(username) > 20)
}

func validEmail(email string) bool {
	parsed, err := mail.ParseAddress(email)
	return err == nil && parsed.Address == email && strings.Contains(email, "@")
}

func validPassword(password string) bool {
	var hasUppercase, hasDigit bool
	for _, character := range password {
		hasUppercase = hasUppercase || unicode.IsUpper(character)
		hasDigit = hasDigit || unicode.IsDigit(character)
	}
	return hasUppercase && hasDigit && len(password) > 6 && len(password) <= 20
}

func (service *AuthenticationService) GetProfile(ctx context.Context, username string) (model.UserProfile, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	if username == "" {
		return model.UserProfile{}, fmt.Errorf("username is required")
	}

	user, err := service.userStore.GetByUsername(ctx, username)
	if err != nil {
		return model.UserProfile{}, fmt.Errorf("get user profile: %w", err)
	}
	return model.UserProfile{Username: user.Username, Email: user.Email}, nil
}

func (service *AuthenticationService) Login(ctx context.Context, identifier, password string) (model.User, error) {
	identifier = strings.TrimSpace(identifier)
	if identifier == "" || password == "" {
		return model.User{}, fmt.Errorf("invalid credentials")
	}

	user, err := service.userStore.GetByIdentifier(ctx, identifier)
	if err != nil {
		return model.User{}, fmt.Errorf("invalid credentials")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return model.User{}, fmt.Errorf("invalid credentials")
	}
	user.Password = ""
	service.recordLastLogin(user.ID)
	return user, nil
}

func (service *AuthenticationService) recordLastLogin(id uuid.UUID) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = service.userStore.UpdateLastLogin(ctx, id, time.Now().UTC())
	}()
}

// RecordLogin records a successful session refresh for the given username by
// updating last_login_at asynchronously.
func (service *AuthenticationService) RecordLogin(username string) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		user, err := service.userStore.GetByUsername(ctx, strings.ToLower(strings.TrimSpace(username)))
		if err != nil {
			return
		}
		_ = service.userStore.UpdateLastLogin(ctx, user.ID, time.Now().UTC())
	}()
}
