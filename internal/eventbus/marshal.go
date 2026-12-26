package eventbus

import (
	"context"
	"fmt"
	"time"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// Message header names (CloudEvents-style where one exists).
const (
	HeaderID          = "ce_id"
	HeaderType        = "ce_type"
	HeaderSource      = "ce_source"
	HeaderTime        = "ce_time"
	HeaderTopic       = "topic"
	HeaderAggregateID = "aggregate_id"
	HeaderExpireAt    = "expire_at"
	HeaderTraceparent = "traceparent"
)

// Stamp fills the store-owned metadata fields of ev.
func Stamp(ctx context.Context, ev Event, source string, now time.Time) error {
	o, err := Options(ev)
	if err != nil {
		return err
	}
	d, err := ttl(o)
	if err != nil {
		return fmt.Errorf("eventbus: invalid ttl %q: %w", o.GetTtl(), err)
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	if ev.GetMetadata() == nil {
		r := ev.ProtoReflect()
		fd := r.Descriptor().Fields().ByNumber(1)
		r.Set(fd, r.NewField(fd))
	}
	m := ev.GetMetadata()
	m.Id = id.String()
	m.Type = string(ev.ProtoReflect().Descriptor().FullName())
	m.Version = o.GetVersion()
	m.Topic = o.GetTopic()
	m.Source = source
	m.CreatedAt = timestamppb.New(now)
	if m.AggregateType == "" {
		m.AggregateType = o.GetAggregate()
	}
	if m.OccurredAt == nil {
		m.OccurredAt = timestamppb.New(now)
	}
	if m.ExpireAt == nil && d > 0 {
		m.ExpireAt = timestamppb.New(m.OccurredAt.AsTime().Add(d))
	}
	carrier := propagation.MapCarrier{}
	propagation.TraceContext{}.Inject(ctx, carrier)
	m.Traceparent = carrier.Get("traceparent")
	if m.CorrelationId == "" {
		if sc := trace.SpanContextFromContext(ctx); sc.HasTraceID() {
			m.CorrelationId = sc.TraceID().String()
		} else {
			m.CorrelationId = m.Id
		}
	}
	return nil
}

// Marshal encodes a stamped event as a message; headers are copied from its metadata.
func Marshal(ev Event) (*message.Message, error) {
	b, err := proto.Marshal(ev)
	if err != nil {
		return nil, err
	}
	m := ev.GetMetadata()
	msg := message.NewMessage(m.GetId(), b)
	msg.Metadata.Set(HeaderID, m.GetId())
	msg.Metadata.Set(HeaderType, m.GetType())
	msg.Metadata.Set(HeaderSource, m.GetSource())
	msg.Metadata.Set(HeaderTime, m.GetOccurredAt().AsTime().Format(time.RFC3339Nano))
	msg.Metadata.Set(HeaderTopic, m.GetTopic())
	msg.Metadata.Set(HeaderAggregateID, m.GetAggregateId())
	if m.GetExpireAt() != nil {
		msg.Metadata.Set(HeaderExpireAt, m.GetExpireAt().AsTime().Format(time.RFC3339Nano))
	}
	msg.Metadata.Set(HeaderTraceparent, m.GetTraceparent())
	return msg, nil
}

// Unmarshal decodes the message payload into the given event.
func Unmarshal(msg *message.Message, into Event) error {
	return proto.Unmarshal(msg.Payload, into)
}

// Expired reports whether the message's expire_at header is before now.
func Expired(msg *message.Message, now time.Time) bool {
	h := msg.Metadata.Get(HeaderExpireAt)
	if h == "" {
		return false
	}
	// A malformed expire_at is treated as not expired: deliver rather than drop.
	t, err := time.Parse(time.RFC3339Nano, h)
	return err == nil && now.After(t)
}
