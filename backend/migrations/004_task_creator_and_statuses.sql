ALTER TABLE "tasks"
    ADD COLUMN IF NOT EXISTS "created_by_membership_id" UUID NULL;

CREATE INDEX IF NOT EXISTS "task_tenant_id_created_by_membership_id"
    ON "tasks" ("tenant_id", "created_by_membership_id");

CREATE INDEX IF NOT EXISTS "task_tenant_id_project_id_updated_at"
    ON "tasks" ("tenant_id", "project_id", "updated_at");

ALTER TABLE "tasks"
    ADD CONSTRAINT "fk_tasks_created_by_membership"
    FOREIGN KEY ("created_by_membership_id")
    REFERENCES "memberships" ("id")
    ON DELETE RESTRICT;

ALTER TABLE "tasks"
    ADD CONSTRAINT "fk_tasks_creator_membership_tenant"
    FOREIGN KEY ("tenant_id", "created_by_membership_id")
    REFERENCES "memberships" ("tenant_id", "id")
    ON DELETE RESTRICT;

UPDATE "tasks"
SET "status" = 'COMPLETED'
WHERE "status" = 'DONE';
