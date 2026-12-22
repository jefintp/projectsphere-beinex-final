ALTER TABLE "projects"
	ADD COLUMN IF NOT EXISTS "priority" character varying NOT NULL DEFAULT 'MEDIUM';

CREATE INDEX IF NOT EXISTS "project_tenant_id_priority_updated_at"
	ON "projects" ("tenant_id", "priority", "updated_at");
