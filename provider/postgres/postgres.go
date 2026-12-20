package postgres

import (
	"context"
	"database/sql"
	"fmt"

	// Registers the "pgx" driver for database/sql.
	_ "github.com/jackc/pgx/v5/stdlib"
	"go.uber.org/fx"
)

type Config struct {
	DSN string
}

func DBProvider(lc fx.Lifecycle, cfg Config) (*sql.DB, error) {
	db, err := sql.Open("pgx", cfg.DSN)
	if err != nil {
		return nil, fmt.Errorf("open postgres: %w", err)
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if err := db.PingContext(ctx); err != nil {
				return fmt.Errorf("ping postgres: %w", err)
			}
			return nil
		},
		OnStop: func(context.Context) error {
			if err := db.Close(); err != nil {
				return fmt.Errorf("close postgres: %w", err)
			}
			return nil
		},
	})

	return db, nil
}
