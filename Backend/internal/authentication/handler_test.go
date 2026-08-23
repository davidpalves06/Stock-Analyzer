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
	"StockAnalyzer/internal/token"
)

type fakeUserStore struct {
	lastLogins chan uuid.UUID
}

func (fakeUserStore) CreateUser(_ context.Context, user model.User) (model.User, error) {
	user.ID = uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")
	return user, nil
}

func (store fakeUserStore) GetByUsername(_ context.Context, username string) (model.User, error) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("Secret1"), bcrypt.DefaultCost)
	return model.User{
		ID:       uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8"),
		Username: username,
		Email:    "user@example.com",
		Password: string(hash),
	}, nil
}

func (fakeUserStore) GetByIdentifier(_ context.Context, identifier string) (model.User, error) {
	hash, _ := bcrypt.GenerateFromPassword([]byte("Secret1"), bcrypt.DefaultCost)
	return model.User{Username: "alice", Email: "user@example.com", Password: string(hash)}, nil
}

func (store fakeUserStore) UpdateLastLogin(_ context.Context, id uuid.UUID, _ time.Time) error {
	if store.lastLogins != nil {
		store.lastLogins <- id
	}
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
	session       token.Session
	refreshClaims token.Claims
	err           error
}

func (generator fakeTokenGenerator) CreateSession(username, email string) (token.Session, error) {
	if generator.err != nil {
		return token.Session{}, generator.err
	}
	if generator.session.AccessToken == "" && generator.session.RefreshToken == "" {
		generator.session = token.Session{AccessToken: "signed-access", RefreshToken: "signed-refresh", AccessMaxAge: 900, RefreshMaxAge: 604800}
	}
	return generator.session, nil
}

func (generator fakeTokenGenerator) ParseRefreshToken(_ string) (token.Claims, error) {
	if generator.err != nil {
		return token.Claims{}, generator.err
	}
	return generator.refreshClaims, nil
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
	handler := newTestHandler(fakeUserStore{}, fakeTokenGenerator{})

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
		{name: "logout", method: http.MethodPost, path: "/auth/logout", wantStatus: http.StatusNoContent},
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

func TestAuthenticationSetsHttpOnlyCookies(t *testing.T) {
	for name, scenario := range map[string]struct {
		method string
		path   string
		body   string
	}{
		"register": {method: http.MethodPost, path: "/auth/register", body: `{"email":"a@b.com","username":"alice123","password":"Secret1"}`},
		"login":    {method: http.MethodPost, path: "/auth/login", body: `{"identifier":"alice","password":"Secret1"}`},
	} {
		t.Run(name, func(t *testing.T) {
			handler := newTestHandler(fakeUserStore{}, fakeTokenGenerator{})
			recording := httptest.NewRecorder()
			request := httptest.NewRequest(scenario.method, scenario.path, strings.NewReader(scenario.body))
			handler.Routes().ServeHTTP(recording, request)

			cookies := recording.Result().Cookies()
			if len(cookies) != 2 {
				t.Fatalf("got %d cookies, want 2: %v", len(cookies), cookies)
			}
			cookieByName := map[string]*http.Cookie{}
			for _, cookie := range cookies {
				cookieByName[cookie.Name] = cookie
				if !cookie.HttpOnly {
					t.Fatalf("%s cookie is not HttpOnly", cookie.Name)
				}
			}
			if cookieByName["access_token"].Value != "signed-access" || cookieByName["access_token"].MaxAge != 900 {
				t.Fatalf("unexpected access cookie: %+v", cookieByName["access_token"])
			}
			if cookieByName["refresh_token"].Value != "signed-refresh" || cookieByName["refresh_token"].MaxAge != 604800 {
				t.Fatalf("unexpected refresh cookie: %+v", cookieByName["refresh_token"])
			}
		})
	}
}

func TestRefreshHandlerRotatesCookies(t *testing.T) {
	store := fakeUserStore{lastLogins: make(chan uuid.UUID, 1)}
	tokens := fakeTokenGenerator{
		refreshClaims: token.Claims{Type: token.RefreshType, Username: "alice", Email: "alice@example.com"},
		session:       token.Session{AccessToken: "new-access", RefreshToken: "new-refresh", AccessMaxAge: 900, RefreshMaxAge: 604800},
	}
	handler := newTestHandler(store, tokens)
	recording := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
	request.AddCookie(&http.Cookie{Name: "refresh_token", Value: "old-refresh"})
	handler.Routes().ServeHTTP(recording, request)

	if recording.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recording.Code, http.StatusOK)
	}
	var profile model.UserProfile
	if err := json.Unmarshal(recording.Body.Bytes(), &profile); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	if profile.Username != "alice" || profile.Email != "alice@example.com" {
		t.Fatalf("unexpected profile in response: %+v", profile)
	}
	cookies := recording.Result().Cookies()
	cookieByName := map[string]*http.Cookie{}
	for _, cookie := range cookies {
		cookieByName[cookie.Name] = cookie
		if !cookie.HttpOnly {
			t.Fatalf("%s cookie is not HttpOnly", cookie.Name)
		}
	}
	if cookieByName["access_token"].Value != "new-access" || cookieByName["refresh_token"].Value != "new-refresh" {
		t.Fatalf("unexpected rotated cookies: %v", cookies)
	}

	select {
	case id := <-store.lastLogins:
		wantID := uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8")
		if id != wantID {
			t.Fatalf("recorded last login for %s, want %s", id, wantID)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("last login was not recorded")
	}
}

