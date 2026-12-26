package eventbus

import (
	"context"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/sdk/trace"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	sharev1 "github.com/alichz2001/gombrella/internal/share_proto/event/v1"
	todoeventv1 "github.com/alichz2001/gombrella/services/todo/event/v1"
)

var t0 = time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

func newCreated() *todoeventv1.TodoCreatedEvent {
	return &todoeventv1.TodoCreatedEvent{Metadata: &sharev1.EventMetadata{AggregateId: "a1"}}
}

func TestStampFillsStoreFields(t *testing.T) {
	ev := newCreated()
	if err := Stamp(context.Background(), ev, "todo", t0); err != nil {
		t.Fatal(err)
	}
	m := ev.Metadata
	if m.Type != "todo.event.v1.TodoCreatedEvent" || m.Topic != "todo.todo.created" || m.Version != "1.0.0" ||
		m.Source != "todo" || m.AggregateType != "todo" {
		t.Errorf("bad metadata: %v", m)
	}
	if !m.CreatedAt.AsTime().Equal(t0) || !m.OccurredAt.AsTime().Equal(t0) || m.ExpireAt != nil {
		t.Errorf("bad times: %v", m)
	}
	id, err := uuid.Parse(m.Id)
	if err != nil || id.Version() != 7 {
		t.Errorf("id %q not uuidv7: %v", m.Id, err)
	}
	if m.CorrelationId != m.Id {
		t.Errorf("correlation %q != id", m.CorrelationId)
	}
}

func TestStampKeepsOccurredAt(t *testing.T) {
	ev := newCreated()
	occ := t0.Add(-time.Hour)
	ev.Metadata.OccurredAt = timestamppb.New(occ)
	if err := Stamp(context.Background(), ev, "todo", t0); err != nil {
		t.Fatal(err)
	}
	if !ev.Metadata.OccurredAt.AsTime().Equal(occ) {
		t.Error("occurred_at overwritten")
	}
}

func TestStampNilMetadata(t *testing.T) {
	ev := &todoeventv1.TodoDeletedEvent{}
	if err := Stamp(context.Background(), ev, "todo", t0); err != nil {
		t.Fatal(err)
	}
	if ev.Metadata == nil || ev.Metadata.Id == "" {
		t.Error("metadata not created")
	}
}

func TestStampTraceparent(t *testing.T) {
	ctx, span := trace.NewTracerProvider().Tracer("t").Start(context.Background(), "s")
	ev := newCreated()
	if err := Stamp(ctx, ev, "todo", t0); err != nil {
		t.Fatal(err)
	}
	sc := span.SpanContext()
	want := "00-" + sc.TraceID().String() + "-" + sc.SpanID().String() + "-01"
	if ev.Metadata.Traceparent != want || ev.Metadata.CorrelationId != sc.TraceID().String() {
		t.Errorf("traceparent %q correlation %q", ev.Metadata.Traceparent, ev.Metadata.CorrelationId)
	}
}

func TestMarshalRoundTrip(t *testing.T) {
	ctx, _ := trace.NewTracerProvider().Tracer("t").Start(context.Background(), "s")
	ev := newCreated()
	if err := Stamp(ctx, ev, "todo", t0); err != nil {
		t.Fatal(err)
	}
	msg, err := Marshal(ev)
	if err != nil {
		t.Fatal(err)
	}
	got := &todoeventv1.TodoCreatedEvent{}
	if err := Unmarshal(msg, got); err != nil {
		t.Fatal(err)
	}
	m := ev.Metadata
	if !proto.Equal(ev, got) || msg.UUID != m.Id ||
		msg.Metadata.Get(HeaderTopic) != m.Topic || msg.Metadata.Get(HeaderAggregateID) != "a1" ||
		msg.Metadata.Get(HeaderTraceparent) != m.Traceparent || msg.Metadata.Get(HeaderType) != m.Type {
		t.Errorf("round trip mismatch: %v", msg.Metadata)
	}
}

func TestExpired(t *testing.T) {
	now := time.Now()
	for h, want := range map[string]bool{
		"": false,
		now.Add(-time.Minute).Format(time.RFC3339Nano): true,
		now.Add(time.Minute).Format(time.RFC3339Nano):  false,
	} {
		msg := message.NewMessage("x", nil)
		if h != "" {
			msg.Metadata.Set(HeaderExpireAt, h)
		}
		if Expired(msg, now) != want {
			t.Errorf("%q: want %v", h, want)
		}
	}
}
