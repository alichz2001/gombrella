package biz

import (
	"context"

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
}

func NewProfileUsecase(repo ProfileRepo) *ProfileUsecase {
	return &ProfileUsecase{repo: repo}
}

func (uc *ProfileUsecase) GetProfile(ctx context.Context, id uuid.UUID) (*Profile, error) {
	return uc.repo.FindByID(ctx, id)
}
