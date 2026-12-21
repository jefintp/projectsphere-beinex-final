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
	}
}

func (Notification) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("tenant", Tenant.Type).Ref("notifications").Field("tenant_id").Unique().Required(),
		edge.From("recipient", Membership.Type).Ref("notifications").Field("recipient_membership_id").Unique().Required(),
	}
}

func (Notification) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "recipient_membership_id", "is_read", "created_at"),
	}
}
