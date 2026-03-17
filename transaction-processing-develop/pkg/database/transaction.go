package database

import (
	"context"
	"database/sql"
	"fmt"
)

// TxFunc is the signature of the function a caller passes to WithTransaction.
// It receives an active *sql.Tx and must return an error when it wants the
// transaction to be rolled back, or nil to commit.
type TxFunc func(tx *sql.Tx) error

// WithTransaction runs fn inside a database transaction using the provided *sql.DB.
//
// Lifecycle:
//  1. Begins a transaction via BeginTx (context-aware).
//  2. Defers a cleanup closure that rolls back if fn returned an error or panicked.
//  3. Calls fn(tx) – the caller does all DB work here.
//  4. Commits on success; rolls back on failure.
//
// Callers never call Commit or Rollback themselves – this function owns the lifecycle.
//
// Example:
//
//	err := database.WithTransaction(ctx, client.DB(), func(tx *sql.Tx) error {
//	    _, err := tx.ExecContext(ctx, "INSERT INTO accounts ...")
//	    return err
//	})
func WithTransaction(ctx context.Context, db *sql.DB, fn TxFunc) (finalErr error) {
	// Begin a context-aware transaction.
	// Passing nil for TxOptions uses the DB default isolation level.
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("database: begin transaction: %w", err)
	}

	// The deferred closure handles both the panic path and the error path.
	// It runs *after* fn returns (or panics), giving us a single place to
	// decide commit vs. rollback.
	defer func() {
		// Recover from any panic inside fn so we can rollback cleanly
		// before re-panicking to let the caller's recover (e.g. middleware) handle it.
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p) // re-panic after cleanup
		}

		if finalErr != nil {
			// fn returned an error – rollback the transaction.
			// If Rollback also fails we combine both errors so nothing is lost.
			if rbErr := tx.Rollback(); rbErr != nil {
				finalErr = fmt.Errorf("database: rollback failed (%v) after error: %w", rbErr, finalErr)
			}
			return
		}

		// fn succeeded – attempt to commit.
		if commitErr := tx.Commit(); commitErr != nil {
			finalErr = fmt.Errorf("database: commit failed: %w", commitErr)
		}
	}()

	// Execute the caller's business logic.
	// Assigning to finalErr (named return) ensures the defer above sees it.
	finalErr = fn(tx)
	return
}
