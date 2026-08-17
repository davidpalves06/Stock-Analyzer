package database

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/url"
	"strconv"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"

	"StockAnalyzer/internal/config"
)

// migrations contains the SQL migrations shipped with the application.
// The files are embedded so migrations work the same way in local runs and binaries.
//
//go:embed migrations/*.sql
var migrations embed.FS

// Postgres is the application's generic PostgreSQL connection.
// Domain-specific repositories should depend on DB and own their schemas and queries.
type Postgres struct {
	pool *pgxpool.Pool
}

// NewPostgres connects to PostgreSQL, runs pending migrations, and returns the
// generic database connection for application repositories.
func NewPostgres(ctx context.Context, databaseConfig config.DatabaseConfig) (*Postgres, error) {
	slog.Info("opening temporary PostgreSQL connection for migrations")
	migrationDB, err := sql.Open("pgx", connectionString(databaseConfig))
	if err != nil {
		return nil, fmt.Errorf("create PostgreSQL migration connection: %w", err)
	}

	if err := migrationDB.PingContext(ctx); err != nil {
		_ = migrationDB.Close()
		slog.Error("failed to connect to PostgreSQL for migrations", "error", err)
		return nil, fmt.Errorf("ping PostgreSQL for migrations: %w", err)
	}

	if err := runMigrations(ctx, migrationDB); err != nil {
		_ = migrationDB.Close()
		return nil, fmt.Errorf("run PostgreSQL migrations: %w", err)
	}
	if err := migrationDB.Close(); err != nil {
		slog.Error("failed to close PostgreSQL migration connection", "error", err)
		return nil, fmt.Errorf("close PostgreSQL migration connection: %w", err)
	}
	slog.Info("closed temporary PostgreSQL migration connection")

	slog.Info("opening PostgreSQL connection pool")
	pool, err := pgxpool.New(ctx, connectionString(databaseConfig))
	if err != nil {
		return nil, fmt.Errorf("create PostgreSQL connection pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping PostgreSQL connection pool: %w", err)
	}
	slog.Info("PostgreSQL connection pool ready")

	return &Postgres{pool: pool}, nil
}

// Pool returns the shared connection pool for application repositories.
func (postgres *Postgres) Pool() *pgxpool.Pool {
	return postgres.pool
}

// Close releases all connections held by the database.
func (postgres *Postgres) Close() error {
	slog.Info("closing PostgreSQL connection pool")
	postgres.pool.Close()
	slog.Info("closed PostgreSQL connection pool")
	return nil
}

func runMigrations(ctx context.Context, db *sql.DB) error {
	migrationFS, err := fs.Sub(migrations, "migrations")
	if err != nil {
		slog.Error("failed to open embedded PostgreSQL migrations", "error", err)
		return fmt.Errorf("open embedded migrations: %w", err)
	}
	slog.Info("starting PostgreSQL migrations")

	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		slog.Error("failed to create PostgreSQL migration locker", "error", err)
		return fmt.Errorf("create migration locker: %w", err)
	}
	provider, err := goose.NewProvider(
		goose.DialectPostgres,
		db,
		migrationFS,
		goose.WithSessionLocker(locker),
		goose.WithSlog(slog.Default()),
	)
	if err != nil {
		slog.Error("failed to create Goose provider", "error", err)
		return fmt.Errorf("create Goose provider: %w", err)
	}

	results, err := provider.Up(ctx)
	if err != nil {
		slog.Error("PostgreSQL migrations failed", "error", err)
		return fmt.Errorf("apply pending migrations: %w", err)
	}
	slog.Info("PostgreSQL migrations completed", "migrationsApplied", len(results))
	return nil
}

func connectionString(databaseConfig config.DatabaseConfig) string {
	databaseURL := url.URL{
		Scheme: "postgres",
		Host:   net.JoinHostPort(databaseConfig.Host, strconv.Itoa(databaseConfig.Port)),
		User:   url.UserPassword(databaseConfig.User, databaseConfig.Password),
		Path:   "/" + databaseConfig.Name,
	}
	query := databaseURL.Query()
	query.Set("sslmode", databaseConfig.SSLMode)
	databaseURL.RawQuery = query.Encode()
	return databaseURL.String()
}
