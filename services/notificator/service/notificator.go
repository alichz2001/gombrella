package service

import (
	"context"
	"errors"
	"time"

	v1 "github.com/alichz2001/gombrella/services/notificator/api/v1"
	biz "github.com/alichz2001/gombrella/services/notificator/biz"
	"github.com/alichz2001/gombrella/services/notificator/model"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// NotificatorService is a notificator service.
type NotificatorService struct {
	v1.UnimplementedNotificatorServiceServer
	uc *biz.NotificatorUsecase
}

// NewNotificatorService new a notificator service.
func NewNotificatorService(uc *biz.NotificatorUsecase) *NotificatorService {
	return &NotificatorService{uc: uc}
}

// CreateNotificator creates a notificator.
func (s *NotificatorService) CreateNotificator(ctx context.Context, req *v1.CreateNotificatorRequest) (*v1.Notificator, error) {
	notificator := &model.Notificator{
		ID:        uuid.New(),
		Name:      req.GetNotificator().GetName(),
		Channel:   req.GetNotificator().GetChannel(),
		Template:  req.GetNotificator().GetTemplate(),
		Subject:   req.GetNotificator().GetSubject(),
		Status:    model.NotificatorStatus(req.GetNotificator().GetStatus()),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	notificator, err := s.uc.CreateNotificator(ctx, notificator)
	if err != nil {
		return nil, err
	}
	return &v1.Notificator{
		Id:        notificator.ID.String(),
		Name:      notificator.Name,
		Channel:   notificator.Channel,
		Template:  notificator.Template,
		Subject:   notificator.Subject,
		Status:    int32(notificator.Status),
		CreatedAt: timestamppb.New(notificator.CreatedAt),
		UpdatedAt: timestamppb.New(notificator.UpdatedAt),
	}, nil
}

// GetNotificator returns a notificator by ID.
func (s *NotificatorService) GetNotificator(ctx context.Context, req *v1.GetNotificatorRequest) (*v1.Notificator, error) {
	id, err := parseNotificatorID(req.GetId())
	if err != nil {
		return nil, err
	}
	notificator, err := s.uc.GetNotificator(ctx, id)
	if err != nil {
		return nil, err
	}
	return convertNotificatorReply(notificator), nil
}

// ListNotificators lists notificators.
func (s *NotificatorService) ListNotificators(ctx context.Context, req *v1.ListNotificatorsRequest) (*v1.NotificatorSet, error) {
	todos, err := s.uc.ListNotificators(ctx)
	if err != nil {
		return nil, err
	}
	set := &v1.NotificatorSet{
		Notificators: make([]*v1.Notificator, 0, len(todos)),
	}
	for _, notificator := range todos {
		set.Notificators = append(set.Notificators, convertNotificatorReply(notificator))
	}
	return set, nil
}

// UpdateNotificator updates a notificator.
func (s *NotificatorService) UpdateNotificator(ctx context.Context, req *v1.UpdateNotificatorRequest) (*v1.Notificator, error) {
	if req.GetNotificator().GetId() == "" {
		return nil, errors.New("notificator: invalid argument")
	}
	notificator, err := s.uc.UpdateNotificator(ctx, convertNotificator(req.GetNotificator()))
	if err != nil {
		return nil, err
	}
	return convertNotificatorReply(notificator), nil
}

// DeleteNotificator soft-deletes a notificator.
func (s *NotificatorService) DeleteNotificator(ctx context.Context, req *v1.DeleteNotificatorRequest) (*v1.DeleteNotificatorResponse, error) {
	id, err := parseNotificatorID(req.GetId())
	if err != nil {
		return nil, err
	}
	if err := s.uc.DeleteNotificator(ctx, id); err != nil {
		return nil, err
	}
	return &v1.DeleteNotificatorResponse{}, nil
}

// parseNotificatorID validates an incoming notificator id at the service boundary.
func parseNotificatorID(id string) (uuid.UUID, error) {
	parsed, err := uuid.Parse(id)
	if err != nil {
		return uuid.Nil, errors.New("notificator: invalid id")
	}
	return parsed, nil
}

// convertNotificator parses an incoming proto into a DO.
func convertNotificator(in *v1.Notificator) *model.Notificator {
	if in == nil {
		return nil
	}
	id, _ := uuid.Parse(in.GetId())
	return &model.Notificator{
		ID:        id,
		Name:      in.GetName(),
		Channel:   in.GetChannel(),
		Template:  in.GetTemplate(),
		Subject:   in.GetSubject(),
		Status:    model.NotificatorStatus(in.GetStatus()),
	}
}

// convertNotificatorReply converts a DO to a DTO for response.
func convertNotificatorReply(in *model.Notificator) *v1.Notificator {
	if in == nil {
		return nil
	}
	return &v1.Notificator{
		Id:        in.ID.String(),
		Name:      in.Name,
		Channel:   in.Channel,
		Template:  in.Template,
		Subject:   in.Subject,
		Status:    int32(in.Status),
		CreatedAt: timestamppb.New(in.CreatedAt),
		UpdatedAt: timestamppb.New(in.UpdatedAt),
	}
}
