package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"projectsphere/backend/ent"
	"projectsphere/backend/ent/migrate"
	"projectsphere/backend/internal/config"
	"projectsphere/backend/migrations"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const entSchemaVersion = "000_ent_schema"

var requiredConstraints = []string{
	"fk_memberships_tenant_role",
	"fk_role_permissions_tenant_role",
	"fk_project_members_project_tenant",
	"fk_project_members_membership_tenant",
	"fk_projects_creator_membership_tenant",
	"fk_tasks_project_tenant",
	"fk_tasks_creator_membership_tenant",
	"fk_tasks_assignee_project_member",
	"fk_comments_task_tenant",
	"fk_comments_author_tenant",
	"fk_attachments_task_tenant",
	"fk_attachments_uploader_tenant",
	"fk_notifications_recipient_tenant",
	"fk_notifications_task_tenant",
	"fk_notifications_project_tenant",
	"fk_audit_logs_actor_membership_tenant",
	"ck_users_email_normalized",
	"ck_tenants_contact_email_normalized",
	"ck_comments_content",
	"ck_projects_date_order",
	"ck_attachments_positive_size",
	"ck_notifications_event_type",
	"ck_notifications_event_resource",
	"ck_audit_logs_actor_scope",
}

type Database struct {
	Client *ent.Client
	sqlDB  *sql.DB
}

func Connect(ctx context.Context, cfg config.DatabaseConfig) (*Database, error) {
	sqlDB, err := sql.Open("pgx", cfg.DataSourceName())
	if err != nil {
		return nil, fmt.Errorf("open PostgreSQL connection pool: %w", err)
	}
	sqlDB.SetMaxOpenConns(cfg.MaxOpenConnections)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConnections)
	sqlDB.SetConnMaxLifetime(cfg.ConnectionLifetime)

	pingCtx, cancel := context.WithTimeout(ctx, cfg.ConnectTimeout)
	defer cancel()
	if err := sqlDB.PingContext(pingCtx); err != nil {
		if closeErr := sqlDB.Close(); closeErr != nil {
			return nil, errors.Join(
				fmt.Errorf("connect to PostgreSQL: %w", err),
				fmt.Errorf("close failed PostgreSQL pool: %w", closeErr),
			)
		}
		return nil, fmt.Errorf("connect to PostgreSQL: %w", err)
	}

	driver := entsql.OpenDB(dialect.Postgres, sqlDB)
	return &Database{
		Client: ent.NewClient(ent.Driver(driver)),
		sqlDB:  sqlDB,
	}, nil
}

func (d *Database) Close() error {
	if err := d.Client.Close(); err != nil {
		return fmt.Errorf("close Ent PostgreSQL client: %w", err)
	}
	return nil
}

func (d *Database) Ping(ctx context.Context) error {
	if err := d.sqlDB.PingContext(ctx); err != nil {
		return fmt.Errorf("ping PostgreSQL: %w", err)
	}
	return nil
}

