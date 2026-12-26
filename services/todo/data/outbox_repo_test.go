package data

import (
	"context"
	"errors"
	"testing"

	"github.com/alichz2001/gombrella/internal/eventbus"
	sharev1 "github.com/alichz2001/gombrella/internal/share_proto/event/v1"
	"github.com/alichz2001/gombrella/services/todo/biz"
	todoerrors "github.com/alichz2001/gombrella/services/todo/errors"
	todoeventv1 "github.com/alichz2001/gombrella/services/todo/event/v1"
	"github.com/alichz2001/gombrella/services/todo/model"

	"github.com/google/uuid"
)

type fakeBase struct {
	out *model.Todo
	err error
}

func (f fakeBase) FindByID(context.Context, uuid.UUID) (*model.Todo, error) { return f.out, f.err }
func (f fakeBase) ListTodos(context.Context, ...biz.ListOption) ([]*model.Todo, error) {
	return nil, f.err
}
func (f fakeBase) CreateTodo(context.Context, *model.Todo) (*model.Todo, error) { return f.out, f.err }
func (f fakeBase) UpdateTodo(context.Context, *model.Todo) (*model.Todo, error) { return f.out, f.err }
func (f fakeBase) DeleteTodo(context.Context, uuid.UUID) error                  { return f.err }

type fakeTx struct{ calls int }

func (f *fakeTx) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	f.calls++
	return fn(ctx)
}

type fakeStore struct {
	calls  int
	events []eventbus.Event
	err    error
}

func (f *fakeStore) Store(_ context.Context, evs ...eventbus.Event) error {
	f.calls++
	f.events = append(f.events, evs...)
	return f.err
}

func newFakeOutbox(base fakeBase) (*TodoRepoWithOutbox, *fakeTx, *fakeStore) {
	tx, st := &fakeTx{}, &fakeStore{}
	return NewTodoRepoWithOutbox(base, tx, st), tx, st
}

func created(id string) eventbus.Event {
	return &todoeventv1.TodoCreatedEvent{Metadata: &sharev1.EventMetadata{AggregateId: id}}
}

func TestOutboxBuilderReceivesOutput(t *testing.T) {
	out := &model.Todo{ID: uuid.New()}
	r, _, st := newFakeOutbox(fakeBase{out: out})
	var got *model.Todo
	r.Events().CreateTodo().RegisterEvent(&todoeventv1.TodoCreatedEvent{}, func(_ context.Context, o *model.Todo) (eventbus.Event, error) {
		got = o
		return created(o.ID.String()), nil
	})
	res, err := r.CreateTodo(context.Background(), &model.Todo{})
	if err != nil || res != out {
		t.Fatalf("CreateTodo = %v, %v", res, err)
	}
	if got != out || len(st.events) != 1 {
		t.Fatalf("builder got %v, store got %d events", got, len(st.events))
	}
}

