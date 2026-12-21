package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

type Membership struct {
	ent.Schema
}

func (Membership) Mixin() []ent.Mixin {
	return []ent.Mixin{UUIDIDMixin{}, TenantIDMixin{}, TimestampMixin{}}
}

func (Membership) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("user_id", uuid.UUID{}),
		field.UUID("role_id", uuid.UUID{}),
		field.Enum("status").Values("ACTIVE", "INACTIVE").Default("ACTIVE"),
		field.Time("joined_at").
			Default(time.Now).
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
	}
}

func (Membership) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("tenant", Tenant.Type).Ref("memberships").Field("tenant_id").Unique().Required(),
		edge.From("user", User.Type).Ref("memberships").Field("user_id").Unique().Required(),
		edge.From("role", Role.Type).Ref("memberships").Field("role_id").Unique().Required(),
		edge.To("project_members", ProjectMember.Type),
		edge.To("created_projects", Project.Type).Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("assigned_tasks", Task.Type),
		edge.To("created_tasks", Task.Type).Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("comments", Comment.Type),
		edge.To("attachments", Attachment.Type),
		edge.To("notifications", Notification.Type),
		edge.To("audit_logs", AuditLog.Type),
	}
}

func (Membership) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "user_id").Unique(),
		index.Fields("tenant_id", "id").Unique(),
		index.Fields("tenant_id", "role_id"),
		index.Fields("user_id", "status"),
	}
}
