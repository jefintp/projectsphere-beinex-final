package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

type AuditLog struct {
	ent.Schema
}

func (AuditLog) Mixin() []ent.Mixin {
	return []ent.Mixin{UUIDIDMixin{}, CreatedAtMixin{}}
}

func (AuditLog) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("tenant_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("actor_membership_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("actor_user_id", uuid.UUID{}).Optional().Nillable(),
		field.String("action").NotEmpty().MaxLen(100),
		field.Enum("entity_type").
			Values("TENANT", "USER", "ROLE", "PERMISSION", "PROJECT", "PROJECT_MEMBER", "TASK", "COMMENT", "ATTACHMENT", "NOTIFICATION", "MEMBERSHIP", "ROLE_PERMISSION"),
		field.UUID("entity_id", uuid.UUID{}),
	}
}

func (AuditLog) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("tenant", Tenant.Type).Ref("audit_logs").Field("tenant_id").Unique(),
		edge.From("actor_membership", Membership.Type).Ref("audit_logs").Field("actor_membership_id").Unique(),
		edge.From("actor_user", User.Type).Ref("platform_audit_logs").Field("actor_user_id").Unique(),
	}
}

func (AuditLog) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "created_at"),
		index.Fields("actor_membership_id", "created_at"),
		index.Fields("actor_user_id", "created_at"),
		index.Fields("entity_type", "entity_id", "created_at"),
	}
}
