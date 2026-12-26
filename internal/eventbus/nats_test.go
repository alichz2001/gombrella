package eventbus

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/alichz2001/gombrella/internal/conf"
)

func TestNATSStreamName(t *testing.T) {
	if got := NATSStream("todo.todo.created"); got != "todo_todo_created" {
		t.Fatalf("NATSStream = %q", got)
	}
}

func TestNewBusNATSRequiresURL(t *testing.T) {
	if _, _, err := NewBus(&conf.Events{Driver: "nats"}, &conf.Data{}, discard); err == nil {
		t.Fatal("want error for nats driver without url")
	}
}

// TestNATSFanOutAndResume needs a JetStream server: TEST_NATS_URL=nats://127.0.0.1:4223.
func TestNATSFanOutAndResume(t *testing.T) {
	url := os.Getenv("TEST_NATS_URL")
	if url == "" {
		t.Skip("TEST_NATS_URL not set")
	}
	topic := fmt.Sprintf("test.nats.%d", time.Now().UnixNano())
	t.Cleanup(func() { deleteStream(t, url, topic) })

	newBus := func() (*Bus, func()) {
		bus, cleanup, err := NewBus(&conf.Events{Driver: "nats", Nats: &conf.Events_Nats{Url: url}}, &conf.Data{}, discard)
		if err != nil {
			t.Fatal(err)
		}
		return bus, cleanup
	}
	publish := func(bus *Bus, id string) {
		msg := message.NewMessage(id, []byte{0x0a, 0x01, 0xff}) // binary, like proto payloads
		msg.Metadata.Set(HeaderType, "todo.event.v1.TodoCreatedEvent")
		if err := bus.Publisher.Publish(topic, msg); err != nil {
			t.Fatal(err)
		}
	}
	receive := func(bus *Bus, group string, want ...string) {
		t.Helper()
		sub, err := bus.NewSubscriber(group)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		ch, err := sub.Subscribe(ctx, topic)
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range want {
			select {
			case m := <-ch:
				if m.UUID != id || m.Metadata.Get(HeaderType) == "" || !bytes.Equal(m.Payload, []byte{0x0a, 0x01, 0xff}) {
					t.Fatalf("%s got uuid=%q type=%q payload=%x, want %q", group, m.UUID, m.Metadata.Get(HeaderType), m.Payload, id)
				}
				m.Ack()
			case <-time.After(5 * time.Second):
				t.Fatalf("%s: timeout waiting for %q", group, id)
			}
		}
	}

	bus, cleanup := newBus()
	publish(bus, "m1") // no subscriber yet: the stream must be created by Publish
	receive(bus, "a", "m1")
	receive(bus, "b", "m1") // fan-out: each group has its own durable consumer
	cleanup()

	// A restarted group resumes after its last ack, not from the start.
	bus, cleanup = newBus()
	defer cleanup()
	publish(bus, "m2")
	receive(bus, "a", "m2")
}

func deleteStream(t *testing.T, url, topic string) {
	nc, err := nats.Connect(url)
	if err != nil {
		t.Log(err)
		return
	}
	defer nc.Close()
	js, err := jetstream.New(nc)
	if err == nil {
		_ = js.DeleteStream(context.Background(), NATSStream(topic))
	}
}
