package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

type Attachment struct {
	ent.Schema
}

func (Attachment) Mixin() []ent.Mixin {
	return []ent.Mixin{UUIDIDMixin{}, TenantIDMixin{}, CreatedAtMixin{}}
}

func (Attachment) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("task_id", uuid.UUID{}),
		field.UUID("uploaded_by_membership_id", uuid.UUID{}),
		field.String("original_filename").NotEmpty().MaxLen(255),
		field.String("content_type").NotEmpty().MaxLen(150),
		field.Int64("size_bytes").Positive(),
		field.String("storage_path").NotEmpty().MaxLen(2048).Unique(),
	}
}

func (Attachment) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("tenant", Tenant.Type).Ref("attachments").Field("tenant_id").Unique().Required(),
		edge.From("task", Task.Type).Ref("attachments").Field("task_id").Unique().Required(),
		edge.From("uploaded_by", Membership.Type).Ref("attachments").Field("uploaded_by_membership_id").Unique().Required(),
	}
}

func (Attachment) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("tenant_id", "task_id", "created_at"),
		index.Fields("tenant_id", "uploaded_by_membership_id", "created_at"),
	}
}
