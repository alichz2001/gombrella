package service

import (
	"context"
	"fmt"

	"github.com/alichz2001/gombrella/internal/eventbus"
	todoeventv1 "github.com/alichz2001/gombrella/services/todo/event/v1"
	"github.com/google/uuid"
)

// Subscriptions lists the events the profile module consumes and their handlers.
// The registrar hands them to the eventbus Hub.
func (s *ProfileService) Subscriptions() []eventbus.Subscription {
	return []eventbus.Subscription{
		eventbus.On(s.onTodoCreated),
	}
}

func (s *ProfileService) onTodoCreated(ctx context.Context, ev *todoeventv1.TodoCreatedEvent) error {
	// Validate at the boundary; biz gets the event as defined by its proto.
	if _, err := uuid.Parse(ev.GetTodo().GetId()); err != nil {
		return eventbus.Permanent(fmt.Errorf("invalid todo id %q: %w", ev.GetTodo().GetId(), err))
	}
	return s.uc.OnTodoCreated(ctx, ev)
}
