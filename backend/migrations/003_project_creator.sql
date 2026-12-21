ALTER TABLE "projects"
    ADD COLUMN IF NOT EXISTS "created_by_membership_id" UUID NULL;

CREATE INDEX IF NOT EXISTS "project_tenant_id_created_by_membership_id"
    ON "projects" ("tenant_id", "created_by_membership_id");

ALTER TABLE "projects"
    ADD CONSTRAINT "fk_projects_created_by_membership"
    FOREIGN KEY ("created_by_membership_id")
    REFERENCES "memberships" ("id")
    ON DELETE RESTRICT;

ALTER TABLE "projects"
    ADD CONSTRAINT "fk_projects_creator_membership_tenant"
    FOREIGN KEY ("tenant_id", "created_by_membership_id")
    REFERENCES "memberships" ("tenant_id", "id")
    ON DELETE RESTRICT;
