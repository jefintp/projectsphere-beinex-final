ALTER TABLE "notifications"
    ADD COLUMN IF NOT EXISTS "event_type" VARCHAR NOT NULL DEFAULT 'SYSTEM';

ALTER TABLE "notifications"
    ADD COLUMN IF NOT EXISTS "task_id" UUID;

ALTER TABLE "notifications"
    ADD COLUMN IF NOT EXISTS "project_id" UUID;

ALTER TABLE "notifications"
    DROP CONSTRAINT IF EXISTS "notifications_tasks_notifications";

ALTER TABLE "notifications"
    ADD CONSTRAINT "notifications_tasks_notifications"
    FOREIGN KEY ("task_id")
    REFERENCES "tasks" ("id")
    ON DELETE CASCADE;

ALTER TABLE "notifications"
    DROP CONSTRAINT IF EXISTS "notifications_projects_notifications";

ALTER TABLE "notifications"
    ADD CONSTRAINT "notifications_projects_notifications"
    FOREIGN KEY ("project_id")
    REFERENCES "projects" ("id")
    ON DELETE CASCADE;

ALTER TABLE "notifications"
    ADD CONSTRAINT "fk_notifications_task_tenant"
    FOREIGN KEY ("tenant_id", "task_id")
    REFERENCES "tasks" ("tenant_id", "id")
    ON DELETE CASCADE;

ALTER TABLE "notifications"
    ADD CONSTRAINT "fk_notifications_project_tenant"
    FOREIGN KEY ("tenant_id", "project_id")
    REFERENCES "projects" ("tenant_id", "id")
    ON DELETE CASCADE;

ALTER TABLE "notifications"
    ADD CONSTRAINT "ck_notifications_event_type"
    CHECK ("event_type" IN (
        'SYSTEM',
        'TASK_ASSIGNED',
        'TASK_REASSIGNED',
        'TASK_STATUS_CHANGED',
        'TASK_COMMENTED',
        'PROJECT_MEMBER_ADDED'
    ));

ALTER TABLE "notifications"
    ADD CONSTRAINT "ck_notifications_event_resource"
    CHECK (
        ("event_type" = 'SYSTEM' AND "task_id" IS NULL AND "project_id" IS NULL)
        OR
        ("event_type" IN ('TASK_ASSIGNED', 'TASK_REASSIGNED', 'TASK_STATUS_CHANGED', 'TASK_COMMENTED')
            AND "task_id" IS NOT NULL AND "project_id" IS NULL)
        OR
        ("event_type" = 'PROJECT_MEMBER_ADDED' AND "task_id" IS NULL AND "project_id" IS NOT NULL)
    );
