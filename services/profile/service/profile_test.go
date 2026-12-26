package service

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/alichz2001/gombrella/services/profile/api"
	v1 "github.com/alichz2001/gombrella/services/profile/api/v1"
	"github.com/alichz2001/gombrella/services/profile/api/v1/admin"
	"github.com/alichz2001/gombrella/services/profile/biz"
	profileerrors "github.com/alichz2001/gombrella/services/profile/errors"
	"github.com/google/uuid"
)

var (
	_ v1.ProfileServiceServer         = (*ProfileService)(nil)
	_ admin.ProfileAdminServiceServer = (*ProfileAdminService)(nil)
)

type profileRepoFunc func(context.Context, uuid.UUID) (*biz.Profile, error)

func (f profileRepoFunc) FindByID(ctx context.Context, id uuid.UUID) (*biz.Profile, error) {
	return f(ctx, id)
}

func TestGetProfile(t *testing.T) {
	id := uuid.New()
	repo := profileRepoFunc(func(_ context.Context, got uuid.UUID) (*biz.Profile, error) {
		if got != id {
			return nil, profileerrors.ErrProfileNotFound
		}
		return &biz.Profile{ID: id, Username: "alice"}, nil
	})
	public := NewProfileService(biz.NewProfileUsecase(repo, slog.New(slog.DiscardHandler)))
	adminService := NewProfileAdminService(public)
	for name, get := range map[string]func(context.Context, *v1.GetProfileRequest) (*api.Profile, error){
		"public": public.GetProfile,
		"admin":  adminService.GetProfile,
	} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			got, err := get(ctx, &v1.GetProfileRequest{Id: id.String()})
			if err != nil || got.GetId() != id.String() || got.GetUsername() != "alice" {
				t.Fatalf("GetProfile = %v, %v", got, err)
			}
			if _, err := get(ctx, &v1.GetProfileRequest{Id: "invalid"}); !errors.Is(err, profileerrors.ErrProfileInvalidArgument) {
				t.Fatalf("invalid ID: got %v, want ErrProfileInvalidArgument", err)
			}
			if _, err := get(ctx, &v1.GetProfileRequest{Id: uuid.NewString()}); !errors.Is(err, profileerrors.ErrProfileNotFound) {
				t.Fatalf("missing profile: got %v, want ErrProfileNotFound", err)
			}
		})
	}
}
