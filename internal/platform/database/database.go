package database

import (
	"context"
	"database/sql"

	"go.uber.org/zap"

	"github.com/Lucifer07/modular/internal/platform/config"
)

// Transactor runs a function within a database transaction.
// Every module uses this shared platform transactor against its own schema/tables.
type Transactor interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

// Manager holds the single shared DB connection pool for the modular monolith.
// Each module owns its own schema/tables and must not query tables owned by other modules.
type Manager struct {
	db     *sql.DB
	cfg    config.DatabaseConfig
	logger *zap.Logger
}

func NewManager(cfg *config.Config, logger *zap.Logger) *Manager {
	return &Manager{
		cfg:    cfg.Database,
		logger: logger,
	}
}

func (m *Manager) DB() *sql.DB {
	return m.db
}

func (m *Manager) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	// Base skeleton: runs fn directly when no live sql.DB is attached.
	// Replace with sql.DB.BeginTx when connecting to PostgreSQL.
	return fn(ctx)
}
