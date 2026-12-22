package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

type Project struct {
	ent.Schema
}

func (Project) Mixin() []ent.Mixin {
	return []ent.Mixin{UUIDIDMixin{}, TenantIDMixin{}, TimestampMixin{}}
}

func (Project) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty().MaxLen(200),
		field.String("description").Optional(),
		field.UUID("created_by_membership_id", uuid.UUID{}).Optional().Nillable(),
		field.Enum("status").
			Values("PLANNED", "ACTIVE", "ON_HOLD", "COMPLETED", "ARCHIVED").
			Default("PLANNED"),
		field.Enum("priority").Values("LOW", "MEDIUM", "HIGH", "URGENT").Default("MEDIUM"),
		field.Time("start_date").Optional().Nillable().SchemaType(map[string]string{dialect.Postgres: "date"}),
		field.Time("end_date").Optional().Nillable().SchemaType(map[string]string{dialect.Postgres: "date"}),
	}
}

func (Project) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("tenant", Tenant.Type).Ref("projects").Field("tenant_id").Unique().Required(),
		edge.From("created_by", Membership.Type).
			Ref("created_projects").
			Field("created_by_membership_id").
			Unique(),
		edge.To("project_members", ProjectMember.Type),
		edge.To("tasks", Task.Type),
		edge.To("notifications", Notification.Type),
	}
}

func (Project) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "id").Unique(),
		index.Fields("tenant_id", "created_by_membership_id"),
		index.Fields("tenant_id", "status", "updated_at"),
		index.Fields("tenant_id", "priority", "updated_at"),
	}
}
