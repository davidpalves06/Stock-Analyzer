package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"StockAnalyzer/internal/model"
	"StockAnalyzer/internal/repository"
)

type fakeUserCreator struct {
	user       model.User
	err        error
	input      model.User
	lastLogins chan uuid.UUID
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

func (creator *fakeUserCreator) UpdateLastLogin(_ context.Context, id uuid.UUID, _ time.Time) error {
	if creator.lastLogins != nil {
		creator.lastLogins <- id
	}
	return creator.err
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
	creator := &fakeUserCreator{
		user:       model.User{ID: uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8"), Username: "alice", Email: "alice@example.com", Password: string(hash)},
		lastLogins: make(chan uuid.UUID, 1),
	}
	service, _ := NewAuthenticationService(creator)
	user, err := service.Login(context.Background(), "alice", "Secret1")
	if err != nil {
		t.Fatalf("Login returned error: %v", err)
	}
	if user.Username != "alice" || user.Email != "alice@example.com" || user.Password != "" {
		t.Fatalf("unexpected logged in user: %+v", user)
	}
	select {
	case id := <-creator.lastLogins:
		if id != user.ID {
			t.Fatalf("recorded last login for id %v, want %v", id, user.ID)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("last login was not recorded asynchronously")
	}
	if _, err := service.Login(context.Background(), "alice@example.com", "Secret1"); err != nil {
		t.Fatalf("Login with email returned error: %v", err)
	}
	for name, password := range map[string]string{
		"wrong password": "wrong",
		"empty password": "",
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := service.Login(context.Background(), "alice", password); err == nil {
				t.Fatal("expected login error")
			}
		})
	}
	if _, err := service.Login(context.Background(), "", "Secret1"); err == nil {
		t.Fatal("expected empty identifier error")
	}
}

func TestRecordLoginResolvesUserAndRecordsAsync(t *testing.T) {
	userID := uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")
	creator := &fakeUserCreator{
		user:       model.User{ID: userID, Email: "alice@example.com"},
		lastLogins: make(chan uuid.UUID, 1),
	}
	service, err := NewAuthenticationService(creator)
	if err != nil {
		t.Fatalf("NewAuthenticationService returned error: %v", err)
	}

	service.RecordLogin("Alice")

	select {
	case id := <-creator.lastLogins:
		if id != userID {
			t.Fatalf("recorded last login for id %v, want %v", id, userID)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("last login was not recorded asynchronously")
	}
}

func TestRecordLoginIgnoresUnknownUsers(t *testing.T) {
	creator := &fakeUserCreator{
		err:        repository.ErrUserNotFound,
		lastLogins: make(chan uuid.UUID, 1),
	}
	service, err := NewAuthenticationService(creator)
	if err != nil {
		t.Fatalf("NewAuthenticationService returned error: %v", err)
	}

	service.RecordLogin("ghost")

	select {
	case id := <-creator.lastLogins:
		t.Fatalf("unexpected last login record for unknown user %v", id)
	case <-time.After(100 * time.Millisecond):
	}
}
