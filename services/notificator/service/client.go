package service

import (
	"context"

	v1 "github.com/alichz2001/gombrella/services/notificator/api/v1"
	client "github.com/alichz2001/gombrella/services/notificator/api/v1/client"
	biz "github.com/alichz2001/gombrella/services/notificator/biz"
)

// HealthClientService is client health service.
type HealthClientService struct {
	healthUsecase *biz.HealthUsecase
}

// NewHealthClientService new client health service.
func NewHealthClientService() *HealthClientService {
	return &HealthClientService{
		healthUsecase: biz.NewHealthUsecase(),
	}
}

// Health returns the health status.
func (s *HealthClientService) Health(ctx context.Context, req *client.HealthCheckRequest) (*client.HealthCheckResponse, error) {
	return s.healthUsecase.Health(ctx)
}

// Readiness returns readiness status.
func (s *HealthClientService) Readiness(ctx context.Context, req *client.HealthCheckRequest) (*client.HealthCheckResponse, error) {
	return s.healthUsecase.Readiness(ctx)
}

// Liveness returns liveness status.
func (s *HealthClientService) Liveness(ctx context.Context, req *client.HealthCheckRequest) (*client.HealthCheckResponse, error) {
	return s.healthUsecase.Liveness(ctx)
}
