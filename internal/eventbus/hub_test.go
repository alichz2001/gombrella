package eventbus

import (
	"context"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/watermill/message"

	"github.com/alichz2001/gombrella/internal/conf"
	todoshare "github.com/alichz2001/gombrella/services/todo/api"
	todoeventv1 "github.com/alichz2001/gombrella/services/todo/event/v1"
)

func TestHubDispatchesByEventType(t *testing.T) {
	bus, cleanup, err := NewBus(&conf.Events{Driver: "gochannel"}, &conf.Data{}, discard)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	r, err := NewRouter(discard)
	if err != nil {
		t.Fatal(err)
	}
	hub := NewHub(r, bus, discard)

	got := make(chan string, 10)
	if err := hub.Register("g", On(func(_ context.Context, ev *todoeventv1.TodoCreatedEvent) error {
		got <- ev.GetTodo().GetId()
		return nil
	})); err != nil {
		t.Fatal(err)
	}
	if err := hub.Register("g"); err == nil {
		t.Fatal("want error for a consumer group registered twice")
	}

	go func() { _ = r.Start(context.Background()) }()
	defer r.Stop(context.Background())
	<-r.Running()

	created := func(id string, now time.Time) *message.Message {
		ev := &todoeventv1.TodoCreatedEvent{Todo: &todoshare.Todo{Id: id}}
		if err := Stamp(context.Background(), ev, "todo", now); err != nil {
			t.Fatal(err)
		}
		msg, err := Marshal(ev)
		if err != nil {
			t.Fatal(err)
		}
		return msg
	}
	topic := "todo.todo.created"

	garbage := created("x", time.Now())
	garbage.Payload = []byte{0xff, 0xff, 0xff}
	expired := created("expired", time.Now())
	expired.Metadata.Set(HeaderExpireAt, time.Now().Add(-time.Hour).Format(time.RFC3339Nano))
	unknown := created("unknown", time.Now())
	unknown.Metadata.Set(HeaderType, "todo.event.v1.SomethingElse")

	// Delivery is in order, so "ok" arriving proves the first three were acked, not retried.
	for _, m := range []*message.Message{garbage, expired, unknown, created("ok", time.Now())} {
		if err := bus.Publisher.Publish(topic, m); err != nil {
			t.Fatal(err)
		}
	}
	select {
	case id := <-got:
		if id != "ok" {
			t.Fatalf("handler got %q, want only %q", id, "ok")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timeout: valid event never dispatched")
	}
	select {
	case id := <-got:
		t.Fatalf("unexpected extra dispatch %q", id)
	case <-time.After(200 * time.Millisecond):
	}
}

func TestHubRejectsDuplicateEventType(t *testing.T) {
	r, err := NewRouter(discard)
	if err != nil {
		t.Fatal(err)
	}
	bus, cleanup, err := NewBus(&conf.Events{Driver: "gochannel"}, &conf.Data{}, discard)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	h := func(context.Context, *todoeventv1.TodoCreatedEvent) error { return nil }
	if err := NewHub(r, bus, discard).Register("g", On(h), On(h)); err == nil {
		t.Fatal("want error for two handlers of one event type in one group")
	}
}
