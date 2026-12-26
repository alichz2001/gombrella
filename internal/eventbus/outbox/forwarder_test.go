package outbox

import (
	"context"
	"io"
	"log/slog"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	wsql "github.com/ThreeDotsLabs/watermill-sql/v4/pkg/sql"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/pubsub/gochannel"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/alichz2001/gombrella/internal/conf"
	"github.com/alichz2001/gombrella/internal/eventbus"
)

// forwardEnv runs a real router forwarding gochannel outbox -> bus.
func forwardEnv(t *testing.T, bus message.Publisher) (out *gochannel.GoChannel) {
	t.Helper()
	wl := watermill.NopLogger{}
	out = gochannel.NewGoChannel(gochannel.Config{}, wl)
	r, err := message.NewRouter(message.RouterConfig{}, wl)
	if err != nil {
		t.Fatal(err)
	}
	AddForwarder(r, "todo", out, bus, slog.New(slog.DiscardHandler))
	ctx, cancel := context.WithCancel(context.Background())
	go func() { _ = r.Run(ctx) }()
	t.Cleanup(func() { cancel(); _ = r.Close(); _ = out.Close() })
	<-r.Running()
	return out
}

func stamped(t *testing.T, expire time.Time) *message.Message {
	t.Helper()
	ev := newCreated()
	if !expire.IsZero() {
		ev.Metadata.ExpireAt = timestamppb.New(expire)
	}
	if err := eventbus.Stamp(context.Background(), ev, "todo", time.Now()); err != nil {
		t.Fatal(err)
	}
	if !expire.IsZero() {
		ev.Metadata.ExpireAt = timestamppb.New(expire)
	}
	msg, err := eventbus.Marshal(ev)
	if err != nil {
		t.Fatal(err)
	}
	return msg
}

func TestForwarderRepublishesToHeaderTopic(t *testing.T) {
	bus := gochannel.NewGoChannel(gochannel.Config{}, watermill.NopLogger{})
	defer bus.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	ch, err := bus.Subscribe(ctx, "todo.todo.created")
	if err != nil {
		t.Fatal(err)
	}
	out := forwardEnv(t, bus)
	msg := stamped(t, time.Time{})
	if err := out.Publish(OutboxTopic, msg); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-ch:
		got.Ack()
		if got.UUID != msg.UUID || got.Metadata.Get(eventbus.HeaderID) != msg.Metadata.Get(eventbus.HeaderID) ||
			got.Metadata.Get(eventbus.HeaderTopic) != "todo.todo.created" {
			t.Fatalf("got %v / %v, want %v / %v", got.UUID, got.Metadata, msg.UUID, msg.Metadata)
		}
	case <-ctx.Done():
		t.Fatal("timeout")
	}
}

func TestForwarderDropsExpired(t *testing.T) {
	bus := gochannel.NewGoChannel(gochannel.Config{}, watermill.NopLogger{})
	defer bus.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	ch, _ := bus.Subscribe(ctx, "todo.todo.created")
	out := forwardEnv(t, bus)
	if err := out.Publish(OutboxTopic, stamped(t, time.Now().Add(-time.Hour))); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ch:
		t.Fatal("expired message was forwarded")
	case <-ctx.Done():
	}
}

type flakyBus struct {
	mu    sync.Mutex
	calls int
	got   chan *message.Message
}

func (f *flakyBus) Publish(_ string, msgs ...*message.Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.calls == 1 {
		return io.ErrClosedPipe
	}
	for _, m := range msgs {
		f.got <- m
	}
	return nil
}
func (f *flakyBus) Close() error { return nil }

func TestForwarderNacksOnBusError(t *testing.T) {
	bus := &flakyBus{got: make(chan *message.Message, 2)}
	out := forwardEnv(t, bus)
	if err := out.Publish(OutboxTopic, stamped(t, time.Time{})); err != nil {
		t.Fatal(err)
	}
	select {
	case <-bus.got:
	case <-time.After(5 * time.Second):
		t.Fatal("not redelivered")
	}
	if bus.calls != 2 {
		t.Fatalf("calls = %d, want 2", bus.calls)
	}
}

// Real postgres end to end: outbox.Store in a tx -> forwarder -> postgres bus.
func TestForwarderPostgresRoundTrip(t *testing.T) {
	db := openDB(t)
	src := os.Getenv("TEST_DATABASE_SOURCE")
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	bus, cleanup, err := eventbus.NewBus(
		&conf.Events{Driver: "postgres", Postgres: &conf.Events_Postgres{PollInterval: durationpb.New(50 * time.Millisecond)}},
		&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: src}}, logger)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	ev := newCreated()
	err = NewTransactor(db).InTx(context.Background(), func(ctx context.Context) error {
		return NewStore("todo", nil).Store(ctx, ev)
	})
	if err != nil {
		t.Fatal(err)
	}
	id := ev.GetMetadata().GetId()
	t.Cleanup(func() { _, _ = db.Exec(`DELETE FROM todo.outbox WHERE uuid = $1`, id) })
	// Fresh bus topic: a table left by an older run may still have a JSON payload column.
	topic := "rt." + id

	busSub, err := bus.NewSubscriber("roundtrip-" + id)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ch, err := busSub.Subscribe(ctx, topic)
	if err != nil {
		t.Fatal(err)
	}
	r, err := message.NewRouter(message.RouterConfig{}, watermill.NopLogger{})
	if err != nil {
		t.Fatal(err)
	}
	// Fresh consumer group so earlier outbox rows are not what we wait for.
	fsub, err := wsql.NewSubscriber(wsql.BeginnerFromStdSQL(db), wsql.SubscriberConfig{
		SchemaAdapter: SchemaAdapter("todo"), OffsetsAdapter: OffsetsAdapter("todo"),
		ConsumerGroup: "rt-" + id, PollInterval: 50 * time.Millisecond,
	}, watermill.NopLogger{})
	if err != nil {
		t.Fatal(err)
	}
	AddForwarder(r, "todo", fsub, retopic{bus.Publisher, topic}, slog.New(slog.DiscardHandler))
	go func() { _ = r.Run(ctx) }()
	defer r.Close()
	for {
		select {
		case got := <-ch:
			got.Ack()
			if got.UUID == id {
				return
			}
		case <-ctx.Done():
			t.Fatal("event never reached the bus")
		}
	}
}

// retopic sends everything to one topic.
type retopic struct {
	message.Publisher
	topic string
}

func (p retopic) Publish(_ string, msgs ...*message.Message) error {
	return p.Publisher.Publish(p.topic, msgs...)
}

type countBus struct {
	mu    sync.Mutex
	calls int
}

func (c *countBus) Publish(string, ...*message.Message) error {
	c.mu.Lock()
	c.calls++
	c.mu.Unlock()
	return nil
}
func (c *countBus) Close() error { return nil }

func TestForwarderDropsMissingTopic(t *testing.T) {
	bus := &countBus{}
	out := forwardEnv(t, bus)
	msg := stamped(t, time.Time{})
	delete(msg.Metadata, eventbus.HeaderTopic)
	if err := out.Publish(OutboxTopic, msg); err != nil {
		t.Fatal(err)
	}
	time.Sleep(500 * time.Millisecond)
	bus.mu.Lock()
	defer bus.mu.Unlock()
	if bus.calls != 0 {
		t.Fatalf("calls = %d, want 0", bus.calls)
	}
}
