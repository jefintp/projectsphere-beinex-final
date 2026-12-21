package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type Permission struct {
	ent.Schema
}

func (Permission) Mixin() []ent.Mixin {
	return []ent.Mixin{UUIDIDMixin{}}
}

func (Permission) Fields() []ent.Field {
	return []ent.Field{
		field.String("code").NotEmpty().MaxLen(100),
		field.String("description").NotEmpty().MaxLen(500),
	}
}

func (Permission) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("role_permissions", RolePermission.Type),
	}
}

func (Permission) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("code").Unique(),
	}
}
