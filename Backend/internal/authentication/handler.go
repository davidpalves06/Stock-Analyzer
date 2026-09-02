package authentication

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"StockAnalyzer/internal/model"
	"StockAnalyzer/internal/repository"
	"StockAnalyzer/internal/service"
	"StockAnalyzer/internal/token"
)

// Handler owns authentication and user profile HTTP endpoints.
type Handler struct {
	authenticationService *service.AuthenticationService
	tokens                TokenGenerator
}

// TokenGenerator signs and validates authentication tokens.
type TokenGenerator interface {
	CreateSession(userID int64, username, email string) (token.Session, error)
	ParseRefreshToken(raw string) (token.Claims, error)
}

func NewHandler(authenticationService *service.AuthenticationService, tokens TokenGenerator) (*Handler, error) {
	if authenticationService == nil {
		return nil, errors.New("authentication service is required")
	}
	if tokens == nil {
		return nil, errors.New("token generator is required")
	}
	return &Handler{authenticationService: authenticationService, tokens: tokens}, nil
}

func (handler *Handler) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/register", handler.RegisterHandler)
	mux.HandleFunc("POST /auth/login", handler.LoginHandler)
	mux.HandleFunc("POST /auth/refresh", handler.RefreshHandler)
	mux.HandleFunc("POST /auth/logout", handler.LogoutHandler)
	mux.HandleFunc("GET /profile/{username}", handler.ProfileHandler)
	return mux
}

type registerRequest struct {
	Email    string `json:"email"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginRequest struct {
	Identifier string `json:"identifier"`
	Password   string `json:"password"`
}

type registerResponse struct {
	Username string `json:"username"`
	Email    string `json:"email"`
}

func (handler *Handler) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	var request registerRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid registration payload", http.StatusBadRequest)
		return
	}
	user, err := handler.authenticationService.Register(r.Context(), request.Email, request.Username, request.Password)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	handler.authenticate(w, user)
	writeJSONStatus(w, http.StatusCreated, registerResponse{Username: user.Username, Email: user.Email})
}

func (handler *Handler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var request loginRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	user, err := handler.authenticationService.Login(r.Context(), request.Identifier, request.Password)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	handler.authenticate(w, user)
	writeJSONStatus(w, http.StatusOK, registerResponse{Username: user.Username, Email: user.Email})
}

func (handler *Handler) authenticate(w http.ResponseWriter, user model.User) {
	session, err := handler.tokens.CreateSession(user.ID, user.Username, user.Email)
	if err != nil {
		return
	}
	handler.setSessionCookies(w, session)
}

func (handler *Handler) RefreshHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		http.Error(w, "authentication required", http.StatusUnauthorized)
		return
	}
	claims, err := handler.tokens.ParseRefreshToken(cookie.Value)
	if err != nil {
		http.Error(w, "invalid token", http.StatusUnauthorized)
		return
	}
	session, err := handler.tokens.CreateSession(claims.UserID, claims.Username, claims.Email)
	if err != nil {
		http.Error(w, "failed to refresh tokens", http.StatusInternalServerError)
		return
	}
	handler.authenticationService.RecordLogin(claims.Username)
	handler.setSessionCookies(w, session)
	writeJSONStatus(w, http.StatusOK, model.UserProfile{Username: claims.Username, Email: claims.Email})
}

// LogoutHandler expires the session cookies, ending the user session.
func (handler *Handler) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, authCookie("access_token", "", -1))
	http.SetCookie(w, authCookie("refresh_token", "", -1))
	w.WriteHeader(http.StatusNoContent)
}

func authCookie(name, value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		MaxAge:   maxAge,
	}
}

func (handler *Handler) setSessionCookies(w http.ResponseWriter, session token.Session) {
	http.SetCookie(w, authCookie("access_token", session.AccessToken, session.AccessMaxAge))
	http.SetCookie(w, authCookie("refresh_token", session.RefreshToken, session.RefreshMaxAge))
}

func (handler *Handler) ProfileHandler(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("username")
	if strings.TrimSpace(username) == "" {
		http.Error(w, "username is required", http.StatusBadRequest)
		return
	}
	profile, err := handler.authenticationService.GetProfile(r.Context(), username)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, repository.ErrUserNotFound) {
			status = http.StatusNotFound
		}
		http.Error(w, err.Error(), status)
		return
	}
	writeJSONStatus(w, http.StatusOK, profile)
}

func writeJSONStatus(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
