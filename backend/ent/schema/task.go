package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

type Task struct {
	ent.Schema
}

func (Task) Mixin() []ent.Mixin {
	return []ent.Mixin{UUIDIDMixin{}, TenantIDMixin{}, TimestampMixin{}}
}

func (Task) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("project_id", uuid.UUID{}),
		field.String("title").NotEmpty().MaxLen(250),
		field.String("description").Optional(),
		field.Enum("status").Values("TODO", "IN_PROGRESS", "REVIEW", "COMPLETED", "BLOCKED").Default("TODO"),
		field.Enum("priority").Values("LOW", "MEDIUM", "HIGH", "URGENT").Default("MEDIUM"),
		field.Time("due_date").Optional().Nillable().SchemaType(map[string]string{dialect.Postgres: "date"}),
		field.UUID("assigned_membership_id", uuid.UUID{}).Optional().Nillable(),
		field.UUID("created_by_membership_id", uuid.UUID{}).Optional().Nillable(),
	}
}

func (Task) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("tenant", Tenant.Type).Ref("tasks").Field("tenant_id").Unique().Required(),
		edge.From("project", Project.Type).Ref("tasks").Field("project_id").Unique().Required(),
		edge.From("assignee", Membership.Type).Ref("assigned_tasks").Field("assigned_membership_id").Unique(),
		edge.From("created_by", Membership.Type).Ref("created_tasks").Field("created_by_membership_id").Unique(),
		edge.To("comments", Comment.Type),
		edge.To("attachments", Attachment.Type),
		edge.To("notifications", Notification.Type),
	}
}

func (Task) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "id").Unique(),
		index.Fields("tenant_id", "created_by_membership_id"),
		index.Fields("tenant_id", "project_id", "updated_at"),
		index.Fields("tenant_id", "project_id", "status", "priority"),
		index.Fields("tenant_id", "due_date"),
		index.Fields("tenant_id", "assigned_membership_id", "status"),
	}
}
