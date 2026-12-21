package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

type ProjectMember struct {
	ent.Schema
}

func (ProjectMember) Mixin() []ent.Mixin {
	return []ent.Mixin{UUIDIDMixin{}, TenantIDMixin{}, TimestampMixin{}}
}

func (ProjectMember) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("project_id", uuid.UUID{}),
		field.UUID("membership_id", uuid.UUID{}),
		field.Enum("status").Values("ACTIVE", "INACTIVE").Default("ACTIVE"),
		field.Time("joined_at").
			Default(time.Now).
			SchemaType(map[string]string{dialect.Postgres: "timestamptz"}),
	}
}

func (ProjectMember) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("tenant", Tenant.Type).Ref("project_members").Field("tenant_id").Unique().Required(),
		edge.From("project", Project.Type).Ref("project_members").Field("project_id").Unique().Required(),
		edge.From("membership", Membership.Type).Ref("project_members").Field("membership_id").Unique().Required(),
	}
}

func (ProjectMember) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "project_id", "membership_id").Unique(),
		index.Fields("tenant_id", "project_id", "id").Unique(),
		index.Fields("tenant_id", "membership_id", "status"),
	}
}
