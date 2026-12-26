package eventbus

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/ThreeDotsLabs/watermill/message"
)

// Permanent marks a handler error that redelivery can never fix, such as an
// invalid field. The hub logs it and acks the message instead of retrying.
func Permanent(err error) error { return permanentError{err} }

type permanentError struct{ error }

func (p permanentError) Unwrap() error { return p.error }

// Subscription pairs one event type with its handler. Build it with On.
type Subscription struct {
	typ      string
	newEvent func() Event
	handle   func(context.Context, Event) error
}

// On subscribes handle to the event type E, e.g.
// On(func(ctx context.Context, ev *todoeventv1.TodoCreatedEvent) error { ... }).
// The topic comes from E's (share.event.v1.event) option.
func On[E Event](handle func(context.Context, E) error) Subscription {
	var zero E
	newEvent := func() Event { return zero.ProtoReflect().New().Interface().(E) }
	return Subscription{
		typ:      string(zero.ProtoReflect().Descriptor().FullName()),
		newEvent: newEvent,
		handle:   func(ctx context.Context, ev Event) error { return handle(ctx, ev.(E)) },
	}
}

// Hub subscribes each module's consumer group to the topics of the events it
// handles, and dispatches every message to the handler for its event type.
type Hub struct {
	r      *Router
	bus    *Bus
	log    *slog.Logger
	mu     sync.Mutex
	groups map[string]bool
}

func NewHub(r *Router, bus *Bus, logger *slog.Logger) *Hub {
	return &Hub{r: r, bus: bus, log: logger, groups: map[string]bool{}}
}

// Register adds a module's subscriptions under its consumer group. Call it once
// per group, before the router starts.
func (h *Hub) Register(group string, subs ...Subscription) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.groups[group] {
		// A second subscriber in the same group would split the group's messages.
		return fmt.Errorf("eventbus: consumer group %q already registered", group)
	}
	handlers := make(map[string]Subscription, len(subs))
	var topics []string
	seen := map[string]bool{}
	for _, s := range subs {
		if _, dup := handlers[s.typ]; dup {
			return fmt.Errorf("eventbus: group %q has two handlers for %s", group, s.typ)
		}
		handlers[s.typ] = s
		o, err := Options(s.newEvent())
		if err != nil {
			return err
		}
		if !seen[o.GetTopic()] {
			seen[o.GetTopic()] = true
			topics = append(topics, o.GetTopic())
		}
	}
	h.groups[group] = true
	if len(topics) == 0 {
		return nil
	}
	sub, err := h.bus.NewSubscriber(group)
	if err != nil {
		return err
	}
	for _, topic := range topics {
		h.r.AddConsumerHandler(group+"."+topic, topic, sub, func(msg *message.Message) error {
			return h.dispatch(group, handlers, msg)
		})
	}
	return nil
}

// dispatch acks (returns nil) every message that redelivery can never fix, so one
// bad message can't wedge the group. Other handler errors are returned and retried.
func (h *Hub) dispatch(group string, handlers map[string]Subscription, msg *message.Message) error {
	if Expired(msg, time.Now()) {
		h.log.Info("eventbus: dropping expired event", "group", group, "uuid", msg.UUID)
		return nil
	}
	typ := msg.Metadata.Get(HeaderType)
	s, ok := handlers[typ]
	if !ok {
		h.log.Debug("eventbus: no handler for event type", "group", group, "type", typ, "uuid", msg.UUID)
		return nil
	}
	ev := s.newEvent()
	if err := Unmarshal(msg, ev); err != nil {
		h.log.Error("eventbus: dropping undecodable event", "group", group, "type", typ, "uuid", msg.UUID, "err", err)
		return nil
	}
	err := s.handle(msg.Context(), ev)
	var p permanentError
	if errors.As(err, &p) {
		h.log.Error("eventbus: dropping event", "group", group, "type", typ, "uuid", msg.UUID, "err", err)
		return nil
	}
	return err
}
