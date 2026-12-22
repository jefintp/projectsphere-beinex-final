CREATE TABLE IF NOT EXISTS "auth_sessions" (
    "id" UUID NOT NULL,
    "created_at" TIMESTAMPTZ NOT NULL,
    "user_id" UUID NOT NULL,
    "expires_at" TIMESTAMPTZ NOT NULL,
    "revoked_at" TIMESTAMPTZ NULL,
    PRIMARY KEY ("id"),
    CONSTRAINT "auth_sessions_users_auth_sessions"
        FOREIGN KEY ("user_id") REFERENCES "users" ("id") ON DELETE RESTRICT
);

CREATE INDEX IF NOT EXISTS "authsession_user_id_expires_at"
    ON "auth_sessions" ("user_id", "expires_at");

CREATE INDEX IF NOT EXISTS "authsession_expires_at"
    ON "auth_sessions" ("expires_at");
