package service

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/alichz2001/gombrella/internal/conf"
	"github.com/alichz2001/gombrella/internal/eventbus"
	"github.com/alichz2001/gombrella/services/profile/biz"
	todoshare "github.com/alichz2001/gombrella/services/todo/api"
	todoeventv1 "github.com/alichz2001/gombrella/services/todo/event/v1"
)

func TestProfileServiceHandlesTodoCreated(t *testing.T) {
	var buf syncBuffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	svc := NewProfileService(biz.NewProfileUsecase(nil, logger))

	bus, cleanup, err := eventbus.NewBus(&conf.Events{Driver: "gochannel"}, &conf.Data{}, logger)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	r, err := eventbus.NewRouter(logger)
	if err != nil {
		t.Fatal(err)
	}
	if err := eventbus.NewHub(r, bus, logger).Register("profile", svc.Subscriptions()...); err != nil {
		t.Fatal(err)
	}
	go func() { _ = r.Start(context.Background()) }()
	defer r.Stop(context.Background())
	<-r.Running()

	const todoID = "0193a5b2-7c1e-7a00-8000-000000000001"
	for _, id := range []string{"not-a-uuid", todoID} {
		ev := &todoeventv1.TodoCreatedEvent{Todo: &todoshare.Todo{Id: id, Title: "buy milk"}}
		if err := eventbus.Stamp(context.Background(), ev, "todo", time.Now()); err != nil {
			t.Fatal(err)
		}
		msg, err := eventbus.Marshal(ev)
		if err != nil {
			t.Fatal(err)
		}
		if err := bus.Publisher.Publish(ev.GetMetadata().GetTopic(), msg); err != nil {
			t.Fatal(err)
		}
	}
	deadline := time.Now().Add(3 * time.Second)
	for !strings.Contains(buf.String(), "todo_id="+todoID) {
		if time.Now().After(deadline) {
			t.Fatalf("todo created never logged; log:\n%s", buf.String())
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !strings.Contains(buf.String(), "eventbus: dropping event") {
		t.Errorf("invalid id was not dropped with a log; log:\n%s", buf.String())
	}
}

// syncBuffer lets the router goroutine write while the test reads.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}
