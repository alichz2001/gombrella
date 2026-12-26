package biz

import (
	"context"
	"log/slog"

	todoeventv1 "github.com/alichz2001/gombrella/services/todo/event/v1"
	"github.com/google/uuid"
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(NewProfileUsecase)

type Profile struct {
	ID       uuid.UUID
	Username string
}

type ProfileRepo interface {
	FindByID(context.Context, uuid.UUID) (*Profile, error)
}

type ProfileUsecase struct {
	repo ProfileRepo
	log  *slog.Logger
}

func NewProfileUsecase(repo ProfileRepo, logger *slog.Logger) *ProfileUsecase {
	return &ProfileUsecase{repo: repo, log: logger}
}

func (uc *ProfileUsecase) GetProfile(ctx context.Context, id uuid.UUID) (*Profile, error) {
	return uc.repo.FindByID(ctx, id)
}

// OnTodoCreated reacts to a todo being created. For now it only logs.
func (uc *ProfileUsecase) OnTodoCreated(ctx context.Context, ev *todoeventv1.TodoCreatedEvent) error {
	uc.log.InfoContext(ctx, "profile: todo created",
		"event_id", ev.GetMetadata().GetId(),
		"todo_id", ev.GetTodo().GetId(),
		"title", ev.GetTodo().GetTitle(),
		"occurred_at", ev.GetMetadata().GetOccurredAt().AsTime(),
	)
	return nil
}