func (d *Database) Migrate(ctx context.Context) error {
	if _, err := d.sqlDB.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS "schema_migrations" (
			"version" VARCHAR(255) PRIMARY KEY,
			"applied_at" TIMESTAMPTZ NOT NULL DEFAULT now()
		)
	`); err != nil {
		return fmt.Errorf("create schema migration ledger: %w", err)
	}

	applied, err := d.migrationApplied(ctx, entSchemaVersion)
	if err != nil {
		return err
	}
	if !applied {
		if err := d.Client.Schema.Create(ctx); err != nil {
			return fmt.Errorf("apply Ent schema migration: %w", err)
		}
		if err := d.recordMigration(ctx, entSchemaVersion); err != nil {
			return err
		}
	}

	for _, version := range []string{
		"001_tenant_integrity",
		"002_auth_sessions",
		"003_project_creator",
		"004_task_creator_and_statuses",
		"005_comment_content_validation",
		"006_notification_event_resources",
		"007_tenant_contact",
		"008_project_priority",
	} {
		script, err := migrations.Files.ReadFile(version + ".sql")
		if err != nil {
			return fmt.Errorf("read migration %s: %w", version, err)
		}
		if err := d.applySQLMigration(ctx, version, string(script)); err != nil {
			return err
		}
	}
	return d.Verify(ctx)
}

func (d *Database) migrationApplied(ctx context.Context, version string) (bool, error) {
	var applied bool
	if err := d.sqlDB.QueryRowContext(
		ctx,
		`SELECT EXISTS (SELECT 1 FROM "schema_migrations" WHERE "version" = $1)`,
		version,
	).Scan(&applied); err != nil {
		return false, fmt.Errorf("check migration %s: %w", version, err)
	}
	return applied, nil
}

func (d *Database) recordMigration(ctx context.Context, version string) error {
	if _, err := d.sqlDB.ExecContext(
		ctx,
		`INSERT INTO "schema_migrations" ("version") VALUES ($1)`,
		version,
	); err != nil {
		return fmt.Errorf("record migration %s: %w", version, err)
	}
	return nil
}

func (d *Database) applySQLMigration(ctx context.Context, version, script string) (err error) {
	applied, err := d.migrationApplied(ctx, version)
	if err != nil {
		return err
	}
	if applied {
		return nil
	}

	tx, err := d.sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin migration %s: %w", version, err)
	}
	defer func() {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			err = errors.Join(err, fmt.Errorf("rollback migration %s: %w", version, rollbackErr))
		}
	}()

	for _, statement := range strings.Split(script, ";") {
		statement = strings.TrimSpace(statement)
		if statement == "" {
			continue
		}
		if _, err := tx.ExecContext(ctx, statement); err != nil {
			return fmt.Errorf("apply migration %s: %w", version, err)
		}
	}
	if _, err := tx.ExecContext(
		ctx,
		`INSERT INTO "schema_migrations" ("version") VALUES ($1)`,
		version,
	); err != nil {
		return fmt.Errorf("record migration %s: %w", version, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit migration %s: %w", version, err)
	}
	return nil
}

func (d *Database) Verify(ctx context.Context) error {
	tables := make(map[string]struct{}, len(migrate.Tables)+1)
	for _, table := range migrate.Tables {
		tables[table.Name] = struct{}{}
	}
	tables["schema_migrations"] = struct{}{}

	rows, err := d.sqlDB.QueryContext(ctx, `
		SELECT table_name
		FROM information_schema.tables
		WHERE table_schema = current_schema() AND table_type = 'BASE TABLE'
	`)
	if err != nil {
		return fmt.Errorf("verify database tables: %w", err)
	}
	for rows.Next() {
		var table string
		if err := rows.Scan(&table); err != nil {
			_ = rows.Close()
			return fmt.Errorf("read database table name: %w", err)
		}
		delete(tables, table)
	}
	if err := rows.Err(); err != nil {
		_ = rows.Close()
		return fmt.Errorf("iterate database tables: %w", err)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close database table query: %w", err)
	}
	if len(tables) != 0 {
		return fmt.Errorf("database is missing expected tables: %s", strings.Join(sortedKeys(tables), ", "))
	}

	uniqueColumns := make(map[string][]string)
	for _, table := range migrate.Tables {
		for _, idx := range table.Indexes {
			columns := make([]string, len(idx.Columns))
			for i, column := range idx.Columns {
				columns[i] = column.Name
			}
			exists, err := d.hasIndex(ctx, table.Name, columns, idx.Unique)
			if err != nil {
				return fmt.Errorf("verify index on %s(%s): %w", table.Name, strings.Join(columns, ", "), err)
			}
			if !exists {
				return fmt.Errorf("database is missing expected index on %s(%s)", table.Name, strings.Join(columns, ", "))
			}
		}
		for _, column := range table.Columns {
			if column.Unique {
				uniqueColumns[table.Name] = append(uniqueColumns[table.Name], column.Name)
			}
		}
		for _, fk := range table.ForeignKeys {
			columns := make([]string, len(fk.Columns))
			for i, column := range fk.Columns {
				columns[i] = column.Name
			}
			refColumns := make([]string, len(fk.RefColumns))
			for i, column := range fk.RefColumns {
				refColumns[i] = column.Name
			}
			exists, err := d.hasForeignKey(ctx, table.Name, columns, fk.RefTable.Name, refColumns)
			if err != nil {
				return fmt.Errorf("verify relationship %s(%s) -> %s(%s): %w",
					table.Name, strings.Join(columns, ", "), fk.RefTable.Name, strings.Join(refColumns, ", "), err)
			}
			if !exists {
				return fmt.Errorf("database is missing relationship %s(%s) -> %s(%s)",
					table.Name, strings.Join(columns, ", "), fk.RefTable.Name, strings.Join(refColumns, ", "))
			}
		}
	}
	for table, columns := range uniqueColumns {
		for _, column := range columns {
			exists, err := d.hasIndex(ctx, table, []string{column}, true)
			if err != nil {
				return fmt.Errorf("verify unique constraint on %s.%s: %w", table, column, err)
			}
			if !exists {
				return fmt.Errorf("database is missing unique constraint on %s.%s", table, column)
			}
		}
	}

	for _, name := range requiredConstraints {
		var exists bool
		if err := d.sqlDB.QueryRowContext(ctx, `
			SELECT EXISTS (
				SELECT 1
				FROM pg_constraint
				WHERE conname = $1 AND connamespace = current_schema()::regnamespace
			)
		`, name).Scan(&exists); err != nil {
			return fmt.Errorf("verify constraint %s: %w", name, err)
		}
		if !exists {
			return fmt.Errorf("database is missing expected constraint %s", name)
		}
	}
	return nil
}

func (d *Database) hasIndex(ctx context.Context, table string, columns []string, unique bool) (bool, error) {
	var exists bool
	err := d.sqlDB.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM pg_index i
			JOIN pg_class t ON t.oid = i.indrelid
			JOIN pg_namespace n ON n.oid = t.relnamespace
			WHERE n.nspname = current_schema()
				AND t.relname = $1
				AND i.indisvalid
				AND i.indisunique = $3
				AND (
					SELECT string_agg(a.attname, ',' ORDER BY key.ordinality)
					FROM unnest(i.indkey) WITH ORDINALITY AS key(attnum, ordinality)
					JOIN pg_attribute a ON a.attrelid = t.oid AND a.attnum = key.attnum
					WHERE key.ordinality <= i.indnkeyatts
				) = $2
		)
	`, table, strings.Join(columns, ","), unique).Scan(&exists)
	return exists, err
}

