package data

import (
	"context"

	"github.com/alichz2001/gombrella/internal/eventbus"
	sharev1 "github.com/alichz2001/gombrella/internal/share_proto/event/v1"
	"github.com/alichz2001/gombrella/services/todo/dto"
	todoeventv1 "github.com/alichz2001/gombrella/services/todo/event/v1"
	"github.com/alichz2001/gombrella/services/todo/model"

	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// registerTodoEvents maps repo results (DO) to event protos, the bus's PO.
// Builders set only the aggregate and occurrence time; the Store fills the rest.
func registerTodoEvents(e *TodoRepoEvents) {
	e.CreateTodo().RegisterEvent(&todoeventv1.TodoCreatedEvent{}, func(_ context.Context, out *model.Todo) (eventbus.Event, error) {
		return &todoeventv1.TodoCreatedEvent{
			Metadata: &sharev1.EventMetadata{AggregateId: out.ID.String(), OccurredAt: timestamppb.New(out.CreatedAt)},
			Todo:     dto.FromTodo(out),
		}, nil
	})
	e.UpdateTodo().RegisterEvent(&todoeventv1.TodoUpdatedEvent{}, func(_ context.Context, out *model.Todo) (eventbus.Event, error) {
		return &todoeventv1.TodoUpdatedEvent{
			Metadata: &sharev1.EventMetadata{AggregateId: out.ID.String(), OccurredAt: timestamppb.New(out.UpdatedAt)},
			Todo:     dto.FromTodo(out),
		}, nil
	})
	e.DeleteTodo().RegisterEvent(&todoeventv1.TodoDeletedEvent{}, func(_ context.Context, id uuid.UUID) (eventbus.Event, error) {
		return &todoeventv1.TodoDeletedEvent{Metadata: &sharev1.EventMetadata{AggregateId: id.String()}, TodoId: id.String()}, nil
	})
}
