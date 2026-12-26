package outbox

import (
	"context"
	"errors"
	"testing"

	sharev1 "github.com/alichz2001/gombrella/internal/share_proto/event/v1"
	todoeventv1 "github.com/alichz2001/gombrella/services/todo/event/v1"
)

func newCreated() *todoeventv1.TodoCreatedEvent {
	return &todoeventv1.TodoCreatedEvent{Metadata: &sharev1.EventMetadata{AggregateId: "a1"}}
}

func TestStoreWithoutTx(t *testing.T) {
	if err := NewStore("todo", nil).Store(context.Background(), newCreated()); !errors.Is(err, ErrNoTx) {
		t.Fatalf("err = %v, want ErrNoTx", err)
	}
}

func outboxCount(t *testing.T, id string) int {
	t.Helper()
	var n int
	if err := openDB(t).QueryRow(`SELECT count(*) FROM todo.outbox WHERE uuid = $1`, id).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestStoreWritesOutboxRow(t *testing.T) {
	db := openDB(t)
	ev := newCreated()
	err := NewTransactor(db).InTx(context.Background(), func(ctx context.Context) error {
		return NewStore("todo", nil).Store(ctx, ev)
	})
	if err != nil {
		t.Fatal(err)
	}
	id := ev.GetMetadata().GetId()
	t.Cleanup(func() { _, _ = db.Exec(`DELETE FROM todo.outbox WHERE uuid = $1`, id) })
	if n := outboxCount(t, id); n != 1 {
		t.Fatalf("count = %d, want 1", n)
	}
}

func TestStoreRollbackLeavesNoRow(t *testing.T) {
	db := openDB(t)
	ev := newCreated()
	boom := errors.New("boom")
	err := NewTransactor(db).InTx(context.Background(), func(ctx context.Context) error {
		if err := NewStore("todo", nil).Store(ctx, ev); err != nil {
			t.Fatal(err)
		}
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("err = %v, want boom", err)
	}
	if n := outboxCount(t, ev.GetMetadata().GetId()); n != 0 {
		t.Fatalf("count = %d, want 0", n)
	}
}
