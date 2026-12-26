package eventbus

import (
	"context"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/alichz2001/gombrella/internal/conf"
)

var discard = slog.New(slog.NewTextHandler(io.Discard, nil))

func TestNewBusRejectsMissingConfig(t *testing.T) {
	if _, _, err := NewBus(nil, &conf.Data{}, discard); err == nil {
		t.Fatal("want error for nil events config")
	}
}

func TestNewBusRejectsUnknownDriver(t *testing.T) {
	for _, d := range []string{"", "kafka"} {
		if _, _, err := NewBus(&conf.Events{Driver: d}, &conf.Data{}, discard); err == nil {
			t.Fatalf("driver %q: want error", d)
		}
	}
}

func TestGoChannelRoundTrip(t *testing.T) {
	bus, cleanup, err := NewBus(&conf.Events{Driver: "gochannel"}, &conf.Data{}, discard)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	ev := newCreated()
	if err := Stamp(context.Background(), ev, "test", time.Now()); err != nil {
		t.Fatal(err)
	}
	msg, err := Marshal(ev)
	if err != nil {
		t.Fatal(err)
	}
	sub, err := bus.NewSubscriber("x")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	ch, err := sub.Subscribe(ctx, ev.GetMetadata().GetTopic())
	if err != nil {
		t.Fatal(err)
	}
	if err := bus.Publisher.Publish(ev.GetMetadata().GetTopic(), msg); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-ch:
		got.Ack()
		out := newCreated()
		if err := Unmarshal(got, out); err != nil {
			t.Fatal(err)
		}
		if !proto.Equal(ev, out) {
			t.Fatalf("got %v want %v", out, ev)
		}
	case <-ctx.Done():
		t.Fatal("timeout")
	}
}

func TestPostgresRoundTripBinaryPayload(t *testing.T) {
	src := os.Getenv("TEST_DATABASE_SOURCE")
	if src == "" {
		t.Skip("TEST_DATABASE_SOURCE not set")
	}
	bus, cleanup, err := NewBus(
		&conf.Events{Driver: "postgres", Postgres: &conf.Events_Postgres{PollInterval: durationpb.New(50 * time.Millisecond)}},
		&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: src}}, discard)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	ev := newCreated()
	if err := Stamp(context.Background(), ev, "test", time.Now()); err != nil {
		t.Fatal(err)
	}
	msg, err := Marshal(ev)
	if err != nil {
		t.Fatal(err)
	}
	// Fresh topic: an earlier run may have left a JSON-payload table for the real one.
	topic := "bytea-test." + ev.GetMetadata().GetId()
	sub, err := bus.NewSubscriber("bytea-test")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ch, err := sub.Subscribe(ctx, topic)
	if err != nil {
		t.Fatal(err)
	}
	if err := bus.Publisher.Publish(topic, msg); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-ch:
		got.Ack()
		out := newCreated()
		if err := Unmarshal(got, out); err != nil || !proto.Equal(ev, out) {
			t.Fatalf("got %v (%v) want %v", out, err, ev)
		}
	case <-ctx.Done():
		t.Fatal("timeout")
	}
}
