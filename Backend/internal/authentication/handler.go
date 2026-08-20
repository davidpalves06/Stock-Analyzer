package authentication

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"StockAnalyzer/internal/model"
	"StockAnalyzer/internal/repository"
	"StockAnalyzer/internal/service"
)

// Handler owns authentication and user profile HTTP endpoints.
type Handler struct {
	authenticationService *service.AuthenticationService
	tokens                TokenGenerator
}

// TokenGenerator signs authentication tokens for authenticated users.
type TokenGenerator interface {
	Generate(username, email string) (string, error)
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
	ID       uuid.UUID `json:"id"`
	Username string    `json:"username"`
	Email    string    `json:"email"`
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
	writeJSONStatus(w, http.StatusCreated, registerResponse{ID: user.ID, Username: user.Username, Email: user.Email})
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
	writeJSONStatus(w, http.StatusOK, registerResponse{ID: user.ID, Username: user.Username, Email: user.Email})
}

func (handler *Handler) authenticate(w http.ResponseWriter, user model.User) {
	raw, err := handler.tokens.Generate(user.Username, user.Email)
	if err != nil {
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    raw,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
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
