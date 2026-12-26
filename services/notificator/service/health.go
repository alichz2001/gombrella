package service

import (
	"context"

	v1 "github.com/alichz2001/gombrella/services/notificator/api/v1"
	biz "github.com/alichz2001/gombrella/services/notificator/biz"
	"github.com/alichz2001/gombrella/services/notificator/model"
)

// HealthService is a health service.
type HealthService struct{}

// NewHealthService new a health service.
func NewHealthService() *HealthService {
	return &HealthService{}
}

// Health returns the health status.
func (s *HealthService) Health(ctx context.Context, req *v1.HealthCheckRequest) (*model.HealthStatus, error) {
	return biz.NewHealthUsecase().Health(ctx)
}

// Readiness returns readiness status.
func (s *HealthService) Readiness(ctx context.Context, req *v1.HealthCheckRequest) (*model.HealthStatus, error) {
	return biz.NewHealthUsecase().Readiness(ctx)
}

// Liveness returns liveness status.
func (s *HealthService) Liveness(ctx context.Context, req *v1.HealthCheckRequest) (*model.HealthStatus, error) {
	return biz.NewHealthUsecase().Liveness(ctx)
}
