package repository

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
	"projectsphere/backend/ent"
	"projectsphere/backend/ent/membership"
	"projectsphere/backend/ent/project"
	"projectsphere/backend/ent/projectmember"
	"projectsphere/backend/ent/role"
	"projectsphere/backend/ent/user"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/authorization"
	"projectsphere/backend/internal/projects/dto"
)

func TestPostgresProjectTenantIsolationAndMembership(t *testing.T) {
	dsn := os.Getenv("PROJECTSPHERE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set PROJECTSPHERE_TEST_DATABASE_URL to a disposable migrated PostgreSQL database")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open integration-test database: %v", err)
	}
	defer sqlDB.Close()
	if err := sqlDB.PingContext(ctx); err != nil {
		t.Fatalf("connect to integration-test database: %v", err)
	}
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, sqlDB)))
	defer client.Close()

	tenantA, err := client.Tenant.Create().
		SetSlug("project-a-" + uuid.NewString()).
		SetName("Project Test Organization A").
		Save(ctx)
	if err != nil {
		t.Fatalf("create organization A: %v", err)
	}
	tenantIDs := []uuid.UUID{tenantA.ID}
	userIDs := make([]uuid.UUID, 0, 2)
	defer func() {
		if _, err := client.ProjectMember.Delete().Where(projectmember.TenantIDIn(tenantIDs...)).Exec(ctx); err != nil {
			t.Errorf("clean project memberships: %v", err)
		}
		if _, err := client.Project.Delete().Where(project.TenantIDIn(tenantIDs...)).Exec(ctx); err != nil {
			t.Errorf("clean projects: %v", err)
		}
		if _, err := client.Membership.Delete().Where(membership.TenantIDIn(tenantIDs...)).Exec(ctx); err != nil {
			t.Errorf("clean memberships: %v", err)
		}
		if _, err := client.Role.Delete().Where(role.TenantIDIn(tenantIDs...)).Exec(ctx); err != nil {
			t.Errorf("clean roles: %v", err)
		}
		if len(userIDs) > 0 {
			if _, err := client.User.Delete().Where(user.IDIn(userIDs...)).Exec(ctx); err != nil {
				t.Errorf("clean users: %v", err)
			}
		}
		for _, tenantID := range tenantIDs {
			if err := client.Tenant.DeleteOneID(tenantID).Exec(ctx); err != nil {
				t.Errorf("clean organization %s: %v", tenantID, err)
			}
		}
	}()
	tenantB, err := client.Tenant.Create().
		SetSlug("project-b-" + uuid.NewString()).
		SetName("Project Test Organization B").
		Save(ctx)
	if err != nil {
		t.Fatalf("create organization B: %v", err)
	}
	tenantIDs = append(tenantIDs, tenantB.ID)
	emailA := "project-a-" + uuid.NewString() + "@integration.test"
	emailB := "project-b-" + uuid.NewString() + "@integration.test"
	emailC := "project-c-" + uuid.NewString() + "@integration.test"
	userA, err := client.User.Create().
		SetName("Project User A").
		SetEmail(emailA).
		SetPasswordHash("integration-test-hash").
		Save(ctx)
	if err != nil {
		t.Fatalf("create User A: %v", err)
	}
	userIDs = append(userIDs, userA.ID)
	userB, err := client.User.Create().
		SetName("Project User B").
		SetEmail(emailB).
		SetPasswordHash("integration-test-hash").
		Save(ctx)
	if err != nil {
		t.Fatalf("create User B: %v", err)
	}
	userIDs = append(userIDs, userB.ID)
	userC, err := client.User.Create().
		SetName("Project User C").
		SetEmail(emailC).
		SetPasswordHash("integration-test-hash").
		Save(ctx)
	if err != nil {
		t.Fatalf("create User C: %v", err)
	}
	userIDs = append(userIDs, userC.ID)
	roleA, err := client.Role.Create().
		SetTenant(tenantA).
		SetCode(auth.RoleProjectManager).
		SetName("Project Manager").
		SetIsSystem(true).
		Save(ctx)
	if err != nil {
		t.Fatalf("create organization A role: %v", err)
	}
	roleB, err := client.Role.Create().
		SetTenant(tenantB).
		SetCode(auth.RoleProjectManager).
		SetName("Project Manager").
		SetIsSystem(true).
		Save(ctx)
	if err != nil {
		t.Fatalf("create organization B role: %v", err)
	}
	teamMemberRoleA, err := client.Role.Create().
		SetTenant(tenantA).
		SetCode(auth.RoleTeamMember).
		SetName("Team Member").
		SetIsSystem(true).
		Save(ctx)
	if err != nil {
		t.Fatalf("create organization A team member role: %v", err)
	}
	_, err = client.Membership.Create().
		SetTenant(tenantA).
		SetUser(userA).
		SetRole(roleA).
		Save(ctx)
	if err != nil {
		t.Fatalf("create organization A membership: %v", err)
	}
	memberB, err := client.Membership.Create().
		SetTenant(tenantB).
		SetUser(userB).
		SetRole(roleB).
		Save(ctx)
	if err != nil {
		t.Fatalf("create organization B membership: %v", err)
	}
	memberC, err := client.Membership.Create().
		SetTenant(tenantA).
		SetUser(userC).
		SetRole(teamMemberRoleA).
		Save(ctx)
	if err != nil {
		t.Fatalf("create organization A Team Member membership: %v", err)
	}

	repository := New(client)
	created, err := repository.CreateProject(
		ctx, tenantA.ID, userA.ID, nil, "Project A", "Tenant-scoped project",
		dto.StatusActive, dto.PriorityHigh, nil, nil,
	)
	if err != nil {
		t.Fatalf("create project A: %v", err)
	}
	if created.Creator == nil || created.Creator.ID != userA.ID {
		t.Fatal("project creator was not recorded from the tenant membership")
	}
	if len(created.ProjectManagers) != 1 || created.ProjectManagers[0].ID != userA.ID {
		t.Fatalf("project managers = %+v, want creator User A", created.ProjectManagers)
	}
	initialMembers, initialMemberTotal, err := repository.ListMembers(ctx, tenantA.ID, created.Project.ID, 0, 20)
	if err != nil {
		t.Fatalf("list project creator membership: %v", err)
	}
	if initialMemberTotal != 1 || len(initialMembers) != 1 ||
		initialMembers[0].User.ID != userA.ID || initialMembers[0].RoleCode != auth.RoleProjectManager {
		t.Fatalf("initial project members = %+v (total %d), want creator User A as Project Manager", initialMembers, initialMemberTotal)
	}
	second, err := repository.CreateProject(
		ctx, tenantA.ID, userA.ID, nil, "Project A2", "", dto.StatusPlanned, dto.PriorityMedium, nil, nil,
	)
	if err != nil {
		t.Fatalf("create second organization A project: %v", err)
	}

	if _, err := repository.GetProject(ctx, tenantB.ID, created.Project.ID); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("cross-tenant project read error = %v, want not found", err)
	}
	if _, err := repository.AddMember(ctx, tenantA.ID, created.Project.ID, userB.ID); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("cross-tenant project member addition error = %v, want not found", err)
	}
	eligible, eligibleTotal, err := repository.ListEligibleMembers(
		ctx,
		tenantA.ID,
		created.Project.ID,
		EligibleMemberFilters{Limit: 20},
	)
	if err != nil {
		t.Fatalf("list eligible organization A project members: %v", err)
	}
	if eligibleTotal != 1 || len(eligible) != 1 || eligible[0].User.ID != userC.ID {
		t.Fatalf("eligible members = %+v (total %d), want only unassigned same-tenant User C", eligible, eligibleTotal)
	}
	if _, err := client.Project.Create().
		SetTenant(tenantA).
		SetCreatedByID(memberB.ID).
		SetName("Cross-tenant creator").
		Save(ctx); err == nil {
		t.Fatal("database accepted a project whose creator membership belongs to another tenant")
	}

	added, err := repository.AddMember(ctx, tenantA.ID, created.Project.ID, userC.ID)
	if err != nil {
		t.Fatalf("add same-tenant project member: %v", err)
	}
	if added.User.ID != userC.ID {
		t.Fatalf("added member user = %s, want %s", added.User.ID, userC.ID)
	}
	if _, err := repository.AddMember(ctx, tenantA.ID, created.Project.ID, userC.ID); !errors.Is(err, auth.ErrProjectMemberConflict) {
		t.Fatalf("duplicate project member error = %v, want conflict", err)
	}
	if err := repository.RemoveMember(ctx, tenantA.ID, created.Project.ID, userC.ID); err != nil {
		t.Fatalf("remove project member: %v", err)
	}
	reactivated, err := repository.AddMember(ctx, tenantA.ID, created.Project.ID, userC.ID)
	if err != nil {
		t.Fatalf("re-add inactive project member: %v", err)
	}
	if reactivated.ProjectMember.ID != added.ProjectMember.ID {
		t.Fatal("re-adding a removed member created a duplicate membership row")
	}

	memberID := memberC.ID
	listed, total, err := repository.ListProjects(ctx, authorization.ProjectScope{
		TenantID: tenantA.ID, MembershipID: &memberID,
	}, ProjectFilters{Search: "project", SortBy: "name", SortOrder: "asc", Limit: 20})
	if err != nil {
		t.Fatalf("list Team Member projects: %v", err)
	}
	if total != 1 || len(listed) != 1 || listed[0].Project.ID != created.Project.ID {
		t.Fatalf("Team Member project list = %d rows / total %d, want only assigned project A (second project %s)", len(listed), total, second.Project.ID)
	}
	if len(listed[0].ProjectManagers) != 1 || listed[0].ProjectManagers[0].ID != userA.ID {
		t.Fatalf("listed project managers = %+v, want User A", listed[0].ProjectManagers)
	}
}