func (d *Database) hasForeignKey(
	ctx context.Context,
	table string,
	columns []string,
	refTable string,
	refColumns []string,
) (bool, error) {
	var exists bool
	err := d.sqlDB.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM pg_constraint c
			JOIN pg_class src ON src.oid = c.conrelid
			JOIN pg_namespace src_ns ON src_ns.oid = src.relnamespace
			JOIN pg_class dst ON dst.oid = c.confrelid
			JOIN pg_namespace dst_ns ON dst_ns.oid = dst.relnamespace
			WHERE c.contype = 'f'
				AND src_ns.nspname = current_schema()
				AND dst_ns.nspname = current_schema()
				AND src.relname = $1
				AND dst.relname = $3
				AND (
					SELECT string_agg(a.attname, ',' ORDER BY key.ordinality)
					FROM unnest(c.conkey) WITH ORDINALITY AS key(attnum, ordinality)
					JOIN pg_attribute a ON a.attrelid = src.oid AND a.attnum = key.attnum
				) = $2
				AND (
					SELECT string_agg(a.attname, ',' ORDER BY key.ordinality)
					FROM unnest(c.confkey) WITH ORDINALITY AS key(attnum, ordinality)
					JOIN pg_attribute a ON a.attrelid = dst.oid AND a.attnum = key.attnum
				) = $4
		)
	`, table, strings.Join(columns, ","), refTable, strings.Join(refColumns, ",")).Scan(&exists)
	return exists, err
}

func sortedKeys(values map[string]struct{}) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
