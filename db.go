package gocommerce

import (
	"context"
	"database/sql"
	"errors"
	"os"

	"github.com/VividCortex/mysqlerr"
	"github.com/go-sql-driver/mysql"
)

var defaultSockets = []string{
	"/var/run/mysqld/mysqld.sock",
	"/var/lib/mysql/mysql.sock",
}

// NB copy StoreConfig, as we may modify it
func ConnectDB(ctx context.Context, cfg DBConfig) (*sql.DB, error) {
	// Mimic libmysql behavior, where "localhost" is overridden with
	// system specific unix socket.
	if cfg.Host == "localhost" || cfg.Host == "" {
		for _, s := range defaultSockets {
			if isSocket(s) {
				cfg.Host = s
				break
			}
		}
	}

	if ctx == nil {
		ctx = context.Background()
	}

	db, err := dial(ctx, cfg.DSN())
	if err != nil && secureTransportRequired(err) {
		// retry encrypted
		db, err = dial(ctx, cfg.DSN()+"&tls=preferred")
	}
	return db, err
}

func dial(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func secureTransportRequired(err error) bool {
	var e *mysql.MySQLError
	return errors.As(err, &e) && e.Number == mysqlerr.ER_SECURE_TRANSPORT_REQUIRED
}

func isSocket(path string) bool {
	s, e := os.Stat(path)
	if e != nil {
		return false
	}
	return s.Mode()&os.ModeSocket == os.ModeSocket
}

type dbOverrideKey struct{}

type dbOverride struct {
	db     *sql.DB
	prefix string
}

// WithDB returns a context that makes database lookups (BaseURLs, Version)
// use db and table prefix instead of the credentials in the store's config.
// The lookups do not close db. A nil db returns ctx unchanged.
func WithDB(ctx context.Context, db *sql.DB, prefix string) context.Context {
	if db == nil {
		return ctx
	}
	return context.WithValue(ctx, dbOverrideKey{}, dbOverride{db, prefix})
}

// openStoreDB returns the database handle and validated table prefix for a
// lookup: the override from WithDB, else a new connection from the store
// config that parse returns. The caller must call release when done.
func openStoreDB(ctx context.Context, parse func() (*StoreConfig, error)) (db *sql.DB, prefix string, release func(), err error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if o, ok := ctx.Value(dbOverrideKey{}).(dbOverride); ok {
		prefix, err := (&DBConfig{Prefix: o.prefix}).SafePrefix()
		if err != nil {
			return nil, "", nil, err
		}
		return o.db, prefix, func() {}, nil
	}

	cfg, err := parse()
	if err != nil {
		return nil, "", nil, err
	}
	if cfg == nil || cfg.DB == nil {
		return nil, "", nil, errors.New("no database config")
	}
	prefix, err = cfg.DB.SafePrefix()
	if err != nil {
		return nil, "", nil, err
	}
	db, err = ConnectDB(ctx, *cfg.DB)
	if err != nil {
		return nil, "", nil, err
	}
	return db, prefix, func() { db.Close() }, nil //nolint:errcheck
}
