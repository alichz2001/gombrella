package outbox

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

func openDB(t *testing.T) *sql.DB {
	t.Helper()
	src := os.Getenv("TEST_DATABASE_SOURCE")
	if src == "" {
		t.Skip("TEST_DATABASE_SOURCE not set")
	}
	db, err := sql.Open("postgres", src)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

// testTable creates a throwaway table in its own schema, dropped after the test.
func testTable(t *testing.T, db *sql.DB) string {
	t.Helper()
	schema := fmt.Sprintf("outbox_test_%d", time.Now().UnixNano())
	if _, err := db.Exec(fmt.Sprintf(`CREATE SCHEMA %q; CREATE TABLE %q.t (v text)`, schema, schema)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec(fmt.Sprintf(`DROP SCHEMA %q CASCADE`, schema)) })
	return fmt.Sprintf("%q.t", schema)
}

func insert(ctx context.Context, table string) error {
	tx, ok := TxFromContext(ctx)
	if !ok {
		return errors.New("no tx in ctx")
	}
	_, err := tx.ExecContext(ctx, "INSERT INTO "+table+" (v) VALUES ('x')")
	return err
}

func count(t *testing.T, db *sql.DB, table string) int {
	t.Helper()
	var n int
	if err := db.QueryRow("SELECT count(*) FROM " + table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestInTxCommits(t *testing.T) {
	db := openDB(t)
	table := testTable(t, db)
	err := NewTransactor(db).InTx(context.Background(), func(ctx context.Context) error { return insert(ctx, table) })
	if err != nil {
		t.Fatal(err)
	}
	if n := count(t, db, table); n != 1 {
		t.Fatalf("count = %d, want 1", n)
	}
}

func TestInTxRollsBackOnError(t *testing.T) {
	db := openDB(t)
	table := testTable(t, db)
	boom := errors.New("boom")
	err := NewTransactor(db).InTx(context.Background(), func(ctx context.Context) error {
		if err := insert(ctx, table); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want boom", err)
	}
	if n := count(t, db, table); n != 0 {
		t.Fatalf("count = %d, want 0", n)
	}
}

func TestInTxRollsBackOnPanic(t *testing.T) {
	db := openDB(t)
	table := testTable(t, db)
	func() {
		defer func() {
			if r := recover(); r != "boom" {
				t.Fatalf("recovered %v, want boom", r)
			}
		}()
		_ = NewTransactor(db).InTx(context.Background(), func(ctx context.Context) error {
			if err := insert(ctx, table); err != nil {
				t.Fatal(err)
			}
			panic("boom")
		})
	}()
	if n := count(t, db, table); n != 0 {
		t.Fatalf("count = %d, want 0", n)
	}
	// The connection went back to the pool: a single-conn pool can still serve queries.
	db.SetMaxOpenConns(1)
	_ = count(t, db, table)
}

func TestInTxJoinsOuterTx(t *testing.T) {
	db := openDB(t)
	table := testTable(t, db)
	tr := NewTransactor(db)
	boom := errors.New("boom")
	err := tr.InTx(context.Background(), func(ctx context.Context) error {
		outer, _ := TxFromContext(ctx)
		if err := tr.InTx(ctx, func(ctx context.Context) error {
			if inner, _ := TxFromContext(ctx); inner != outer {
				t.Error("inner tx differs from outer")
			}
			return insert(ctx, table)
		}); err != nil {
			return err
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want boom", err)
	}
	if n := count(t, db, table); n != 0 {
		t.Fatalf("count = %d, want 0", n)
	}
}