func TestOutboxDeleteBuilderGetsArgs(t *testing.T) {
	r, _, st := newFakeOutbox(fakeBase{})
	id := uuid.New()
	var got uuid.UUID
	r.Events().DeleteTodo().RegisterEvent(&todoeventv1.TodoDeletedEvent{}, func(_ context.Context, i uuid.UUID) (eventbus.Event, error) {
		got = i
		return &todoeventv1.TodoDeletedEvent{Metadata: &sharev1.EventMetadata{}}, nil
	})
	if err := r.DeleteTodo(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if got != id || st.calls != 1 {
		t.Fatalf("builder got %v, store calls %d", got, st.calls)
	}
}

func TestOutboxNilEventSkipped(t *testing.T) {
	r, _, st := newFakeOutbox(fakeBase{out: &model.Todo{}})
	r.Events().CreateTodo().RegisterEvent(&todoeventv1.TodoCreatedEvent{}, func(context.Context, *model.Todo) (eventbus.Event, error) {
		return nil, nil
	})
	if _, err := r.CreateTodo(context.Background(), &model.Todo{}); err != nil {
		t.Fatal(err)
	}
	if st.calls != 0 {
		t.Fatalf("store called %d times", st.calls)
	}
}

func TestOutboxMultipleBuildersInOrder(t *testing.T) {
	r, _, st := newFakeOutbox(fakeBase{out: &model.Todo{}})
	for _, id := range []string{"a", "b"} {
		r.Events().CreateTodo().RegisterEvent(&todoeventv1.TodoCreatedEvent{}, func(context.Context, *model.Todo) (eventbus.Event, error) {
			return created(id), nil
		})
	}
	if _, err := r.CreateTodo(context.Background(), &model.Todo{}); err != nil {
		t.Fatal(err)
	}
	if st.calls != 1 || len(st.events) != 2 ||
		st.events[0].GetMetadata().GetAggregateId() != "a" || st.events[1].GetMetadata().GetAggregateId() != "b" {
		t.Fatalf("store calls %d events %v", st.calls, st.events)
	}
}

func TestOutboxPrototypeMismatchFails(t *testing.T) {
	r, _, st := newFakeOutbox(fakeBase{out: &model.Todo{}})
	r.Events().CreateTodo().RegisterEvent(&todoeventv1.TodoCreatedEvent{}, func(context.Context, *model.Todo) (eventbus.Event, error) {
		return &todoeventv1.TodoDeletedEvent{Metadata: &sharev1.EventMetadata{}}, nil
	})
	out, err := r.CreateTodo(context.Background(), &model.Todo{})
	if err == nil || out != nil {
		t.Fatalf("CreateTodo = %v, %v; want nil result and an error", out, err)
	}
	if st.calls != 0 {
		t.Fatalf("store called %d times", st.calls)
	}
}

func TestOutboxBuilderErrorSkipsStore(t *testing.T) {
	r, _, st := newFakeOutbox(fakeBase{out: &model.Todo{}})
	boom := errors.New("boom")
	r.Events().CreateTodo().RegisterEvent(&todoeventv1.TodoCreatedEvent{}, func(context.Context, *model.Todo) (eventbus.Event, error) {
		return nil, boom
	})
	if _, err := r.CreateTodo(context.Background(), &model.Todo{}); !errors.Is(err, boom) {
		t.Fatalf("err = %v, want boom", err)
	}
	if st.calls != 0 {
		t.Fatalf("store called %d times", st.calls)
	}
}

func TestOutboxBaseErrorSkipsBuilders(t *testing.T) {
	r, _, st := newFakeOutbox(fakeBase{err: todoerrors.ErrTodoNotFound})
	ran := false
	r.Events().UpdateTodo().RegisterEvent(&todoeventv1.TodoUpdatedEvent{}, func(context.Context, *model.Todo) (eventbus.Event, error) {
		ran = true
		return nil, nil
	})
	if _, err := r.UpdateTodo(context.Background(), &model.Todo{}); !errors.Is(err, todoerrors.ErrTodoNotFound) {
		t.Fatalf("err = %v, want not found", err)
	}
	if ran || st.calls != 0 {
		t.Fatalf("builder ran %v, store calls %d", ran, st.calls)
	}
}

func TestOutboxPassThroughWithoutBuilders(t *testing.T) {
	r, tx, _ := newFakeOutbox(fakeBase{out: &model.Todo{}})
	r.Events().CreateTodo().RegisterEvent(&todoeventv1.TodoCreatedEvent{}, func(context.Context, *model.Todo) (eventbus.Event, error) {
		return nil, nil
	})
	if _, err := r.FindByID(context.Background(), uuid.New()); err != nil {
		t.Fatal(err)
	}
	if _, err := r.ListTodos(context.Background()); err != nil {
		t.Fatal(err)
	}
	if tx.calls != 0 {
		t.Fatalf("transactor called %d times", tx.calls)
	}
}

func TestRegisterEventPanicsOnInvalidPrototype(t *testing.T) {
	r, _, _ := newFakeOutbox(fakeBase{})
	defer func() {
		if recover() == nil {
			t.Fatal("RegisterEvent did not panic")
		}
	}()
	r.Events().CreateTodo().RegisterEvent(notAnEvent{&sharev1.EventMetadata{}}, func(context.Context, *model.Todo) (eventbus.Event, error) {
		return nil, nil
	})
}

// notAnEvent satisfies eventbus.Event at compile time, but EventMetadata has no (event) option.
type notAnEvent struct{ *sharev1.EventMetadata }

func (notAnEvent) GetMetadata() *sharev1.EventMetadata { return nil }

func TestOutboxTypedNilEventSkipped(t *testing.T) {
	out := &model.Todo{ID: uuid.New()}
	r, _, st := newFakeOutbox(fakeBase{out: out})
	r.Events().CreateTodo().RegisterEvent(&todoeventv1.TodoCreatedEvent{}, func(context.Context, *model.Todo) (eventbus.Event, error) {
		return (*todoeventv1.TodoCreatedEvent)(nil), nil
	})
	res, err := r.CreateTodo(context.Background(), &model.Todo{})
	if err != nil || res != out {
		t.Fatalf("CreateTodo = %v, %v", res, err)
	}
	if st.calls != 0 {
		t.Fatalf("store called %d times", st.calls)
	}
}
