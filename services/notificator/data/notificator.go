package data

import (
	"context"

	"entgo.io/ent"
	"github.com/alichz2001/gombrella/services/notificator/data/ent/notificator"
	biz "github.com/alichz2001/gombrella/services/notificator/biz"
	"github.com/alichz2001/gombrella/services/notificator/model"
	"github.com/google/uuid"
)

// NewNotificatorRepo creates a new Notificator repository.
func NewNotificatorRepo(d *Data, provider ent.Tracer) biz.NotificatorRepo {
	return &notificatorRepo{
		data: d,
	}
}

type notificatorRepo struct {
	data *Data
}

// FindByID finds a notificator by ID.
func (r *notificatorRepo) FindByID(ctx context.Context, id uuid.UUID) (*model.Notificator, error) {
	notificator, err := r.data.db.Notificator.Get(ctx, id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, biz.ErrNotificatorNotFound
		}
		return nil, biz.ErrNotificatorInternal
	}
	return toBiz(notificator)
}

// ListNotificators lists all notificators with optional filters.
func (r *notificatorRepo) ListNotificators(ctx context.Context, opts ...biz.ListOption) ([]*model.Notificator, error) {
	options := &biz.ListOptions{}
	for _, opt := range opts {
		opt(options)
	}

	query := r.data.db.Notificator.Query()

	if options.Filter != nil {
		filter, err := r.buildFilter(options.Filter)
		if err != nil {
			return nil, biz.ErrNotificatorInternal
		}
		query = query.Where(filter)
	}

	if options.OrderBy != nil {
		orderBy, err := r.buildOrderBy(options.OrderBy)
		if err != nil {
			return nil, biz.ErrNotificatorInternal
		}
		query = query.Order(orderBy...)
	}

	notificators, err := query.All(ctx)
	if err != nil {
		return nil, biz.ErrNotificatorInternal
	}

	result := make([]*model.Notificator, 0, len(notificators))
	for _, n := range notificators {
		result = append(result, toBiz(n))
	}
	return result, nil
}

// CreateNotificator creates a new notificator.
func (r *notificatorRepo) CreateNotificator(ctx context.Context, notificator *model.Notificator) (*model.Notificator, error) {
	po := newNotificator(notificator)
	po, err := r.data.db.Notificator.Create().
		SetName(po.Name).
		SetChannel(po.Channel).
		SetTemplate(po.Template).
		SetSubject(po.Subject).
		SetStatus(po.Status).
		Save(ctx)
	if err != nil {
		return nil, biz.ErrNotificatorInternal
	}
	return toBiz(po)
}

// UpdateNotificator updates an existing notificator.
func (r *notificatorRepo) UpdateNotificator(ctx context.Context, notificator *model.Notificator) (*model.Notificator, error) {
	po, err := r.data.db.Notificator.UpdateOneID(notificator.ID.String()).
		SetName(notificator.Name).
		SetChannel(notificator.Channel).
		SetTemplate(notificator.Template).
		SetSubject(notificator.Subject).
		SetStatus(notificator.Status).
		Save(ctx)
	if err != nil {
		return nil, biz.ErrNotificatorInternal
	}
	return toBiz(po)
}

// DeleteNotificator soft-deletes a notificator.
func (r *notificatorRepo) DeleteNotificator(ctx context.Context, id uuid.UUID) error {
	_, err := r.data.db.Notificator.DeleteOneID(id.String()).Exec(ctx)
	if err != nil {
		return biz.ErrNotificatorInternal
	}
	return nil
}

// toBiz converts a PO to a DO.
func toBiz(po *notificator.Notificator) *model.Notificator {
	return &model.Notificator{
		ID:        po.ID,
		Name:      po.Name,
		Channel:   po.Channel,
		Template:  po.Template,
		Subject:   po.Subject,
		Status:    model.NotificatorStatus(po.Status),
		CreatedAt: po.CreatedAt,
		UpdatedAt: po.UpdatedAt,
	}
}

// newNotificator converts a DO to a PO.
func newNotificator(do *model.Notificator) *notificator.Notificator {
	return &notificator.Notificator{
		ID:        do.ID,
		Name:      do.Name,
		Channel:   do.Channel,
		Template:  do.Template,
		Subject:   do.Subject,
		Status:    ent.String(string(do.Status)),
		CreatedAt: do.CreatedAt,
		UpdatedAt: do.UpdatedAt,
	}
}
