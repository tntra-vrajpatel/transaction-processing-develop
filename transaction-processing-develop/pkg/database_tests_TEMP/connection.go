package database_tests_TEMP

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	// PostgreSQL driver – registers itself as "postgres" into database/sql.
	_ "github.com/jackc/pgx/v5/stdlib"

	// SQL Server driver – registers itself as "sqlserver" into database/sql.
	_ "github.com/microsoft/go-mssqldb"
)

const(
	DriverPostgres = "pgx"
	DriverSQLServer = "sqlserver"
)

// Config holds all the parameters needed to open and tune a database connection pool.
type Config struct{

	//selects db engine - use Postgres or SqlServer
	Driver string

	// DSN is the full Data Source Name (connection string) for the database.
	// PostgreSQL example:  "host=localhost port=5432 user=app password=secret dbname=txn sslmode=disable"
	// SQL Server example:  "sqlserver://app:secret@localhost:1433?database=txn"
	DSN string

	MaxOpenConns int

	MaxIdleConns int

	// ConnMaxLifetime is the maximum time a connection may be reused.
	ConnMaxLifetime time.Duration

	// ConnMaxIdleTime is the maximum time a connection may sit idle before
	// being closed. 0 means no limit.
	ConnMaxIdleTime time.Duration
}

// Client is a thin wrapper around *sql.DB that exposes helpers defined in
// transaction.go and query.go and a health-check method.
type Client struct{
	db *sql.DB
}

// DB returns underlying *sql.DB
func (c *Client) DB() *sql.DB{
	return c.db
}

var openDB = sql.Open

// "New" method opens a db connection using supplied config, applies pool settings
// and does connection verrification with a Ping.
func New(cfg Config) (*Client, error){


	// Driver setting Validation
	if cfg.Driver != DriverPostgres && cfg.Driver != DriverSQLServer{
		return nil, fmt.Errorf("database: unsupported driver %q (use %q or %q)",
		cfg.Driver,DriverPostgres,DriverSQLServer)
	}

	// sql.Open - dont open connection
	db, err := openDB(cfg.Driver, cfg.DSN)
	
	if err != nil{
		return nil, fmt.Errorf("database: sql.Open failed: %w", err)
	}

	// Pool Tuning
	db.SetMaxIdleConns(cfg.MaxIdleConns)

	db.SetMaxOpenConns(cfg.MaxOpenConns)

	db.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	db.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

	// Ping forces an actual network round-trip to confirm the DB is reachable.
	// Uses a short timeout so startup fails fast instead of hanging.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil{
		_ = db.Close()
		return nil, fmt.Errorf("database: ping failed (check DSN / network): %w", err)
	}

	return &Client{db: db},nil
}

//  Health verifies that the database is still reachable.
//  Designed to be called by /health or /readiness HTTP endpoints.
func (c *Client) Health(ctx context.Context) error {
	if err := c.db.PingContext(ctx); err != nil {
		return fmt.Errorf("database: health check failed: %w", err)
	}
	return nil
}

// Close releases all connections in the pool.
// Call this during graceful shutdown (e.g., inside a signal handler).
func (c *Client) Close() error {
	return c.db.Close()
}
