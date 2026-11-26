package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/mixin"

	"github.com/alichz2001/gombrella/internal/ent_schema"
)

const postgresSchema = "profile"

type baseModel struct {
	ent_schema.BaseModel
}

func (b baseModel) Mixin() []ent.Mixin {
	return append(b.BaseModel.Mixin(), namespaceMixin{})
}

// Use a mixin so per-model table annotations retain the inherited namespace.
type namespaceMixin struct {
	mixin.Schema
}

func (namespaceMixin) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Schema(postgresSchema)}
}
