// Package db stubs the PostgreSQL layer. Production wires a real
// *sql.DB with a connection pool; here we export a thin stub so the
// AST surface shows the seam.
package db

import (
	"context"
	"time"
)

// Config captures connection parameters (read from env in production).
type Config struct {
	DSN            string
	MaxOpenConns   int
	MaxIdleConns   int
	ConnMaxIdleTime time.Duration
}

// Pool represents the connection pool surface.
type Pool struct {
	cfg Config
}

// NewPool constructs a Pool (stub — real code would call sql.Open).
func NewPool(cfg Config) *Pool {
	return &Pool{cfg: cfg}
}

// Ping is a stub that always succeeds. Production calls db.PingContext.
func (p *Pool) Ping(_ context.Context) error { return nil }

// DSN exposes the configured connection string (masked in logs —
// caller's responsibility).
func (p *Pool) DSN() string { return p.cfg.DSN }
