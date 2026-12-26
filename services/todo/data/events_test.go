package data

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/alichz2001/gombrella/internal/conf"
	"github.com/alichz2001/gombrella/internal/eventbus/outbox"
	"github.com/alichz2001/gombrella/services/todo/data/ent/todo"
	todoerrors "github.com/alichz2001/gombrella/services/todo/errors"
	"github.com/alichz2001/gombrella/services/todo/model"

	"github.com/google/uuid"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace/noop"
)

func newTestData(t *testing.T) *Data {
	t.Helper()
	src := os.Getenv("TEST_DATABASE_SOURCE")
	if src == "" {
		t.Skip("TEST_DATABASE_SOURCE not set")
	}
	d, cleanup, err := NewData(&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: src}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(cleanup)
	return d
}

// outboxTypes returns the ce_type of the outbox rows for aggregate, in insert order,
// and deletes those rows and the todo when the test ends.
func outboxTypes(t *testing.T, d *Data, aggregate uuid.UUID) []string {
	t.Helper()
	t.Cleanup(func() {
		_, _ = d.SQL().Exec(`DELETE FROM "todo"."outbox" WHERE metadata->>'aggregate_id' = $1`, aggregate.String())
		_, _ = d.SQL().Exec(`DELETE FROM "todo"."todo" WHERE id = $1`, aggregate)
	})
	rows, err := d.SQL().Query(`SELECT metadata->>'ce_type' FROM "todo"."outbox" WHERE metadata->>'aggregate_id' = $1 ORDER BY "offset"`, aggregate.String())
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var types []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		types = append(types, s)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return types
}

func TestCreateUpdateDeleteEmitOneEventEach(t *testing.T) {
	d := newTestData(t)
	ctx := context.Background()
	repo := NewTodoRepo(d, noop.NewTracerProvider())
	out, err := repo.CreateTodo(ctx, &model.Todo{Title: "events-crud"})
	if err != nil {
		t.Fatal(err)
	}
	out.Title = "events-crud-updated"
	if _, err := repo.UpdateTodo(ctx, out); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteTodo(ctx, out.ID); err != nil {
		t.Fatal(err)
	}
	got := strings.Join(outboxTypes(t, d, out.ID), ",")
	want := "todo.event.v1.TodoCreatedEvent,todo.event.v1.TodoUpdatedEvent,todo.event.v1.TodoDeletedEvent"
	if got != want {
		t.Fatalf("outbox types = %s, want %s", got, want)
	}
}

func TestOutboxRollsBackRepoWriteOnStoreError(t *testing.T) {
	d := newTestData(t)
	ctx := context.Background()
	repo := NewTodoRepoWithOutbox(&todoRepo{data: d}, outbox.NewTransactor(d.SQL()), outbox.NewStore("todo_missing", watermill.NopLogger{}))
	registerTodoEvents(repo.Events())
	title := "rollback-" + uuid.NewString()
	t.Cleanup(func() { _, _ = d.SQL().Exec(`DELETE FROM "todo"."todo" WHERE title = $1`, title) })
	if _, err := repo.CreateTodo(ctx, &model.Todo{Title: title}); err == nil {
		t.Fatal("CreateTodo succeeded with a missing outbox table")
	}
	n, err := d.DB(ctx).Todo.Query().Where(todo.TitleEQ(title)).Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("%d todo rows survived the failed outbox write", n)
	}
}

func TestUpdateMissingTodoWritesNoEvent(t *testing.T) {
	d := newTestData(t)
	id := uuid.New()
	_, err := NewTodoRepo(d, noop.NewTracerProvider()).UpdateTodo(context.Background(), &model.Todo{ID: id, Title: "missing"})
	if !errors.Is(err, todoerrors.ErrTodoNotFound) {
		t.Fatalf("err = %v, want not found", err)
	}
	if got := outboxTypes(t, d, id); len(got) != 0 {
		t.Fatalf("outbox rows for missing todo: %v", got)
	}
}

func TestEventCarriesProducerTrace(t *testing.T) {
	d := newTestData(t)
	exp := tracetest.NewInMemoryExporter()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exp))
	t.Cleanup(func() { _ = tp.Shutdown(context.Background()) })
	out, err := NewTodoRepo(d, tp).CreateTodo(context.Background(), &model.Todo{Title: "events-trace"})
	if err != nil {
		t.Fatal(err)
	}
	var traceID string
	for _, s := range exp.GetSpans() {
		if s.Name == "TodoRepo.CreateTodo" {
			traceID = s.SpanContext.TraceID().String()
		}
	}
	if traceID == "" {
		t.Fatal("no TodoRepo.CreateTodo span")
	}
	outboxTypes(t, d, out.ID) // registers cleanup
	var tp1 string
	if err := d.SQL().QueryRow(`SELECT metadata->>'traceparent' FROM "todo"."outbox" WHERE metadata->>'aggregate_id' = $1`, out.ID.String()).Scan(&tp1); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tp1, traceID) {
		t.Fatalf("traceparent %q does not carry trace %s", tp1, traceID)
	}
}
