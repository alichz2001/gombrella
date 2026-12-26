package data

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/alichz2001/gombrella/internal/conf"
	"github.com/alichz2001/gombrella/internal/eventbus/outbox"
	"github.com/alichz2001/gombrella/services/todo/data/ent/todo"

	"github.com/google/uuid"
)

func TestEntJoinsTx(t *testing.T) {
	src := os.Getenv("TEST_DATABASE_SOURCE")
	if src == "" {
		t.Skip("TEST_DATABASE_SOURCE not set")
	}
	d, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: src}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	boom := errors.New("boom")
	var created bool
	var id uuid.UUID
	err = outbox.NewTransactor(d.SQL()).InTx(context.Background(), func(ctx context.Context) error {
		po, err := d.DB(ctx).Todo.Create().SetTitle("ent-joins-tx").Save(ctx)
		if err != nil {
			return err
		}
		created, id = true, po.ID
		return boom
	})
	if !errors.Is(err, boom) || !created {
		t.Fatalf("err = %v created = %v, want boom after create", err, created)
	}
	n, err := d.DB(context.Background()).Todo.Query().Where(todo.IDEQ(id)).Count(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("todo row survived rollback")
	}
}
