package service

import (
	"context"

	"github.com/alichz2001/gombrella/services/profile/api"
	v1 "github.com/alichz2001/gombrella/services/profile/api/v1"
	"github.com/alichz2001/gombrella/services/profile/api/v1/admin"
	"github.com/alichz2001/gombrella/services/profile/biz"
	profileerrors "github.com/alichz2001/gombrella/services/profile/errors"
	"github.com/google/uuid"
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	NewProfileService,
	NewProfileAdminService,
	wire.Bind(new(v1.ProfileServiceServer), new(*ProfileService)),
)

type ProfileService struct {
	v1.UnimplementedProfileServiceServer
	uc *biz.ProfileUsecase
}

func NewProfileService(uc *biz.ProfileUsecase) *ProfileService {
	return &ProfileService{uc: uc}
}

func (s *ProfileService) GetProfile(ctx context.Context, req *v1.GetProfileRequest) (*api.Profile, error) {
	id, err := uuid.Parse(req.GetId())
	if err != nil || id == uuid.Nil {
		return nil, profileerrors.ErrProfileInvalidArgument
	}
	profile, err := s.uc.GetProfile(ctx, id)
	if err != nil {
		return nil, err
	}
	return &api.Profile{Id: profile.ID.String(), Username: profile.Username}, nil
}

type ProfileAdminService struct {
	admin.UnimplementedProfileAdminServiceServer
	profile *ProfileService
}

func NewProfileAdminService(profile *ProfileService) *ProfileAdminService {
	return &ProfileAdminService{profile: profile}
}

func (s *ProfileAdminService) GetProfile(ctx context.Context, req *v1.GetProfileRequest) (*api.Profile, error) {
	return s.profile.GetProfile(ctx, req)
}
