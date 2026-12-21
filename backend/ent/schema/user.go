package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

type User struct {
	ent.Schema
}

func (User) Mixin() []ent.Mixin {
	return []ent.Mixin{UUIDIDMixin{}, TimestampMixin{}}
}

func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty().MaxLen(200),
		field.String("email").NotEmpty().MaxLen(320).Unique(),
		field.String("password_hash").NotEmpty().MaxLen(255).Sensitive(),
		field.Enum("platform_role").Values("SUPER_ADMIN").Optional().Nillable(),
		field.Bool("is_active").Default(true),
	}
}

func (User) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("memberships", Membership.Type),
		edge.To("platform_audit_logs", AuditLog.Type),
		edge.To("auth_sessions", AuthSession.Type),
	}
}

func (User) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("is_active"),
	}
}
