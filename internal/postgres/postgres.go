// Package postgres содержит логику подключения к PostgreSQL и запуска миграций.
package postgres

import (
	"avito-test-quest/internal/logger"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

// Config содержит настройки для подключения к Postgres
type Config struct {
	Host     string `yaml:"host"`
	Port     string `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	Database string `yaml:"database"`
	MaxConns int32  `yaml:"max_conns" env:"MAX_CONNS" env-default:"10"`
	MinConns int32  `yaml:"min_conns" env:"MIN_CONNS" env-default:"5"`
}

// New создаёт новый пул соединений к PostgreSQL.
func New(ctx context.Context, cfg Config) (*pgxpool.Pool, error) {
	dsn := cfg.connString()
	dsn += fmt.Sprintf("&pool_max_conns=%d&pool_min_conns=%d", cfg.MaxConns, cfg.MinConns)

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to postgres: %w", err)
	}

	return pool, nil
}

// Migrate применяет все pending-миграции к базе данных.
func Migrate(ctx context.Context, cfg Config) error {
	dsn := cfg.connString()
	log := logger.GetOrCreateLoggerFromCtx(ctx)

	// Ищем директорию с миграциями в нескольких местах
	migrationCandidates := []string{
		"migrations",
		"./migrations",
		"../migrations",
		"../../migrations",
	}

	var migrationPath string
	for _, path := range migrationCandidates {
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			migrationPath, _ = filepath.Abs(path)
			break
		}
	}

	if migrationPath == "" {
		return fmt.Errorf("migrations directory not found")
	}

	m, err := migrate.New("file://"+migrationPath, dsn)
	if err != nil {
		return fmt.Errorf("failed to create migration instance: %w", err)
	}

	// пытаемся выполнить миграции с ретраями (линейная задержка)
	const maxRetries = 5
	for i := range maxRetries {
		err = m.Up()
		if err == nil {
			break
		}
		log.Info(ctx, "migration attempt failed, retrying...",
			zap.Int("attempt", i+1),
			zap.Error(err),
		)
		time.Sleep(time.Duration(i+1) * time.Second)
	}
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	log.Info(ctx, "migrations applied successfully")
	return nil
}

// connString формирует строку подключения к PostgreSQL.
func (c *Config) connString() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		c.Username,
		c.Password,
		c.Host,
		c.Port,
		c.Database,
	)
}
