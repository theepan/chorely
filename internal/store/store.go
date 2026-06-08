// Package store provides the database access layer for the Chorely app.
//
// It wraps a pgx connection pool together with the sqlc-generated query set and
// owns the schema bootstrap and migration lifecycle.
package store

import (
	"context"
	"embed"
	"fmt"
	"regexp"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/theepan/chorely/internal/store/db"
)

// migrationsFS embeds the goose migration files so they ship inside the binary.
//
//go:embed migrations/*.sql
var migrationsFS embed.FS

// schemaIdentRe matches a safe, unquoted PostgreSQL identifier. It is used to
// validate the schema name before it is interpolated into a CREATE SCHEMA
// statement, preventing SQL injection through the schema configuration value.
var schemaIdentRe = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

// validSchema reports whether s is a safe identifier to interpolate directly
// into DDL.
func validSchema(s string) bool {
	return schemaIdentRe.MatchString(s)
}

// Store is the application's handle to the database. It owns a pgx connection
// pool and the sqlc-generated queries, both bound to the configured schema via
// the connection search_path.
type Store struct {
	pool    *pgxpool.Pool
	queries *db.Queries
	schema  string
}

// New parses databaseURL, pins the connection search_path to schema for every
// pooled connection, ensures the schema exists, and returns a ready Store.
//
// schema must be a safe SQL identifier ([a-zA-Z_][a-zA-Z0-9_]*); otherwise an
// error is returned without opening any connections.
func New(ctx context.Context, databaseURL, schema string) (*Store, error) {
	if !validSchema(schema) {
		return nil, fmt.Errorf("store: invalid schema name %q", schema)
	}

	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("store: parse database url: %w", err)
	}

	// Pin search_path on every connection in the pool so all queries (and the
	// sqlc-generated code, which never schema-qualifies) resolve against the
	// app schema.
	if cfg.ConnConfig.RuntimeParams == nil {
		cfg.ConnConfig.RuntimeParams = map[string]string{}
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("store: create pool: %w", err)
	}

	// Ensure the schema exists before any query runs. The search_path above
	// will silently fall through to other schemas (or fail) if it does not.
	if _, err := pool.Exec(ctx, fmt.Sprintf("create schema if not exists %s", schema)); err != nil {
		pool.Close()
		return nil, fmt.Errorf("store: ensure schema %q: %w", schema, err)
	}

	return &Store{
		pool:    pool,
		queries: db.New(pool),
		schema:  schema,
	}, nil
}

// Migrate runs all pending goose Up migrations against the store's schema using
// the embedded migration files. The goose version table is created in the app
// schema because the borrowed *sql.DB inherits the pool's search_path.
func (s *Store) Migrate(ctx context.Context) error {
	// goose requires a database/sql handle; derive one from the pool so it
	// inherits the pinned search_path. It is closed once migrations finish; the
	// underlying pool is unaffected.
	sqlDB := stdlib.OpenDBFromPool(s.pool)
	defer sqlDB.Close()

	goose.SetBaseFS(migrationsFS)
	if err := goose.SetDialect("postgres"); err != nil {
		return fmt.Errorf("store: set goose dialect: %w", err)
	}

	if err := goose.UpContext(ctx, sqlDB, "migrations"); err != nil {
		return fmt.Errorf("store: run migrations: %w", err)
	}
	return nil
}

// Queries returns the sqlc-generated query set bound to the pool.
func (s *Store) Queries() *db.Queries {
	return s.queries
}

// Pool returns the underlying pgx connection pool.
func (s *Store) Pool() *pgxpool.Pool {
	return s.pool
}

// Close releases the connection pool. It is safe to call on a nil Store.
func (s *Store) Close() {
	if s == nil || s.pool == nil {
		return
	}
	s.pool.Close()
}
