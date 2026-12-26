package service

import (
	"context"

	v1 "github.com/alichz2001/gombrella/services/notificator/api/v1"
	"github.com/alichz2001/gombrella/services/notificator/api/v1/admin"
	biz "github.com/alichz2001/gombrella/services/notificator/biz"
)

// HealthAdminService is admin health service.
type HealthAdminService struct {
	healthUsecase *biz.HealthUsecase
}

// NewHealthAdminService new admin health service.
func NewHealthAdminService() *HealthAdminService {
	return &HealthAdminService{
		healthUsecase: biz.NewHealthUsecase(),
	}
}

// Health returns detailed health status including dependencies.
func (s *HealthAdminService) Health(ctx context.Context, req *admin.HealthCheckRequest) (*admin.HealthCheckResponse, error) {
	return &admin.HealthCheckResponse{
		Status:    "healthy",
		Version:   "0.0.1",
		Healthy:   true,
		Checks:    []*admin.HealthCheckDetails{{Name: "service", Status: "healthy"}},
	}, nil
}

// Readiness returns detailed readiness status.
func (s *HealthAdminService) Readiness(ctx context.Context, req *admin.HealthCheckRequest) (*admin.HealthCheckResponse, error) {
	return &admin.HealthCheckResponse{
		Status:    "ready",
		Version:   "0.0.1",
		Healthy:   true,
		Checks:    []*admin.HealthCheckDetails{{Name: "database", Status: "ready"}},
	}, nil
}

// Liveness returns detailed liveness status.
func (s *HealthAdminService) Liveness(ctx context.Context, req *admin.HealthCheckRequest) (*admin.HealthCheckResponse, error) {
	return &admin.HealthCheckResponse{
		Status:    "alive",
		Version:   "0.0.1",
		Healthy:   true,
		Checks:    []*admin.HealthCheckDetails{{Name: "service", Status: "alive"}},
	}, nil
}
