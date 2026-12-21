package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

type RolePermission struct {
	ent.Schema
}

func (RolePermission) Mixin() []ent.Mixin {
	return []ent.Mixin{UUIDIDMixin{}, TenantIDMixin{}, CreatedAtMixin{}}
}

func (RolePermission) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("role_id", uuid.UUID{}),
		field.UUID("permission_id", uuid.UUID{}),
	}
}

func (RolePermission) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("tenant", Tenant.Type).Ref("role_permissions").Field("tenant_id").Unique().Required(),
		edge.From("role", Role.Type).Ref("role_permissions").Field("role_id").Unique().Required(),
		edge.From("permission", Permission.Type).Ref("role_permissions").Field("permission_id").Unique().Required(),
	}
}

func (RolePermission) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "role_id", "permission_id").Unique(),
		index.Fields("tenant_id", "id").Unique(),
		index.Fields("permission_id"),
	}
}
