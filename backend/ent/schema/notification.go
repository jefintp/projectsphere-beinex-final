package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

type Notification struct {
	ent.Schema
}

func (Notification) Mixin() []ent.Mixin {
	return []ent.Mixin{UUIDIDMixin{}, TenantIDMixin{}, TimestampMixin{}}
}

func (Notification) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("recipient_membership_id", uuid.UUID{}),
		field.String("message").NotEmpty(),
		field.Bool("is_read").Default(false),
		field.Enum("event_type").
			Values(
				"SYSTEM",
				"TASK_ASSIGNED",
				"TASK_REASSIGNED",
				"TASK_STATUS_CHANGED",
				"TASK_COMMENTED",
				"PROJECT_MEMBER_ADDED",
			).
			Default("SYSTEM"),
		field.UUID("task_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("project_id", uuid.UUID{}).Optional().Nillable(),
	}
}

func (Notification) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("tenant", Tenant.Type).Ref("notifications").Field("tenant_id").Unique().Required(),
		edge.From("recipient", Membership.Type).Ref("notifications").Field("recipient_membership_id").Unique().Required(),
		edge.From("task", Task.Type).Ref("notifications").Field("task_id").Unique(),
		edge.From("project", Project.Type).Ref("notifications").Field("project_id").Unique(),
	}
}

func (Notification) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "recipient_membership_id", "is_read", "created_at"),
	}
}
