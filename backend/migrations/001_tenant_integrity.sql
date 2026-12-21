-- Apply after Ent has created the base tables, indexes, and single-column foreign keys.
-- These composite constraints prevent tenant-owned rows from linking across tenants.

ALTER TABLE "memberships"
    ADD CONSTRAINT "fk_memberships_tenant_role"
    FOREIGN KEY ("tenant_id", "role_id")
    REFERENCES "roles" ("tenant_id", "id")
    ON DELETE RESTRICT;

ALTER TABLE "role_permissions"
    ADD CONSTRAINT "fk_role_permissions_tenant_role"
    FOREIGN KEY ("tenant_id", "role_id")
    REFERENCES "roles" ("tenant_id", "id")
    ON DELETE RESTRICT;

ALTER TABLE "project_members"
    ADD CONSTRAINT "fk_project_members_project_tenant"
    FOREIGN KEY ("tenant_id", "project_id")
    REFERENCES "projects" ("tenant_id", "id")
    ON DELETE RESTRICT;

ALTER TABLE "project_members"
    ADD CONSTRAINT "fk_project_members_membership_tenant"
    FOREIGN KEY ("tenant_id", "membership_id")
    REFERENCES "memberships" ("tenant_id", "id")
    ON DELETE RESTRICT;

ALTER TABLE "tasks"
    ADD CONSTRAINT "fk_tasks_project_tenant"
    FOREIGN KEY ("tenant_id", "project_id")
    REFERENCES "projects" ("tenant_id", "id")
    ON DELETE RESTRICT;

ALTER TABLE "tasks"
    ADD CONSTRAINT "fk_tasks_assignee_project_member"
    FOREIGN KEY ("tenant_id", "project_id", "assigned_membership_id")
    REFERENCES "project_members" ("tenant_id", "project_id", "membership_id")
    ON DELETE RESTRICT;

ALTER TABLE "comments"
    ADD CONSTRAINT "fk_comments_task_tenant"
    FOREIGN KEY ("tenant_id", "task_id")
    REFERENCES "tasks" ("tenant_id", "id")
    ON DELETE RESTRICT;

ALTER TABLE "comments"
    ADD CONSTRAINT "fk_comments_author_tenant"
    FOREIGN KEY ("tenant_id", "author_membership_id")
    REFERENCES "memberships" ("tenant_id", "id")
    ON DELETE RESTRICT;

ALTER TABLE "attachments"
    ADD CONSTRAINT "fk_attachments_task_tenant"
    FOREIGN KEY ("tenant_id", "task_id")
    REFERENCES "tasks" ("tenant_id", "id")
    ON DELETE RESTRICT;

ALTER TABLE "attachments"
    ADD CONSTRAINT "fk_attachments_uploader_tenant"
    FOREIGN KEY ("tenant_id", "uploaded_by_membership_id")
    REFERENCES "memberships" ("tenant_id", "id")
    ON DELETE RESTRICT;

ALTER TABLE "notifications"
    ADD CONSTRAINT "fk_notifications_recipient_tenant"
    FOREIGN KEY ("tenant_id", "recipient_membership_id")
    REFERENCES "memberships" ("tenant_id", "id")
    ON DELETE RESTRICT;

ALTER TABLE "audit_logs"
    ADD CONSTRAINT "fk_audit_logs_actor_membership_tenant"
    FOREIGN KEY ("tenant_id", "actor_membership_id")
    REFERENCES "memberships" ("tenant_id", "id")
    ON DELETE RESTRICT;

ALTER TABLE "users"
    ADD CONSTRAINT "ck_users_email_normalized"
    CHECK ("email" = lower(btrim("email")));

ALTER TABLE "projects"
    ADD CONSTRAINT "ck_projects_date_order"
    CHECK ("start_date" IS NULL OR "end_date" IS NULL OR "end_date" >= "start_date");

ALTER TABLE "attachments"
    ADD CONSTRAINT "ck_attachments_positive_size"
    CHECK ("size_bytes" > 0);

ALTER TABLE "audit_logs"
    ADD CONSTRAINT "ck_audit_logs_actor_scope"
    CHECK (
        ("tenant_id" IS NOT NULL AND "actor_membership_id" IS NOT NULL AND "actor_user_id" IS NULL)
        OR
        ("tenant_id" IS NULL AND "actor_membership_id" IS NULL AND "actor_user_id" IS NOT NULL)
    );