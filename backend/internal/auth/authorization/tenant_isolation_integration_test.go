package authorization

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
	"projectsphere/backend/ent"
	"projectsphere/backend/ent/project"
	"projectsphere/backend/ent/task"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/auth/middleware"
)

type fixedAuthenticator struct {
	principal dto.Principal
}

func (a fixedAuthenticator) Authenticate(_ context.Context, token string) (dto.Principal, error) {
	if token != "two-tenant-test-token" {
		return dto.Principal{}, auth.ErrInvalidToken
	}
	return a.principal, nil
}

func TestPostgresTenantIsolationAcrossOrganizations(t *testing.T) {
	dsn := os.Getenv("PROJECTSPHERE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set PROJECTSPHERE_TEST_DATABASE_URL to a disposable migrated PostgreSQL database")
	}
	gin.SetMode(gin.TestMode)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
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

	tx, err := client.Tx(ctx)
	if err != nil {
		t.Fatalf("begin fixture transaction: %v", err)
	}
	rolledBack := false
	defer func() {
		if !rolledBack {
			if err := tx.Rollback(); err != nil {
				t.Errorf("rollback integration-test fixtures: %v", err)
			}
		}
	}()
	fixtureClient := tx.Client()

	tenantA, err := fixtureClient.Tenant.Create().
		SetSlug("isolation-a-" + uuid.NewString()).
		SetName("Isolation Organization A").
		Save(ctx)
	if err != nil {
		t.Fatalf("create organization A: %v", err)
	}
	tenantB, err := fixtureClient.Tenant.Create().
		SetSlug("isolation-b-" + uuid.NewString()).
		SetName("Isolation Organization B").
		Save(ctx)
	if err != nil {
		t.Fatalf("create organization B: %v", err)
	}
	roleA, err := fixtureClient.Role.Create().
		SetTenant(tenantA).
		SetCode(auth.RoleProjectManager).
		SetName("Project Manager").
		SetIsSystem(true).
		Save(ctx)
	if err != nil {
		t.Fatalf("create organization A manager role: %v", err)
	}
	teamRoleA, err := fixtureClient.Role.Create().
		SetTenant(tenantA).
		SetCode(auth.RoleTeamMember).
		SetName("Team Member").
		SetIsSystem(true).
		Save(ctx)
	if err != nil {
		t.Fatalf("create organization A team role: %v", err)
	}
	roleB, err := fixtureClient.Role.Create().
		SetTenant(tenantB).
		SetCode(auth.RoleProjectManager).
		SetName("Project Manager").
		SetIsSystem(true).
		Save(ctx)
	if err != nil {
		t.Fatalf("create organization B manager role: %v", err)
	}

	userA, err := fixtureClient.User.Create().
		SetName("User A").
		SetEmail("user-a-" + uuid.NewString() + "@integration.test").
		SetPasswordHash("integration-test-hash").
		Save(ctx)
	if err != nil {
		t.Fatalf("create User A: %v", err)
	}
	userTeamA, err := fixtureClient.User.Create().
		SetName("Team Member A").
		SetEmail("team-a-" + uuid.NewString() + "@integration.test").
		SetPasswordHash("integration-test-hash").
		Save(ctx)
	if err != nil {
		t.Fatalf("create Team Member A: %v", err)
	}
	userB, err := fixtureClient.User.Create().
		SetName("User B").
		SetEmail("user-b-" + uuid.NewString() + "@integration.test").
		SetPasswordHash("integration-test-hash").
		Save(ctx)
	if err != nil {
		t.Fatalf("create User B: %v", err)
	}
	managerMembershipA, err := fixtureClient.Membership.Create().
		SetTenant(tenantA).
		SetUser(userA).
		SetRole(roleA).
		Save(ctx)
	if err != nil {
		t.Fatalf("create User A membership: %v", err)
	}
	membershipTeamA, err := fixtureClient.Membership.Create().
		SetTenant(tenantA).
		SetUser(userTeamA).
		SetRole(teamRoleA).
		Save(ctx)
	if err != nil {
		t.Fatalf("create Team Member A membership: %v", err)
	}
	membershipB, err := fixtureClient.Membership.Create().
		SetTenant(tenantB).
		SetUser(userB).
		SetRole(roleB).
		Save(ctx)
	if err != nil {
		t.Fatalf("create User B membership: %v", err)
	}
	projectA, err := fixtureClient.Project.Create().
		SetTenant(tenantA).
		SetName("Project A").
		Save(ctx)
	if err != nil {
		t.Fatalf("create Project A: %v", err)
	}
	unassignedProjectA, err := fixtureClient.Project.Create().
		SetTenant(tenantA).
		SetName("Unassigned Project A").
		Save(ctx)
	if err != nil {
		t.Fatalf("create unassigned Project A: %v", err)
	}
	projectB, err := fixtureClient.Project.Create().
		SetTenant(tenantB).
		SetName("Project B").
		Save(ctx)
	if err != nil {
		t.Fatalf("create Project B: %v", err)
	}
	if _, err := fixtureClient.ProjectMember.Create().
		SetTenant(tenantA).
		SetProject(projectA).
		SetMembership(managerMembershipA).
		Save(ctx); err != nil {
		t.Fatalf("add User A to Project A: %v", err)
	}
	if _, err := fixtureClient.ProjectMember.Create().
		SetTenant(tenantA).
		SetProject(projectA).
		SetMembership(membershipTeamA).
		Save(ctx); err != nil {
		t.Fatalf("add Team Member A to Project A: %v", err)
	}
	if _, err := fixtureClient.ProjectMember.Create().
		SetTenant(tenantB).
		SetProject(projectB).
		SetMembership(membershipB).
		Save(ctx); err != nil {
		t.Fatalf("add User B to Project B: %v", err)
	}
	taskA, err := fixtureClient.Task.Create().
		SetTenant(tenantA).
		SetProject(projectA).
		SetTitle("Task A").
		SetAssignedMembershipID(membershipTeamA.ID).
		Save(ctx)
	if err != nil {
		t.Fatalf("create Task A: %v", err)
	}
	unassignedTaskA, err := fixtureClient.Task.Create().
		SetTenant(tenantA).
		SetProject(unassignedProjectA).
		SetTitle("Unassigned Task A").
		Save(ctx)
	if err != nil {
		t.Fatalf("create unassigned Task A: %v", err)
	}
	taskB, err := fixtureClient.Task.Create().
		SetTenant(tenantB).
		SetProject(projectB).
		SetTitle("Task B").
		SetAssignedMembershipID(membershipB.ID).
		Save(ctx)
	if err != nil {
		t.Fatalf("create Task B: %v", err)
	}

	tenantAID := tenantA.ID
	principalA := dto.Principal{
		UserID:   userA.ID,
		Role:     auth.RoleProjectManager,
		TenantID: &tenantAID,
	}
	teamPrincipalA := dto.Principal{
		UserID:   userTeamA.ID,
		Role:     auth.RoleTeamMember,
		TenantID: &tenantAID,
	}
	authorizer := New(fixtureClient)

	if err := authorizer.CanAccessProject(ctx, principalA, projectA.ID); err != nil {
		t.Fatalf("User A could not access Project A: %v", err)
	}
	if err := authorizer.CanAccessProject(ctx, principalA, unassignedProjectA.ID); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("User A unassigned project access error = %v, want not found", err)
	}
	if err := authorizer.CanAccessProject(ctx, principalA, projectB.ID); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("User A cross-tenant project access error = %v, want not found", err)
	}
	if err := authorizer.CanAccessTask(ctx, principalA, taskB.ID); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("User A cross-tenant task access error = %v, want not found", err)
	}
	if err := authorizer.CanAccessTask(ctx, principalA, unassignedTaskA.ID); !errors.Is(err, auth.ErrNotFound) {
		t.Fatalf("User A unassigned task access error = %v, want not found", err)
	}

	projectIDs, err := mustProjectsFor(t, authorizer, ctx, principalA).IDs(ctx)
	if err != nil {
		t.Fatalf("list User A projects: %v", err)
	}
	assertOnlyID(t, "User A project list", projectIDs, projectA.ID)
	taskIDs, err := mustTasksFor(t, authorizer, ctx, principalA).IDs(ctx)
	if err != nil {
		t.Fatalf("list User A tasks: %v", err)
	}
	assertOnlyID(t, "User A task list", taskIDs, taskA.ID)
	teamProjectIDs, err := mustProjectsFor(t, authorizer, ctx, teamPrincipalA).IDs(ctx)
	if err != nil {
		t.Fatalf("list Team Member A projects: %v", err)
	}
	assertOnlyID(t, "Team Member A project list", teamProjectIDs, projectA.ID)
	teamTaskIDs, err := mustTasksFor(t, authorizer, ctx, teamPrincipalA).IDs(ctx)
	if err != nil {
		t.Fatalf("list Team Member A tasks: %v", err)
	}
	assertOnlyID(t, "Team Member A task list", teamTaskIDs, taskA.ID)

	authenticator := fixedAuthenticator{principal: principalA}
	router := gin.New()
	router.PATCH(
		"/projects/:projectID",
		middleware.RequireAuth(authenticator),
		middleware.RequireProjectAccess(authorizer),
		func(c *gin.Context) {
			principal, ok := middleware.Principal(c)
			if !ok {
				c.Status(http.StatusUnauthorized)
				return
			}
			requestedID, err := uuid.Parse(c.Param("projectID"))
			if err != nil {
				c.Status(http.StatusNotFound)
				return
			}
			updated, err := fixtureClient.Project.Update().
				Where(project.IDEQ(requestedID), project.TenantIDEQ(*principal.TenantID)).
				SetName("Compromised").
				Save(c.Request.Context())
			if err != nil || updated != 1 {
				c.Status(http.StatusInternalServerError)
				return
			}
			c.Status(http.StatusNoContent)
		},
	)
	router.DELETE(
		"/projects/:projectID",
		middleware.RequireAuth(authenticator),
		middleware.RequireProjectAccess(authorizer),
		func(c *gin.Context) {
			principal, ok := middleware.Principal(c)
			if !ok {
				c.Status(http.StatusUnauthorized)
				return
			}
			requestedID, err := uuid.Parse(c.Param("projectID"))
			if err != nil {
				c.Status(http.StatusNotFound)
				return
			}
			if _, err := fixtureClient.Project.Delete().
				Where(project.IDEQ(requestedID), project.TenantIDEQ(*principal.TenantID)).
				Exec(c.Request.Context()); err != nil {
				c.Status(http.StatusInternalServerError)
				return
			}
			c.Status(http.StatusNoContent)
		},
	)
	router.GET(
		"/tasks/:taskID",
		middleware.RequireAuth(authenticator),
		middleware.RequireTaskAccess(authorizer),
		func(c *gin.Context) { c.Status(http.StatusNoContent) },
	)

	for _, test := range []struct {
		name   string
		method string
		path   string
	}{
		{name: "update Project B", method: http.MethodPatch, path: "/projects/" + projectB.ID.String()},
		{name: "delete Project B", method: http.MethodDelete, path: "/projects/" + projectB.ID.String()},
		{name: "read Task B", method: http.MethodGet, path: "/tasks/" + taskB.ID.String()},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(test.method, test.path+"?tenant_id="+tenantB.ID.String(), nil)
			request.Header.Set("Authorization", "Bearer two-tenant-test-token")
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != http.StatusNotFound {
				t.Fatalf("cross-tenant status = %d, want %d", response.Code, http.StatusNotFound)
			}
		})
	}

	unchangedProject, err := fixtureClient.Project.Query().
		Where(project.IDEQ(projectB.ID), project.TenantIDEQ(tenantB.ID)).
		Only(ctx)
	if err != nil {
		t.Fatalf("Project B was removed by cross-tenant requests: %v", err)
	}
	if unchangedProject.Name != "Project B" {
		t.Fatalf("Project B changed during cross-tenant request: %q", unchangedProject.Name)
	}
	if _, err := fixtureClient.Task.Query().
		Where(task.IDEQ(taskB.ID), task.TenantIDEQ(tenantB.ID)).
		Only(ctx); err != nil {
		t.Fatalf("Task B was exposed or removed by cross-tenant request: %v", err)
	}

	if err := tx.Rollback(); err != nil {
		t.Fatalf("rollback two-organization integration fixtures: %v", err)
	}
	rolledBack = true
}

func mustProjectsFor(
	t *testing.T,
	authorizer *Authorizer,
	ctx context.Context,
	principal dto.Principal,
) *ent.ProjectQuery {
	t.Helper()
	query, err := authorizer.ProjectsFor(ctx, principal)
	if err != nil {
		t.Fatalf("create scoped project query: %v", err)
	}
	return query
}

func mustTasksFor(
	t *testing.T,
	authorizer *Authorizer,
	ctx context.Context,
	principal dto.Principal,
) *ent.TaskQuery {
	t.Helper()
	query, err := authorizer.TasksFor(ctx, principal)
	if err != nil {
		t.Fatalf("create scoped task query: %v", err)
	}
	return query
}

func assertOnlyID(t *testing.T, label string, actual []uuid.UUID, expected uuid.UUID) {
	t.Helper()
	if len(actual) != 1 || actual[0] != expected {
		t.Fatalf("%s = %v, want only %s", label, actual, expected)
	}
}
