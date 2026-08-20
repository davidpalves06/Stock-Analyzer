package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"StockAnalyzer/internal/model"
)

type fakeUserCreator struct {
	user  model.User
	err   error
	input model.User
}

func (creator *fakeUserCreator) CreateUser(_ context.Context, user model.User) (model.User, error) {
	creator.input = user
	if creator.err != nil {
		return model.User{}, creator.err
	}
	if creator.user.ID == uuid.Nil {
		creator.user = user
	}
	return creator.user, nil
}

func (creator *fakeUserCreator) GetByUsername(_ context.Context, username string) (model.User, error) {
	if creator.err != nil {
		return model.User{}, creator.err
	}
	user := creator.user
	user.Username = username
	if user.Email == "" {
		user.Email = "alice@example.com"
	}
	return user, nil
}

func (creator *fakeUserCreator) GetByIdentifier(_ context.Context, identifier string) (model.User, error) {
	if creator.err != nil {
		return model.User{}, creator.err
	}
	user := creator.user
	if strings.Contains(identifier, "@") {
		user.Email = identifier
	} else {
		user.Username = identifier
	}
	return user, nil
}

func TestNewAuthenticationServiceRequiresCreator(t *testing.T) {
	if _, err := NewAuthenticationService(nil); err == nil {
		t.Fatal("expected user creator validation error")
	}
}

func TestRegisterHashesPassword(t *testing.T) {
	creator := &fakeUserCreator{user: model.User{ID: uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8"), Username: "alice123", Email: "alice@example.com"}}
	service, err := NewAuthenticationService(creator)
	if err != nil {
		t.Fatalf("NewAuthenticationService returned error: %v", err)
	}

	user, err := service.Register(context.Background(), " alice@example.com ", " alice123", "Secret-password1")
	if err != nil {
		t.Fatalf("Register returned error: %v", err)
	}
	if user.Password != "" {
		t.Fatal("Register returned a password hash")
	}
	if creator.input.Email != "alice@example.com" || creator.input.Username != "alice123" {
		t.Fatalf("input was not trimmed: %+v", creator.input)
	}
	if creator.input.Password == "secret-password" {
		t.Fatal("password was not hashed")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(creator.input.Password), []byte("Secret-password1")); err != nil {
		t.Fatalf("stored password is not a valid hash: %v", err)
	}
}

func TestRegisterValidatesInputAndCreatorErrors(t *testing.T) {
	for name, input := range map[string][3]string{
		"email":              {"", "alice123", "secret"},
		"email format":       {"alice", "alice123", "Secret1"},
		"username":           {"alice@example.com", "", "Secret1"},
		"username_length":    {"alice@example.com", "alice", "Secret1"},
		"username too long":  {"alice@example.com", "averylongusernameover20characters", "Secret1"},
		"password":           {"alice@example.com", "alice123", ""},
		"password uppercase": {"alice@example.com", "alice123", "secret1"},
		"password digit":     {"alice@example.com", "alice123", "Secret"},
	} {
		t.Run(name, func(t *testing.T) {
			service, _ := NewAuthenticationService(&fakeUserCreator{})
			if _, err := service.Register(context.Background(), input[0], input[1], input[2]); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}

	service, _ := NewAuthenticationService(&fakeUserCreator{err: errors.New("database unavailable")})
	if _, err := service.Register(context.Background(), "alice@example.com", "alice", "Secret1"); err == nil {
		t.Fatal("expected creator error")
	}
}

func TestGetProfileReturnsProjection(t *testing.T) {
	service, err := NewAuthenticationService(&fakeUserCreator{user: model.User{Email: "alice@example.com", Password: "secret"}})
	if err != nil {
		t.Fatalf("NewAuthenticationService returned error: %v", err)
	}
	profile, err := service.GetProfile(context.Background(), " alice ")
	if err != nil {
		t.Fatalf("GetProfile returned error: %v", err)
	}
	if profile.Username != "alice" || profile.Email != "alice@example.com" {
		t.Fatalf("unexpected profile: %+v", profile)
	}
	if _, err := service.GetProfile(context.Background(), " "); err == nil {
		t.Fatal("expected username validation error")
	}
}

func TestLogin(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("Secret1"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("GenerateFromPassword returned error: %v", err)
	}
	service, _ := NewAuthenticationService(&fakeUserCreator{user: model.User{Password: string(hash)}})
	if err := service.Login(context.Background(), "alice", "Secret1"); err != nil {
		t.Fatalf("Login returned error: %v", err)
	}
	if err := service.Login(context.Background(), "alice@example.com", "Secret1"); err != nil {
		t.Fatalf("Login with email returned error: %v", err)
	}
	for name, password := range map[string]string{
		"wrong password": "wrong",
		"empty password": "",
	} {
		t.Run(name, func(t *testing.T) {
			if err := service.Login(context.Background(), "alice", password); err == nil {
				t.Fatal("expected login error")
			}
		})
	}
	if err := service.Login(context.Background(), "", "Secret1"); err == nil {
		t.Fatal("expected empty username error")
	}
}
