package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type Role struct {
	ent.Schema
}

func (Role) Mixin() []ent.Mixin {
	return []ent.Mixin{UUIDIDMixin{}, TenantIDMixin{}, TimestampMixin{}}
}

func (Role) Fields() []ent.Field {
	return []ent.Field{
		field.String("code").NotEmpty().MaxLen(60),
		field.String("name").NotEmpty().MaxLen(100),
		field.Bool("is_system").Default(false),
	}
}

func (Role) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("tenant", Tenant.Type).Ref("roles").Field("tenant_id").Unique().Required(),
		edge.To("memberships", Membership.Type),
		edge.To("role_permissions", RolePermission.Type),
	}
}

func (Role) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "code").Unique(),
		index.Fields("tenant_id", "id").Unique(),
		index.Fields("tenant_id", "name"),
	}
}
