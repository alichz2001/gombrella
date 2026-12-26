package biz

import (
	"context"
	"errors"

	v1 "github.com/alichz2001/gombrella/services/notificator/api/v1"
	"github.com/alichz2001/gombrella/services/notificator/model"
	"github.com/google/uuid"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/ordering"
)

// NotificatorRepo is a notificator repo.
type NotificatorRepo interface {
	FindByID(context.Context, uuid.UUID) (*model.Notificator, error)
	ListNotificators(context.Context, ...ListOption) ([]*model.Notificator, error)
	CreateNotificator(context.Context, *model.Notificator) (*model.Notificator, error)
	UpdateNotificator(context.Context, *model.Notificator) (*model.Notificator, error)
	DeleteNotificator(context.Context, uuid.UUID) error
}

// ListOption configures notificator list queries.
type ListOption func(*ListOptions)

// ListOptions are notificator list query options.
type ListOptions struct {
	Filter  filtering.Filter
	OrderBy ordering.OrderBy
	Offset  int
	Limit   int
}

// ListFilter sets a standard AIP filter.
func ListFilter(filter filtering.Filter) ListOption {
	return func(o *ListOptions) {
		o.Filter = filter
	}
}

// ListOrderBy sets a standard AIP order_by value.
func ListOrderBy(orderBy ordering.OrderBy) ListOption {
	return func(o *ListOptions) {
		o.OrderBy = orderBy
	}
}

// ListOffset sets an offset.
func ListOffset(offset int) ListOption {
	return func(o *ListOptions) {
		o.Offset = offset
	}
}

// ListLimit sets a limit.
func ListLimit(limit int) ListOption {
	return func(o *ListOptions) {
		o.Limit = limit
	}
}

// NotificatorUsecase is a Notificator usecase.
type NotificatorUsecase struct {
	repo NotificatorRepo
}

// NewNotificatorUsecase new a Notificator usecase.
func NewNotificatorUsecase(repo NotificatorRepo) *NotificatorUsecase {
	return &NotificatorUsecase{repo: repo}
}

// GetNotificator returns a notificator by ID.
func (uc *NotificatorUsecase) GetNotificator(ctx context.Context, id uuid.UUID) (*model.Notificator, error) {
	if id == uuid.Nil {
		return nil, ErrNotificatorInvalidArgument
	}
	return uc.repo.FindByID(ctx, id)
}

// ListNotificators lists notificators.
func (uc *NotificatorUsecase) ListNotificators(ctx context.Context, opts ...ListOption) ([]*model.Notificator, error) {
	return uc.repo.ListNotificators(ctx, opts...)
}

// CreateNotificator creates a notificator.
func (uc *NotificatorUsecase) CreateNotificator(ctx context.Context, notificator *model.Notificator) (*model.Notificator, error) {
	if err := validateNotificator(notificator); err != nil {
		return nil, err
	}
	return uc.repo.CreateNotificator(ctx, notificator)
}

// UpdateNotificator updates a notificator.
func (uc *NotificatorUsecase) UpdateNotificator(ctx context.Context, notificator *model.Notificator) (*model.Notificator, error) {
	if notificator == nil || notificator.ID == uuid.Nil {
		return nil, ErrNotificatorInvalidArgument
	}
	if err := validateNotificator(notificator); err != nil {
		return nil, err
	}
	return uc.repo.UpdateNotificator(ctx, notificator)
}

// DeleteNotificator soft-deletes a notificator.
func (uc *NotificatorUsecase) DeleteNotificator(ctx context.Context, id uuid.UUID) error {
	if id == uuid.Nil {
		return ErrNotificatorInvalidArgument
	}
	return uc.repo.DeleteNotificator(ctx, id)
}

func validateNotificator(notificator *model.Notificator) error {
	if notificator == nil || notificator.Name == "" {
		return ErrNotificatorInvalidArgument
	}
	return nil
}

// HealthUsecase handles health check operations.
type HealthUsecase struct{}

// NewHealthUsecase creates a new health usecase.
func NewHealthUsecase() *HealthUsecase {
	return &HealthUsecase{}
}

// Health returns the health status.
func (uc *HealthUsecase) Health(ctx context.Context) (*model.HealthStatus, error) {
	return &model.HealthStatus{
		Status: "healthy",
	}, nil
}

// Readiness returns readiness status.
func (uc *HealthUsecase) Readiness(ctx context.Context) (*model.HealthStatus, error) {
	return &model.HealthStatus{
		Status: "ready",
	}, nil
}

// Liveness returns liveness status.
func (uc *HealthUsecase) Liveness(ctx context.Context) (*model.HealthStatus, error) {
	return &model.HealthStatus{
		Status: "alive",
	}, nil
}
