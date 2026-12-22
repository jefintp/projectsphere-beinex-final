ALTER TABLE "tenants"
    ADD COLUMN IF NOT EXISTS "contact_name" character varying(200) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS "contact_email" character varying(320) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS "contact_phone" character varying(40) NOT NULL DEFAULT '';

ALTER TABLE "tenants"
    DROP CONSTRAINT IF EXISTS "ck_tenants_contact_email_normalized";

ALTER TABLE "tenants"
    ADD CONSTRAINT "ck_tenants_contact_email_normalized"
    CHECK ("contact_email" = lower(btrim("contact_email")));
