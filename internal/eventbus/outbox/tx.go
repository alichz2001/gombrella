package outbox

import (
	"context"
	"database/sql"
)

// Transactor runs fn inside a database transaction carried in ctx.
type Transactor interface {
	InTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type txKey struct{}

// TxFromContext returns the transaction started by a Transactor, if any.
func TxFromContext(ctx context.Context) (*sql.Tx, bool) {
	tx, ok := ctx.Value(txKey{}).(*sql.Tx)
	return tx, ok
}

type transactor struct{ db *sql.DB }

// NewTransactor returns a Transactor over db.
func NewTransactor(db *sql.DB) Transactor { return transactor{db: db} }

// InTx joins a tx already in ctx (no BEGIN, the outer call commits). Otherwise it
// begins one, commits when fn returns nil, and rolls back on error or panic.
func (t transactor) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := TxFromContext(ctx); ok {
		return fn(ctx)
	}
	tx, err := t.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	done := false
	// Rolls back when fn panics or calls runtime.Goexit; a panic keeps propagating.
	defer func() {
		if !done {
			_ = tx.Rollback()
		}
	}()
	err = fn(context.WithValue(ctx, txKey{}, tx))
	done = true
	if err != nil {
		_ = tx.Rollback()
		return err
	}
	return tx.Commit()
}
