package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type Tenant struct {
	ent.Schema
}

func (Tenant) Mixin() []ent.Mixin {
	return []ent.Mixin{UUIDIDMixin{}, TimestampMixin{}}
}

func (Tenant) Fields() []ent.Field {
	return []ent.Field{
		field.String("slug").NotEmpty().MaxLen(80),
		field.String("name").NotEmpty().MaxLen(200),
		field.String("contact_name").MaxLen(200).Default(""),
		field.String("contact_email").MaxLen(320).Default(""),
		field.String("contact_phone").MaxLen(40).Default(""),
		field.Enum("status").Values("ACTIVE", "INACTIVE").Default("ACTIVE"),
	}
}

func (Tenant) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("roles", Role.Type),
		edge.To("memberships", Membership.Type),
		edge.To("projects", Project.Type),
		edge.To("project_members", ProjectMember.Type),
		edge.To("tasks", Task.Type),
		edge.To("comments", Comment.Type),
		edge.To("attachments", Attachment.Type),
		edge.To("notifications", Notification.Type),
		edge.To("audit_logs", AuditLog.Type),
		edge.To("role_permissions", RolePermission.Type),
	}
}

func (Tenant) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("slug").Unique(),
		index.Fields("status"),
	}
}
