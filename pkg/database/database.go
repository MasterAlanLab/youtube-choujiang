package database

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"strings"
	"time"

	"giveaway/configs"
	"giveaway/db"

	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
)

func Open(ctx context.Context, cfg configs.Config) (*sql.DB, error) {
	driver := cfg.Driver
	if driver == "postgres" {
		driver = "pgx"
	}
	pool, err := sql.Open(driver, cfg.DSN)
	if err != nil {
		return nil, err
	}
	pool.SetConnMaxLifetime(30 * time.Minute)
	if cfg.Driver == "sqlite" {
		pool.SetMaxOpenConns(1)
	}
	if err := migrate(ctx, pool, cfg.Driver); err != nil {
		_ = pool.Close()
		return nil, fmt.Errorf("migrate %s: %w", cfg.Driver, err)
	}
	return pool, nil
}

func migrate(ctx context.Context, pool *sql.DB, driver string) error {
	tx, err := pool.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() //nolint:errcheck // rollback after a successful commit is harmless
	if driver == "postgres" {
		if _, err := tx.ExecContext(ctx, "SELECT pg_advisory_xact_lock(640347289)"); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS schema_migrations (version TEXT PRIMARY KEY NOT NULL)"); err != nil {
		return err
	}
	dir := "migrations/" + driver
	files, err := fs.ReadDir(db.Migrations, dir)
	if err != nil {
		return err
	}
	placeholder := "?"
	if driver == "postgres" {
		placeholder = "$1"
	}
	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".up.sql") {
			continue
		}
		var exists bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version="+placeholder+")", file.Name()).Scan(&exists); err != nil {
			return err
		}
		if exists {
			continue
		}
		script, err := db.Migrations.ReadFile(dir + "/" + file.Name())
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, string(script)); err != nil {
			return fmt.Errorf("%s: %w", file.Name(), err)
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations (version) VALUES ("+placeholder+")", file.Name()); err != nil {
			return err
		}
	}
	return tx.Commit()
}
