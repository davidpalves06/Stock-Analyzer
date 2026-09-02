package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	authenticationhandler "StockAnalyzer/internal/authentication"
	"StockAnalyzer/internal/client"
	companyhandler "StockAnalyzer/internal/company"
	"StockAnalyzer/internal/config"
	"StockAnalyzer/internal/database"
	"StockAnalyzer/internal/logger"
	"StockAnalyzer/internal/middleware"
	"StockAnalyzer/internal/repository"
	"StockAnalyzer/internal/service"
	"StockAnalyzer/internal/storage"
	"StockAnalyzer/internal/token"
)

func main() {
	configureLogger()
	cfg := config.Load()

	application, err := initializeDependencies(cfg)
	if err != nil {
		slog.Error("failed to initialize application", "error", err)
		return
	}
	defer func() {
		if err := application.Close(); err != nil {
			slog.Error("failed to close application resources", "error", err)
		}
	}()

	if err := runServer(cfg.Server.Address, application.handler); err != nil {
		slog.Error("server failed", "error", err)
		return
	}

	slog.Info("Server shutdown",
		slog.Time("endTime", time.Now()))
}

type application struct {
	database *database.Postgres
	handler  http.Handler
}

func configureLogger() {
	if err := godotenv.Load(); err != nil {
		slog.Warn("No .env file found, using system environment variables")
	}
	slog.SetDefault(logger.New())
}

func initializeDependencies(cfg *config.Config) (*application, error) {
	databaseConnection, err := database.NewPostgres(context.Background(), cfg.Database)
	if err != nil {
		return nil, fmt.Errorf("connect to PostgreSQL: %w", err)
	}

	companyService, err := newCompanyService(cfg)
	if err != nil {
		_ = databaseConnection.Close()
		return nil, err
	}

	userRepository, err := repository.NewUserRepository(databaseConnection.Pool())
	if err != nil {
		_ = databaseConnection.Close()
		return nil, fmt.Errorf("initialize user repository: %w", err)
	}
	authenticationService, err := service.NewAuthenticationService(userRepository)
	if err != nil {
		_ = databaseConnection.Close()
		return nil, fmt.Errorf("initialize authentication service: %w", err)
	}
	tokenManager, err := token.NewManager(cfg.JWT.Secret, cfg.JWT.AccessTTL, cfg.JWT.RefreshTTL)
	if err != nil {
		_ = databaseConnection.Close()
		return nil, fmt.Errorf("initialize token manager: %w", err)
	}
	authenticationHTTPHandler, err := authenticationhandler.NewHandler(authenticationService, tokenManager)
	if err != nil {
		_ = databaseConnection.Close()
		return nil, fmt.Errorf("initialize authentication handler: %w", err)
	}
	valuationRepository, err := repository.NewValuationRepository(databaseConnection.Pool())
	if err != nil {
		_ = databaseConnection.Close()
		return nil, fmt.Errorf("initialize valuation repository: %w", err)
	}
	companyHTTPHandler, err := companyhandler.NewHandlerWithPersistence(companyService, service.NewValuationService(), valuationRepository, tokenManager)
	if err != nil {
		_ = databaseConnection.Close()
		return nil, fmt.Errorf("initialize company handler: %w", err)
	}

	return &application{
		database: databaseConnection,
		handler:  newHTTPHandler(companyHTTPHandler.Routes(), authenticationHTTPHandler.Routes(), tokenManager),
	}, nil
}

func (application *application) Close() error {
	return application.database.Close()
}

func newCompanyService(cfg *config.Config) (*service.CompanyService, error) {
	avClient := client.NewAlphaVantageClient(cfg.AlphaVantage.Host, cfg.AlphaVantage.APIKey)
	fmpClient := client.NewFMPClient(cfg.FMP.Host, cfg.FMP.APIKey)
	companyStore := storage.NewCompanyFileStore("companies")

	companyService, err := service.NewCompanyService(avClient, fmpClient, companyStore)
	if err != nil {
		return nil, fmt.Errorf("initialize company service: %w", err)
	}
	return companyService, nil
}

func newHTTPHandler(companyRoutes, authenticationRoutes http.Handler, tokens middleware.TokenParser) http.Handler {
	rootMux := http.NewServeMux()
	//requireAuthentication := middleware.Authentication(tokens)
	rootMux.Handle("/company/", companyRoutes)
	rootMux.Handle("/tradable-companies", companyRoutes)
	rootMux.Handle("/valuation-models/", companyRoutes)
	rootMux.Handle("/valuations", companyRoutes)
	rootMux.Handle("/valuations/", companyRoutes)
	rootMux.Handle("/auth/", authenticationRoutes)
	rootMux.Handle("/profile/", authenticationRoutes)

	return logger.LoggingMiddleware(middleware.CORSMiddleware(rootMux))
}

func runServer(address string, handler http.Handler) error {
	server := &http.Server{Addr: address, Handler: handler}
	slog.Info("Starting server", "address", address, slog.Time("startTime", time.Now()))

	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	signalContext, stopSignal := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignal()

	select {
	case err := <-serverErrors:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-signalContext.Done():
		slog.Info("shutdown signal received")
	}

	shutdownContext, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownContext); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	if err := <-serverErrors; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("server stopped with an error: %w", err)
	}
	return nil
}
