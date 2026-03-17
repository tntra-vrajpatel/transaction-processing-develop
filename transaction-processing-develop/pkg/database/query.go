package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Scanner is a minimal interface that both *sql.Rows and *sql.Row satisfy.
// By coding our helpers against Scanner instead of concrete types, we can
// inject a mock in unit tests without a real database.
type Scanner interface {
	Scan(dest ...any) error
}

// ScanFunc is the caller-supplied function that scans one row into a struct.
// The caller owns the destination type; the helper owns the iteration.
type ScanFunc func(Scanner) error

// QueryRows executes a SELECT that may return zero or more rows.
// For every row it calls scanFn, which should scan the columns into
// a destination struct. QueryRows handles rows.Close and rows.Err automatically.
//
// Example:
//
//	var users []User
//	err := database.QueryRows(ctx, db,
//	    "SELECT id, name FROM users WHERE active = $1", []any{true},
//	    func(s database.Scanner) error {
//	        var u User
//	        if err := s.Scan(&u.ID, &u.Name); err != nil {
//	            return err
//	        }
//	        users = append(users, u)
//	        return nil
//	    },
//	)
func QueryRows(ctx context.Context, db *sql.DB, query string, args []any, scanFn ScanFunc) error {
	// Execute the query. QueryContext returns a *sql.Rows cursor.
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("database: QueryRows execute: %w", err)
	}
	// Always close the cursor to release the underlying connection back to the pool.
	defer rows.Close()

	// Advance the cursor one row at a time.
	for rows.Next() {
		// Delegate column-to-struct mapping to the caller.
		if err := scanFn(rows); err != nil {
			return fmt.Errorf("database: QueryRows scan: %w", err)
		}
	}

	// rows.Err() reports any error that occurred during iteration
	// (e.g., network disruption mid-result-set). Must be checked after the loop.
	if err := rows.Err(); err != nil {
		return fmt.Errorf("database: QueryRows iteration: %w", err)
	}

	return nil
}

// QueryRow executes a SELECT expected to return exactly one row.
// It returns ErrNotFound (a sentinel) if no row matched, which callers can
// check with errors.Is(err, database.ErrNotFound).
//
// Example:
//
//	var u User
//	err := database.QueryRow(ctx, db,
//	    "SELECT id, name FROM users WHERE id = $1", []any{42},
//	    func(s database.Scanner) error {
//	        return s.Scan(&u.ID, &u.Name)
//	    },
//	)
//	if errors.Is(err, database.ErrNotFound) { ... }
func QueryRow(ctx context.Context, db *sql.DB, query string, args []any, scanFn ScanFunc) error {
	// QueryRowContext always returns a non-nil *sql.Row.
	// The actual error (including sql.ErrNoRows) surfaces on Scan.
	row := db.QueryRowContext(ctx, query, args...)

	if err := scanFn(row); err != nil {
		// Translate the standard sql sentinel into our own so callers don't
		// import "database/sql" just to check for missing rows.
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("database: QueryRow scan: %w", err)
	}

	return nil
}

// Exec runs an INSERT, UPDATE, or DELETE statement and returns the number of
// rows affected. Callers should assert rowsAffected > 0 when they expect the
// statement to mutate at least one row.
//
// Example:
//
//	affected, err := database.Exec(ctx, db,
//	    "DELETE FROM sessions WHERE expires_at < $1", []any{time.Now()},
//	)
func Exec(ctx context.Context, db *sql.DB, query string, args []any) (int64, error) {
	result, err := db.ExecContext(ctx, query, args...)
	if err != nil {
		return 0, fmt.Errorf("database: Exec: %w", err)
	}

	// RowsAffected is not supported by every driver (some return -1).
	// We propagate the value as-is and let the caller decide whether to
	// treat -1 as an error or ignore it.
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("database: RowsAffected: %w", err)
	}

	return affected, nil
}

// ExecTx is identical to Exec but operates on an existing *sql.Tx
// instead of a *sql.DB. Use it inside a WithTransaction callback.
//
// Example:
//
//	err := database.WithTransaction(ctx, db, func(tx *sql.Tx) error {
//	    _, err := database.ExecTx(ctx, tx, "INSERT INTO ...", args)
//	    return err
//	})
func ExecTx(ctx context.Context, tx *sql.Tx, query string, args []any) (int64, error) {
	result, err := tx.ExecContext(ctx, query, args...)
	
	if err != nil {
		return 0, fmt.Errorf("database: ExecTx: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("database: ExecTx RowsAffected: %w", err)
	}

	return affected, nil
}

// --- Sentinel errors ---

// ErrNotFound is returned by QueryRow when the query matched no rows.
// Test with: errors.Is(err, database.ErrNotFound)
var ErrNotFound = errors.New("database: record not found")
