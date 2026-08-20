package authentication

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"StockAnalyzer/internal/model"
	"StockAnalyzer/internal/service"
)

type fakeUserStore struct{}

func (fakeUserStore) CreateUser(_ context.Context, user model.User) (model.User, error) {
	user.ID = uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")
	return user, nil
}

func (fakeUserStore) GetByUsername(_ context.Context, username string) (model.User, error) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("Secret1"), bcrypt.DefaultCost)
	return model.User{Username: username, Email: "user@example.com", Password: string(hash)}, nil
}

func (fakeUserStore) GetByIdentifier(_ context.Context, identifier string) (model.User, error) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("Secret1"), bcrypt.DefaultCost)
	return model.User{Username: "alice", Email: "user@example.com", Password: string(hash)}, nil
}

func (fakeUserStore) UpdateLastLogin(context.Context, uuid.UUID, time.Time) error {
	return nil
}

type failingUserStore struct{}

func (failingUserStore) CreateUser(context.Context, model.User) (model.User, error) {
	return model.User{}, errors.New("database unavailable")
}

func (failingUserStore) GetByUsername(context.Context, string) (model.User, error) {
	return model.User{}, errors.New("database unavailable")
}

func (failingUserStore) GetByIdentifier(context.Context, string) (model.User, error) {
	return model.User{}, errors.New("database unavailable")
}

func (failingUserStore) UpdateLastLogin(context.Context, uuid.UUID, time.Time) error {
	return errors.New("database unavailable")
}

type fakeTokenGenerator struct {
	token string
	err   error
}

func (generator fakeTokenGenerator) Generate(username, email string) (string, error) {
	return generator.token, generator.err
}

func newTestHandler(store service.UserStore, tokens TokenGenerator) *Handler {
	authenticationService, err := service.NewAuthenticationService(store)
	if err != nil {
		panic(err)
	}
	handler, err := NewHandler(authenticationService, tokens)
	if err != nil {
		panic(err)
	}
	return handler
}

func TestNewHandlerValidatesDependencies(t *testing.T) {
	if _, err := NewHandler(nil, fakeTokenGenerator{}); err == nil {
		t.Fatal("expected authentication service error")
	}
	authenticationService, _ := service.NewAuthenticationService(fakeUserStore{})
	if _, err := NewHandler(authenticationService, nil); err == nil {
		t.Fatal("expected token generator error")
	}
}

func TestAuthenticationHandlerEndpoints(t *testing.T) {
	handler := newTestHandler(fakeUserStore{}, fakeTokenGenerator{token: "signed-token"})

	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{name: "register", method: http.MethodPost, path: "/auth/register", body: `{"email":"a@b.com","username":"alice123","password":"Secret1"}`, wantStatus: http.StatusCreated},
		{name: "login", method: http.MethodPost, path: "/auth/login", body: `{"identifier":"alice","password":"Secret1"}`, wantStatus: http.StatusOK},
		{name: "login email", method: http.MethodPost, path: "/auth/login", body: `{"identifier":"alice@example.com","password":"Secret1"}`, wantStatus: http.StatusOK},
		{name: "profile", method: http.MethodGet, path: "/profile/alice", wantStatus: http.StatusOK},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recording := httptest.NewRecorder()
			request := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
			if test.name == "profile" {
				request.SetPathValue("username", "alice")
			}
			handler.Routes().ServeHTTP(recording, request)
			if recording.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", recording.Code, test.wantStatus)
			}
		})
	}
}

func TestAuthenticationSetsHttpOnlyCookie(t *testing.T) {
	for name, scenario := range map[string]struct {
		method string
		path   string
		body   string
	}{
		"register": {method: http.MethodPost, path: "/auth/register", body: `{"email":"a@b.com","username":"alice123","password":"Secret1"}`},
		"login":    {method: http.MethodPost, path: "/auth/login", body: `{"identifier":"alice","password":"Secret1"}`},
	} {
		t.Run(name, func(t *testing.T) {
			handler := newTestHandler(fakeUserStore{}, fakeTokenGenerator{token: "signed-token"})
			recording := httptest.NewRecorder()
			request := httptest.NewRequest(scenario.method, scenario.path, strings.NewReader(scenario.body))
			handler.Routes().ServeHTTP(recording, request)

			cookies := recording.Result().Cookies()
			if len(cookies) != 1 || cookies[0].Name != "token" || cookies[0].Value != "signed-token" {
				t.Fatalf("unexpected cookies: %v", cookies)
			}
			if !cookies[0].HttpOnly {
				t.Fatal("token cookie is not HttpOnly")
			}
		})
	}
}

func TestRegisterResponseContainsOnlyPublicFields(t *testing.T) {
	handler := newTestHandler(fakeUserStore{}, fakeTokenGenerator{token: "signed-token"})

	recording := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(`{"email":"a@b.com","username":"alice123","password":"Secret1"}`))
	handler.Routes().ServeHTTP(recording, request)

	var body map[string]any
	if err := json.Unmarshal(recording.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	wantKeys := []string{"id", "username", "email"}
	if len(body) != len(wantKeys) {
		t.Fatalf("response has %d fields, want %d: %v", len(body), len(wantKeys), body)
	}
	for _, key := range wantKeys {
		if _, ok := body[key]; !ok {
			t.Fatalf("response is missing %q field: %v", key, body)
		}
	}
	if body["username"] != "alice123" || body["email"] != "a@b.com" {
		t.Fatalf("unexpected response body: %v", body)
	}
}

func TestAuthenticationHandlerRejectsInvalidRequests(t *testing.T) {
	handler := newTestHandler(failingUserStore{}, fakeTokenGenerator{})
	for name, request := range map[string]*http.Request{
		"register JSON": httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader("{")),
		"login JSON":    httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader("{")),
		"profile path":  httptest.NewRequest(http.MethodGet, "/profile/", nil),
	} {
		t.Run(name, func(t *testing.T) {
			recording := httptest.NewRecorder()
			handler.Routes().ServeHTTP(recording, request)
			if recording.Code < http.StatusBadRequest {
				t.Fatalf("status = %d, want client or server error", recording.Code)
			}
		})
	}
}