func TestLogoutHandlerExpiresSessionCookies(t *testing.T) {
	handler := newTestHandler(fakeUserStore{}, fakeTokenGenerator{})
	recording := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	request.AddCookie(&http.Cookie{Name: "access_token", Value: "signed-access"})
	request.AddCookie(&http.Cookie{Name: "refresh_token", Value: "signed-refresh"})
	handler.Routes().ServeHTTP(recording, request)

	if recording.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", recording.Code, http.StatusNoContent)
	}
	cookies := recording.Result().Cookies()
	if len(cookies) != 2 {
		t.Fatalf("got %d cookies, want 2: %v", len(cookies), cookies)
	}
	for _, cookie := range cookies {
		if cookie.Name != "access_token" && cookie.Name != "refresh_token" {
			t.Fatalf("unexpected cookie %q", cookie.Name)
		}
		if cookie.Value != "" || cookie.MaxAge >= 0 {
			t.Fatalf("%s cookie was not expired: %+v", cookie.Name, cookie)
		}
	}
}

func TestRefreshHandlerRequiresRefreshCookie(t *testing.T) {
	handler := newTestHandler(fakeUserStore{}, fakeTokenGenerator{})
	recording := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
	handler.Routes().ServeHTTP(recording, request)

	if recording.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recording.Code, http.StatusUnauthorized)
	}
}

func TestRefreshHandlerRejectsInvalidRefreshCookie(t *testing.T) {
	tokens := fakeTokenGenerator{err: errors.New("invalid token")}
	handler := newTestHandler(fakeUserStore{}, tokens)
	recording := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
	request.AddCookie(&http.Cookie{Name: "refresh_token", Value: "invalid"})
	handler.Routes().ServeHTTP(recording, request)

	if recording.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recording.Code, http.StatusUnauthorized)
	}
}

func TestRegisterResponseContainsOnlyPublicFields(t *testing.T) {
	handler := newTestHandler(fakeUserStore{}, fakeTokenGenerator{})

	recording := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(`{"email":"a@b.com","username":"alice123","password":"Secret1"}`))
	handler.Routes().ServeHTTP(recording, request)

	var body map[string]any
	if err := json.Unmarshal(recording.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not valid JSON: %v", err)
	}
	wantKeys := []string{"username", "email"}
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
