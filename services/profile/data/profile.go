package data

import (
	"context"

	"github.com/alichz2001/gombrella/services/profile/biz"
	"github.com/alichz2001/gombrella/services/profile/data/ent"
	profileerrors "github.com/alichz2001/gombrella/services/profile/errors"
	"github.com/google/uuid"
	"go.opentelemetry.io/otel/trace"
)

type profileRepo struct {
	data *Data
}

func NewProfileRepo(data *Data, provider trace.TracerProvider) biz.ProfileRepo {
	return NewProfileRepoWithTracing(&profileRepo{data: data}, provider.Tracer("github.com/alichz2001/gombrella/services/profile/data"))
}

func (r *profileRepo) FindByID(ctx context.Context, id uuid.UUID) (*biz.Profile, error) {
	po, err := r.data.db.Profile.Get(ctx, id)
	if ent.IsNotFound(err) {
		return nil, profileerrors.ErrProfileNotFound
	}
	if err != nil {
		return nil, err
	}
	return toBiz(po), nil
}

func toBiz(po *ent.Profile) *biz.Profile {
	return &biz.Profile{ID: po.ID, Username: po.Username}
}
