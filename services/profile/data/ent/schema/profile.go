package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

type Profile struct {
	baseModel
}

func (Profile) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "profile"}}
}

func (Profile) Fields() []ent.Field {
	return []ent.Field{field.String("username")}
}
