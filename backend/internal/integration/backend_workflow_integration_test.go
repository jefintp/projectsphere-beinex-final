package integration

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"entgo.io/ent/dialect"
	entsql "entgo.io/ent/dialect/sql"
	"entgo.io/ent/dialect/sql/sqlgraph"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	_ "github.com/jackc/pgx/v5/stdlib"
	"projectsphere/backend/ent"
	"projectsphere/backend/ent/membership"
	"projectsphere/backend/ent/project"
	taskModel "projectsphere/backend/ent/task"
	"projectsphere/backend/ent/user"
	attachmentHandler "projectsphere/backend/internal/attachments/handler"
	attachmentRepository "projectsphere/backend/internal/attachments/repository"
	attachmentRoutes "projectsphere/backend/internal/attachments/routes"
	attachmentService "projectsphere/backend/internal/attachments/service"
	"projectsphere/backend/internal/attachments/storage"
	auditAPI "projectsphere/backend/internal/audit"
	"projectsphere/backend/internal/auth"
	projectAuthorization "projectsphere/backend/internal/auth/authorization"
	authHandler "projectsphere/backend/internal/auth/handler"
	authRepository "projectsphere/backend/internal/auth/repository"
	authRoutes "projectsphere/backend/internal/auth/routes"
	authService "projectsphere/backend/internal/auth/service"
	"projectsphere/backend/internal/auth/token"
	commentHandler "projectsphere/backend/internal/comments/handler"
	commentRepository "projectsphere/backend/internal/comments/repository"
	commentRoutes "projectsphere/backend/internal/comments/routes"
	commentService "projectsphere/backend/internal/comments/service"
	dashboardHandler "projectsphere/backend/internal/dashboard/handler"
	dashboardRepository "projectsphere/backend/internal/dashboard/repository"
	dashboardRoutes "projectsphere/backend/internal/dashboard/routes"
	dashboardService "projectsphere/backend/internal/dashboard/service"
	notificationHandler "projectsphere/backend/internal/notifications/handler"
	notificationRepository "projectsphere/backend/internal/notifications/repository"
	notificationRoutes "projectsphere/backend/internal/notifications/routes"
	notificationService "projectsphere/backend/internal/notifications/service"
	orgHandler "projectsphere/backend/internal/organization/handler"
	orgRepository "projectsphere/backend/internal/organization/repository"
	orgRoutes "projectsphere/backend/internal/organization/routes"
	orgService "projectsphere/backend/internal/organization/service"
	projectHandler "projectsphere/backend/internal/projects/handler"
	projectRepository "projectsphere/backend/internal/projects/repository"
	projectRoutes "projectsphere/backend/internal/projects/routes"
	projectService "projectsphere/backend/internal/projects/service"
	taskHandler "projectsphere/backend/internal/tasks/handler"
	taskRepository "projectsphere/backend/internal/tasks/repository"
	taskRoutes "projectsphere/backend/internal/tasks/routes"
	taskService "projectsphere/backend/internal/tasks/service"
)

const integrationPassword = "correct-horse-battery-2026"

type integrationResponse struct {
	recorder *httptest.ResponseRecorder
}

func TestPostgresBackendCriticalWorkflowAndTenantIsolation(t *testing.T) {
	dsn := os.Getenv("PROJECTSPHERE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set PROJECTSPHERE_TEST_DATABASE_URL to a disposable migrated PostgreSQL database")
	}
	gin.SetMode(gin.TestMode)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	sqlDB, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open integration-test database: %v", err)
	}
	sqlDB.SetMaxOpenConns(8)
	if err := sqlDB.PingContext(ctx); err != nil {
		_ = sqlDB.Close()
		t.Fatalf("connect to integration-test database: %v", err)
	}
	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Errorf("close integration-test database: %v", err)
		}
	})
	client := ent.NewClient(ent.Driver(entsql.OpenDB(dialect.Postgres, sqlDB)))
	t.Cleanup(func() {
		if err := client.Close(); err != nil {
			t.Errorf("close Ent integration client: %v", err)
		}
	})

	emails := map[string]string{
		"adminA":    "admin-a-" + uuid.NewString() + "@integration.test",
		"managerA":  "manager-a-" + uuid.NewString() + "@integration.test",
		"managerA2": "manager-a2-" + uuid.NewString() + "@integration.test",
		"managerB":  "manager-b-" + uuid.NewString() + "@integration.test",
		"teamA":     "team-a-" + uuid.NewString() + "@integration.test",
		"teamA2":    "team-a2-" + uuid.NewString() + "@integration.test",
		"spareA":    "spare-a-" + uuid.NewString() + "@integration.test",
		"adminB":    "admin-b-" + uuid.NewString() + "@integration.test",
		"teamB":     "team-b-" + uuid.NewString() + "@integration.test",
	}
	tenantIDs := make([]uuid.UUID, 0, 2)
	t.Cleanup(func() {
		cleanupIntegrationFixtures(t, sqlDB, tenantIDs, emails)
	})

	router := integrationRouter(t, client)
	post := func(path, bearer string, body any) *integrationResponse {
		return callAPI(t, ctx, router, http.MethodPost, path, bearer, body)
	}
	get := func(path, bearer string) *integrationResponse {
		return callAPI(t, ctx, router, http.MethodGet, path, bearer, nil)
	}
	put := func(path, bearer string, body any) *integrationResponse {
		return callAPI(t, ctx, router, http.MethodPut, path, bearer, body)
	}
	patch := func(path, bearer string, body any) *integrationResponse {
		return callAPI(t, ctx, router, http.MethodPatch, path, bearer, body)
	}
	deleteRequest := func(path, bearer string) *integrationResponse {
		return callAPI(t, ctx, router, http.MethodDelete, path, bearer, nil)
	}

	requireStatus(t, post("/api/v1/auth/register", "", map[string]string{}), http.StatusBadRequest)
	requireStatus(t, post("/api/v1/auth/register", "", map[string]string{
		"organization_name": "Rejected Organization",
		"admin_name":        "Rejected Admin",
		"email":             "rejected-" + uuid.NewString() + "@integration.test",
		"password":          integrationPassword,
		"tenant_id":         uuid.NewString(),
	}), http.StatusBadRequest)

	adminA := registerOrganization(t, post, "Integration Organization A", emails["adminA"])
	tenantIDs = append(tenantIDs, adminA.TenantID)
	registerDuplicate := post("/api/v1/auth/register", "", map[string]string{
		"organization_name": "Duplicate Organization",
		"admin_name":        "Duplicate Admin",
		"email":             " " + upperASCII(emails["adminA"]) + " ",
		"password":          integrationPassword,
	})
	requireStatus(t, registerDuplicate, http.StatusConflict)

	adminB := registerOrganization(t, post, "Integration Organization B", emails["adminB"])
	tenantIDs = append(tenantIDs, adminB.TenantID)
	adminBToken := login(t, post, emails["adminB"], integrationPassword)

	requireStatus(t, post("/api/v1/auth/login", "", map[string]string{
		"email": emails["adminA"], "password": "incorrect-password",
	}), http.StatusUnauthorized)
	adminAToken := login(t, post, emails["adminA"], integrationPassword)
	requireStatus(t, get("/api/v1/auth/me", ""), http.StatusUnauthorized)
	requireStatus(t, get("/api/v1/auth/me", "not-a-valid-jwt"), http.StatusUnauthorized)
	requireStatus(t, get("/api/v1/auth/me", adminAToken), http.StatusOK)

	orgProfile := get("/api/v1/organization", adminAToken)
	requireStatus(t, orgProfile, http.StatusOK)
	requireStatus(t, patch("/api/v1/organization", adminAToken, map[string]string{
		"name": "Integration Organization A Updated",
	}), http.StatusOK)
	requireStatus(t, patch("/api/v1/organization", adminAToken, map[string]string{
		"name": "Tenant override", "tenant_id": adminB.TenantID.String(),
	}), http.StatusBadRequest)

	teamA := createOrganizationUser(t, post, adminAToken, emails["teamA"], "Team A")
	requireStatus(t, post("/api/v1/organization/users", adminAToken, map[string]string{
		"name": "Duplicate Team A", "email": emails["teamA"],
		"password": integrationPassword, "role_code": auth.RoleTeamMember,
	}), http.StatusConflict)
	requireStatus(t, post("/api/v1/organization/users", adminAToken, map[string]string{
		"name": "Escalation", "email": "elevate-" + uuid.NewString() + "@integration.test",
		"password": integrationPassword, "role_code": auth.RoleSuperAdmin,
	}), http.StatusBadRequest)
	requireStatus(t, patch("/api/v1/organization/users/"+teamA.ID.String(), adminAToken, map[string]string{
		"name": "Updated Team A", "email": emails["teamA"],
	}), http.StatusOK)
	requireStatus(t, patch("/api/v1/organization/users/"+teamA.ID.String()+"/role", adminAToken, map[string]string{
		"role_code": auth.RoleProjectManager,
	}), http.StatusOK)
	requireStatus(t, patch("/api/v1/organization/users/"+teamA.ID.String()+"/role", adminAToken, map[string]string{
		"role_code": auth.RoleTeamMember,
	}), http.StatusOK)
	managerA := createOrganizationUser(t, post, adminAToken, emails["managerA"], "Manager A")
	requireStatus(t, patch("/api/v1/organization/users/"+managerA.ID.String()+"/role", adminAToken, map[string]string{
		"role_code": auth.RoleProjectManager,
	}), http.StatusOK)
	managerB := createOrganizationUser(t, post, adminBToken, emails["managerB"], "Manager B")
	requireStatus(t, patch("/api/v1/organization/users/"+managerB.ID.String()+"/role", adminBToken, map[string]string{
		"role_code": auth.RoleProjectManager,
	}), http.StatusOK)
	projectManagers := get("/api/v1/organization/users?role_code=PROJECT_MANAGER&page=1&page_size=100", adminAToken)
	requireStatus(t, projectManagers, http.StatusOK)
	var projectManagerList struct {
		Users []integrationUser `json:"users"`
	}
	if err := json.Unmarshal(projectManagers.recorder.Body.Bytes(), &projectManagerList); err != nil {
		t.Fatalf("decode organization Project Manager list: %v", err)
	}
	if len(projectManagerList.Users) != 1 || projectManagerList.Users[0].ID != managerA.ID {
		t.Fatalf("organization Project Managers = %+v, want only tenant A Manager A", projectManagerList.Users)
	}
	spareA := createOrganizationUser(t, post, adminAToken, emails["spareA"], "Spare A")
	requireStatus(t, post("/api/v1/organization/users/"+spareA.ID.String()+"/deactivate", adminAToken, nil), http.StatusOK)
	requireStatus(t, post("/api/v1/auth/login", "", map[string]string{
		"email": emails["spareA"], "password": integrationPassword,
	}), http.StatusUnauthorized)

	teamAToken := login(t, post, emails["teamA"], integrationPassword)
	requireStatus(t, get("/api/v1/organization/users", teamAToken), http.StatusForbidden)
	requireStatus(t, post("/api/v1/projects", teamAToken, map[string]string{"name": "Forbidden"}), http.StatusForbidden)

	projectManagerToken := login(t, post, emails["managerA"], integrationPassword)
	managerCreatedProject := createProject(t, post, projectManagerToken, "Manager-Created Project", nil)
	if len(managerCreatedProject.ProjectManagers) != 1 || managerCreatedProject.ProjectManagers[0].ID != managerA.ID {
		t.Fatalf("Project Manager-created project managers = %+v, want creator", managerCreatedProject.ProjectManagers)
	}

	teamB := createOrganizationUser(t, post, adminBToken, emails["teamB"], "Team B")
	requireStatus(t, patch("/api/v1/organization/users/"+teamB.ID.String(), adminAToken, map[string]string{
		"name": "Cross-tenant edit", "email": emails["teamB"],
	}), http.StatusNotFound)
	requireStatus(t, post("/api/v1/organization/users/"+teamB.ID.String()+"/deactivate", adminAToken, nil), http.StatusNotFound)
	projectA := createProject(t, post, adminAToken, "Project A", &managerA.ID)
	projectB := createProject(t, post, adminBToken, "Project B", &managerB.ID)
	if len(projectA.ProjectManagers) != 1 || projectA.ProjectManagers[0].ID != managerA.ID {
		t.Fatalf("Organization Admin-created project managers = %+v, want selected Manager A", projectA.ProjectManagers)
	}
	requireStatus(t, put("/api/v1/projects/"+projectA.ID.String(), adminAToken, map[string]any{
		"name": "Project A Updated", "description": "Updated project description",
		"status": "ACTIVE", "priority": "MEDIUM",
	}), http.StatusOK)
	requireStatus(t, get("/api/v1/projects/"+projectA.ID.String(), adminAToken), http.StatusOK)
	requireStatus(t, post("/api/v1/projects", adminAToken, map[string]string{
		"name": "Missing manager",
	}), http.StatusBadRequest)
	requireStatus(t, post("/api/v1/projects", adminAToken, map[string]string{
		"name": "Cross-tenant manager", "project_manager_id": managerB.ID.String(),
	}), http.StatusBadRequest)
	requireStatus(t, post("/api/v1/projects", adminAToken, map[string]string{}), http.StatusBadRequest)

	projectPathA := "/api/v1/projects/" + projectA.ID.String()
	requireStatus(t, post(projectPathA+"/members", adminAToken, map[string]string{
		"user_id": teamA.ID.String(),
	}), http.StatusCreated)
	requireStatus(t, post(projectPathA+"/members", adminAToken, map[string]string{
		"user_id": teamA.ID.String(),
	}), http.StatusConflict)
	requireStatus(t, post(projectPathA+"/members", adminAToken, map[string]string{
		"user_id": teamB.ID.String(),
	}), http.StatusNotFound)
	requireStatus(t, get(projectPathA+"/members", adminAToken), http.StatusOK)
	eligibleMembers := get(projectPathA+"/eligible-members?tenant_id="+adminB.TenantID.String(), adminAToken)
	requireStatus(t, eligibleMembers, http.StatusOK)
	var eligibleMemberList struct {
		Users []struct {
			User struct {
				ID uuid.UUID `json:"id"`
			} `json:"user"`
		} `json:"users"`
		Total int `json:"total"`
	}
	if err := json.Unmarshal(eligibleMembers.recorder.Body.Bytes(), &eligibleMemberList); err != nil {
		t.Fatalf("decode eligible project members: %v", err)
	}
	if eligibleMemberList.Total != len(eligibleMemberList.Users) {
		t.Fatalf("eligible members total = %d, returned %d rows", eligibleMemberList.Total, len(eligibleMemberList.Users))
	}
	for _, eligible := range eligibleMemberList.Users {
		if eligible.User.ID == teamA.ID || eligible.User.ID == teamB.ID {
			t.Fatalf("eligible member list included an existing or cross-tenant member: %+v", eligible.User)
		}
	}

	projectPathB := "/api/v1/projects/" + projectB.ID.String()
	requireStatus(t, post(projectPathB+"/members", adminBToken, map[string]string{
		"user_id": teamB.ID.String(),
	}), http.StatusCreated)

	taskA := createTask(t, post, adminAToken, projectA.ID, teamA.ID, "Task A")
	taskB := createTask(t, post, adminBToken, projectB.ID, teamB.ID, "Task B")
	taskPathA := "/api/v1/tasks/" + taskA.ID.String()
	taskPathB := "/api/v1/tasks/" + taskB.ID.String()
	requireStatus(t, post("/api/v1/tasks", adminAToken, map[string]string{
		"project_id": projectA.ID.String(), "title": "Missing assignment target",
		"assigned_user_id": teamB.ID.String(),
	}), http.StatusNotFound)
	requireStatus(t, post("/api/v1/tasks", adminAToken, map[string]string{
		"project_id": projectB.ID.String(), "title": "Cross-tenant project",
	}), http.StatusNotFound)
	requireStatus(t, post("/api/v1/tasks", adminAToken, map[string]string{
		"project_id": projectA.ID.String(), "title": "Tenant spoof",
		"tenant_id": adminB.TenantID.String(),
	}), http.StatusBadRequest)
	requireStatus(t, post("/api/v1/tasks", adminAToken, map[string]string{}), http.StatusBadRequest)

	requireStatus(t, get(taskPathA, adminAToken), http.StatusOK)
	requireStatus(t, put(taskPathA, adminAToken, map[string]string{
		"title": "Task A Updated", "description": "Updated details", "priority": "HIGH",
		"due_date": taskA.DueDate,
	}), http.StatusOK)
	requireStatus(t, patch(taskPathA+"/assignee", adminAToken, map[string]string{
		"assigned_user_id": teamA.ID.String(),
	}), http.StatusOK)
	requireStatus(t, patch(taskPathA+"/assignee", adminAToken, map[string]string{
		"assigned_user_id": teamB.ID.String(),
	}), http.StatusNotFound)

	teamList := get("/api/v1/tasks", teamAToken)
	requireStatus(t, teamList, http.StatusOK)
	var teamTaskList struct {
		Tasks []struct {
			ID uuid.UUID `json:"id"`
		} `json:"tasks"`
	}
	if err := json.Unmarshal(teamList.recorder.Body.Bytes(), &teamTaskList); err != nil {
		t.Fatalf("decode Team A task list: %v", err)
	}
	if len(teamTaskList.Tasks) != 1 || teamTaskList.Tasks[0].ID != taskA.ID {
		t.Fatalf("Team A task list contains tasks outside its assignment scope: %+v", teamTaskList.Tasks)
	}
	adminTaskList := get("/api/v1/tasks?q=Task", adminAToken)
	requireStatus(t, adminTaskList, http.StatusOK)
	var adminTasks struct {
		Tasks []struct {
			ID uuid.UUID `json:"id"`
		} `json:"tasks"`
	}
	if err := json.Unmarshal(adminTaskList.recorder.Body.Bytes(), &adminTasks); err != nil {
		t.Fatalf("decode Organization A task list: %v", err)
	}
	if len(adminTasks.Tasks) != 1 || adminTasks.Tasks[0].ID != taskA.ID {
		t.Fatalf("Organization A task list leaked other-tenant tasks: %+v", adminTasks.Tasks)
	}
	requireStatus(t, patch(taskPathA+"/status", teamAToken, map[string]string{"status": "IN_PROGRESS"}), http.StatusOK)
	inProgressDashboard := get("/api/v1/dashboard", adminAToken)
	requireStatus(t, inProgressDashboard, http.StatusOK)
	var inProgressDashboardData struct {
		OrganizationAdmin struct {
			InProgressTasks int `json:"in_progress_tasks"`
			OverdueTasks    int `json:"overdue_tasks"`
		} `json:"organization_admin"`
	}
	if err := json.Unmarshal(inProgressDashboard.recorder.Body.Bytes(), &inProgressDashboardData); err != nil {
		t.Fatalf("decode in-progress organization dashboard: %v", err)
	}
	if inProgressDashboardData.OrganizationAdmin.InProgressTasks != 1 ||
		inProgressDashboardData.OrganizationAdmin.OverdueTasks != 1 {
		t.Fatalf("Organization Admin task metrics are incorrect: %+v", inProgressDashboardData.OrganizationAdmin)
	}
	requireStatus(t, patch(taskPathA+"/status", teamAToken, map[string]string{"status": "REVIEW"}), http.StatusOK)
	requireStatus(t, patch(taskPathA+"/status", teamAToken, map[string]string{"status": "COMPLETED"}), http.StatusConflict)
	adminDashboard := get("/api/v1/dashboard?tenant_id="+adminB.TenantID.String(), adminAToken)
	requireStatus(t, adminDashboard, http.StatusOK)
	var adminDashboardData struct {
		Role              string `json:"role"`
		OrganizationAdmin struct {
			TotalUsers         int `json:"total_users"`
			OrganizationAdmins int `json:"organization_admins"`
			ProjectManagers    int `json:"project_managers"`
			TeamMembers        int `json:"team_members"`
			TotalProjects      int `json:"total_projects"`
			TotalTasks         int `json:"total_tasks"`
			CompletedTasks     int `json:"completed_tasks"`
			InProgressTasks    int `json:"in_progress_tasks"`
			PendingTasks       int `json:"pending_tasks"`
			OverdueTasks       int `json:"overdue_tasks"`
		} `json:"organization_admin"`
		SuperAdmin any `json:"super_admin"`
	}
	if err := json.Unmarshal(adminDashboard.recorder.Body.Bytes(), &adminDashboardData); err != nil {
		t.Fatalf("decode Organization A dashboard: %v", err)
	}
	if adminDashboardData.Role != auth.RoleOrganizationAdmin ||
		adminDashboardData.OrganizationAdmin.TotalUsers != 4 ||
		adminDashboardData.OrganizationAdmin.OrganizationAdmins != 1 ||
		adminDashboardData.OrganizationAdmin.ProjectManagers != 1 ||
		adminDashboardData.OrganizationAdmin.TeamMembers != 2 ||
		adminDashboardData.OrganizationAdmin.TotalProjects != 2 ||
		adminDashboardData.OrganizationAdmin.TotalTasks != 1 ||
		adminDashboardData.OrganizationAdmin.CompletedTasks != 0 ||
		adminDashboardData.OrganizationAdmin.InProgressTasks != 0 ||
		adminDashboardData.OrganizationAdmin.PendingTasks != 0 ||
		adminDashboardData.OrganizationAdmin.OverdueTasks != 1 ||
		adminDashboardData.SuperAdmin != nil {
		t.Fatalf("Organization A dashboard contains incorrect or platform metrics: %+v", adminDashboardData)
	}
	if bytes.Contains(adminDashboard.recorder.Body.Bytes(), []byte("Organization B")) ||
		bytes.Contains(adminDashboard.recorder.Body.Bytes(), []byte("Project B")) ||
		bytes.Contains(adminDashboard.recorder.Body.Bytes(), []byte("Task B")) {
		t.Fatalf("Organization A dashboard disclosed Organization B data: %s", adminDashboard.recorder.Body.String())
	}
	teamDashboard := get("/api/v1/dashboard", teamAToken)
	requireStatus(t, teamDashboard, http.StatusOK)
	var teamDashboardData struct {
		Role       string `json:"role"`
		TeamMember struct {
			AssignedTasks     int   `json:"assigned_tasks"`
			CompletedTasks    int   `json:"completed_tasks"`
			UpcomingDeadlines []any `json:"upcoming_deadlines"`
		} `json:"team_member"`
		OrganizationAdmin any `json:"organization_admin"`
	}
	if err := json.Unmarshal(teamDashboard.recorder.Body.Bytes(), &teamDashboardData); err != nil {
		t.Fatalf("decode Team Member dashboard: %v", err)
	}
	if teamDashboardData.Role != auth.RoleTeamMember ||
		teamDashboardData.TeamMember.AssignedTasks != 1 ||
		teamDashboardData.TeamMember.CompletedTasks != 0 ||
		teamDashboardData.OrganizationAdmin != nil {
		t.Fatalf("Team Member dashboard contains incorrect or unauthorized metrics: %+v", teamDashboardData)
	}
	commentTask := createTask(t, post, adminAToken, projectA.ID, teamA.ID, "Comment workflow task")
	commentPath := "/api/v1/tasks/" + commentTask.ID.String() + "/comments"
	createdComment := post(commentPath, teamAToken, map[string]string{"content": "The review is complete."})
	requireStatus(t, createdComment, http.StatusCreated)
	var commentEnvelope struct {
		Comment struct {
			ID        uuid.UUID `json:"id"`
			TaskID    uuid.UUID `json:"task_id"`
			Content   string    `json:"content"`
			CreatedAt time.Time `json:"created_at"`
			Author    struct {
				ID    uuid.UUID `json:"id"`
				Name  string    `json:"name"`
				Email string    `json:"email"`
			} `json:"author"`
		} `json:"comment"`
	}
	if err := json.Unmarshal(createdComment.recorder.Body.Bytes(), &commentEnvelope); err != nil {
		t.Fatalf("decode created task comment: %v", err)
	}
	if commentEnvelope.Comment.ID == uuid.Nil ||
		commentEnvelope.Comment.TaskID != commentTask.ID ||
		commentEnvelope.Comment.Content != "The review is complete." ||
		commentEnvelope.Comment.Author.ID != teamA.ID ||
		commentEnvelope.Comment.Author.Email != emails["teamA"] ||
		commentEnvelope.Comment.CreatedAt.IsZero() {
		t.Fatalf("created comment did not preserve authenticated author/task metadata: %+v", commentEnvelope.Comment)
	}
	auditResponse := get("/api/v1/audit-logs?page_size=100", adminAToken)
	requireStatus(t, auditResponse, http.StatusOK)
	var auditEntries struct {
		Logs []struct {
			Action    string    `json:"action"`
			EntityID  uuid.UUID `json:"entity_id"`
			ActorName string    `json:"actor_name"`
		} `json:"logs"`
	}
	if err := json.Unmarshal(auditResponse.recorder.Body.Bytes(), &auditEntries); err != nil {
		t.Fatalf("decode tenant audit logs: %v", err)
	}
	auditedActions := make(map[string]bool, len(auditEntries.Logs))
	for _, entry := range auditEntries.Logs {
		auditedActions[entry.Action] = true
	}
	for _, action := range []string{
		"project_created",
		"project_updated",
		"project_member_added",
		"task_created",
		"task_assigned",
		"task_status_changed",
		"comment_created",
	} {
		if !auditedActions[action] {
			t.Errorf("audit logs are missing action %q", action)
		}
	}
	foundProjectUpdateActor := false
	for _, entry := range auditEntries.Logs {
		if entry.Action == "project_updated" && entry.EntityID == projectA.ID {
			foundProjectUpdateActor = true
			if entry.ActorName != "Organization Admin" {
				t.Errorf("project update actor name = %q, want Organization Admin", entry.ActorName)
			}
		}
	}
	if !foundProjectUpdateActor {
		t.Errorf("audit logs are missing project update for project %s", projectA.ID)
	}
	commentList := get(commentPath, teamAToken)
	requireStatus(t, commentList, http.StatusOK)
	var listedComments struct {
		Comments []struct {
			ID uuid.UUID `json:"id"`
		} `json:"comments"`
	}
	if err := json.Unmarshal(commentList.recorder.Body.Bytes(), &listedComments); err != nil {
		t.Fatalf("decode task comment list: %v", err)
	}
	if len(listedComments.Comments) != 1 || listedComments.Comments[0].ID != commentEnvelope.Comment.ID {
		t.Fatalf("task comment list did not return the saved comment: %+v", listedComments.Comments)
	}

	attachmentPathA := "/api/v1/tasks/" + commentTask.ID.String() + "/attachments"
	attachmentContent := []byte("Task attachment content.\n")
	uploadA := callMultipartAPI(t, ctx, router, attachmentPathA, teamAToken, "../../private-notes.txt", attachmentContent)
	requireStatus(t, uploadA, http.StatusCreated)
	if bytes.Contains(uploadA.recorder.Body.Bytes(), []byte("storage_path")) {
		t.Fatalf("attachment upload exposed physical storage metadata: %s", uploadA.recorder.Body.String())
	}
	var attachmentEnvelope struct {
		Attachment struct {
			ID               uuid.UUID `json:"id"`
			TaskID           uuid.UUID `json:"task_id"`
			OriginalFilename string    `json:"original_filename"`
			ContentType      string    `json:"content_type"`
			SizeBytes        int64     `json:"size_bytes"`
			UploadedBy       struct {
				ID uuid.UUID `json:"id"`
			} `json:"uploaded_by"`
		} `json:"attachment"`
	}
	if err := json.Unmarshal(uploadA.recorder.Body.Bytes(), &attachmentEnvelope); err != nil {
		t.Fatalf("decode uploaded attachment: %v", err)
	}
	attachmentA := attachmentEnvelope.Attachment
	if attachmentA.ID == uuid.Nil || attachmentA.TaskID != commentTask.ID ||
		attachmentA.OriginalFilename != "private-notes.txt" ||
		attachmentA.ContentType != "text/plain" ||
		attachmentA.SizeBytes != int64(len(attachmentContent)) ||
		attachmentA.UploadedBy.ID != teamA.ID {
		t.Fatalf("uploaded attachment did not use validated metadata and authenticated uploader: %+v", attachmentA)
	}
	attachmentList := get(attachmentPathA, teamAToken)
	requireStatus(t, attachmentList, http.StatusOK)
	if !bytes.Contains(attachmentList.recorder.Body.Bytes(), []byte(attachmentA.ID.String())) {
		t.Fatalf("attachment list omitted uploaded attachment: %s", attachmentList.recorder.Body.String())
	}
	downloadA := get(attachmentPathA+"/"+attachmentA.ID.String(), teamAToken)
	requireStatus(t, downloadA, http.StatusOK)
	if !bytes.Equal(downloadA.recorder.Body.Bytes(), attachmentContent) ||
		downloadA.recorder.Header().Get("Content-Type") != "text/plain" ||
		downloadA.recorder.Header().Get("X-Content-Type-Options") != "nosniff" ||
		!bytes.Contains([]byte(downloadA.recorder.Header().Get("Content-Disposition")), []byte("private-notes.txt")) {
		t.Fatalf("download did not stream the authorized attachment safely: headers=%v body=%q",
			downloadA.recorder.Header(), downloadA.recorder.Body.Bytes())
	}
	disallowedUpload := callMultipartAPI(
		t,
		ctx,
		router,
		attachmentPathA,
		teamAToken,
		"page.html",
		[]byte("<!doctype html><script>not executable</script>"),
	)
	requireStatus(t, disallowedUpload, http.StatusUnsupportedMediaType)

	attachmentPathB := "/api/v1/tasks/" + taskB.ID.String() + "/attachments"
	uploadB := callMultipartAPI(
		t,
		ctx,
		router,
		attachmentPathB,
		adminBToken,
		"organization-b.txt",
		[]byte("Organization B private file."),
	)
	requireStatus(t, uploadB, http.StatusCreated)
	var attachmentBEnvelope struct {
		Attachment struct {
			ID uuid.UUID `json:"id"`
		} `json:"attachment"`
	}
	if err := json.Unmarshal(uploadB.recorder.Body.Bytes(), &attachmentBEnvelope); err != nil {
		t.Fatalf("decode Organization B attachment: %v", err)
	}
	requireStatus(t, get(attachmentPathB, adminAToken), http.StatusNotFound)
	requireStatus(t, get(attachmentPathA+"/"+attachmentBEnvelope.Attachment.ID.String(), adminAToken), http.StatusNotFound)

	taskBCommentsPath := taskPathB + "/comments"
	requireStatus(t, get(taskBCommentsPath, adminAToken), http.StatusNotFound)
	requireStatus(t, post(taskBCommentsPath, adminAToken, map[string]string{
		"content": "This cross-tenant comment must be rejected.",
	}), http.StatusNotFound)
	requireStatus(t, post(commentPath, teamAToken, map[string]string{"content": "   "}), http.StatusBadRequest)

	teamA2 := createOrganizationUser(t, post, adminAToken, emails["teamA2"], "Team A Two")
	teamA2Token := login(t, post, emails["teamA2"], integrationPassword)
	requireStatus(t, post(projectPathA+"/members", adminAToken, map[string]string{
		"user_id": teamA2.ID.String(),
	}), http.StatusCreated)
	requireStatus(t, patch("/api/v1/tasks/"+commentTask.ID.String()+"/assignee", adminAToken, map[string]string{
		"assigned_user_id": teamA2.ID.String(),
	}), http.StatusOK)

	type testNotification struct {
		ID        uuid.UUID  `json:"id"`
		EventType string     `json:"event_type"`
		TaskID    *uuid.UUID `json:"task_id"`
		ProjectID *uuid.UUID `json:"project_id"`
		IsRead    bool       `json:"is_read"`
	}
	type notificationList struct {
		Notifications []testNotification `json:"notifications"`
		UnreadCount   int                `json:"unread_count"`
	}
	readNotifications := func(bearer string) notificationList {
		t.Helper()
		response := get("/api/v1/notifications", bearer)
		requireStatus(t, response, http.StatusOK)
		var result notificationList
		if err := json.Unmarshal(response.recorder.Body.Bytes(), &result); err != nil {
			t.Fatalf("decode notification list: %v", err)
		}
		return result
	}
	teamANotifications := readNotifications(teamAToken)
	if teamANotifications.UnreadCount < 2 {
		t.Fatalf("Team A unread notification count = %d, want assignment and membership events", teamANotifications.UnreadCount)
	}
	var teamANotificationID uuid.UUID
	foundAssignment, foundMembership := false, false
	for _, item := range teamANotifications.Notifications {
		if item.ID == uuid.Nil {
			t.Fatal("notification response omitted its ID")
		}
		if item.EventType == "TASK_ASSIGNED" && item.TaskID != nil && *item.TaskID == taskA.ID {
			foundAssignment = true
			teamANotificationID = item.ID
		}
		if item.EventType == "PROJECT_MEMBER_ADDED" && item.ProjectID != nil && *item.ProjectID == projectA.ID {
			foundMembership = true
		}
	}
	if !foundAssignment || !foundMembership {
		t.Fatalf("Team A did not receive expected assignment and membership notifications: %+v", teamANotifications)
	}
	adminANotifications := readNotifications(adminAToken)
	foundStatus, foundComment := false, false
	for _, item := range adminANotifications.Notifications {
		if item.EventType == "TASK_STATUS_CHANGED" && item.TaskID != nil && *item.TaskID == taskA.ID {
			foundStatus = true
		}
		if item.EventType == "TASK_COMMENTED" && item.TaskID != nil && *item.TaskID == commentTask.ID {
			foundComment = true
		}
	}
	if !foundStatus || !foundComment {
		t.Fatalf("Organization Admin did not receive expected task activity notifications: %+v", adminANotifications)
	}
	teamA2Notifications := readNotifications(teamA2Token)
	foundReassignment := false
	for _, item := range teamA2Notifications.Notifications {
		if item.EventType == "TASK_REASSIGNED" && item.TaskID != nil && *item.TaskID == commentTask.ID {
			foundReassignment = true
		}
	}
	if !foundReassignment {
		t.Fatalf("new assignee did not receive reassignment notification: %+v", teamA2Notifications)
	}
	if teamANotificationID == uuid.Nil {
		t.Fatal("could not locate Team A notification for read-access checks")
	}
	requireStatus(t, get("/api/v1/notifications?page=1&page_size=101", teamAToken), http.StatusBadRequest)
	requireStatus(t, get("/api/v1/notifications", ""), http.StatusUnauthorized)
	requireStatus(t, patch("/api/v1/notifications/"+teamANotificationID.String()+"/read", adminAToken, nil), http.StatusNotFound)
	teamBToken := login(t, post, emails["teamB"], integrationPassword)
	teamBNotifications := readNotifications(teamBToken)
	var teamBNotificationID uuid.UUID
	for _, item := range teamBNotifications.Notifications {
		if item.EventType == "TASK_ASSIGNED" && item.TaskID != nil && *item.TaskID == taskB.ID {
			teamBNotificationID = item.ID
			break
		}
	}
	if teamBNotificationID == uuid.Nil {
		t.Fatalf("Organization B assignee did not receive task assignment notification: %+v", teamBNotifications)
	}
	requireStatus(t, patch("/api/v1/notifications/"+teamBNotificationID.String()+"/read", adminAToken, nil), http.StatusNotFound)
	markedRead := patch("/api/v1/notifications/"+teamANotificationID.String()+"/read", teamAToken, nil)
	requireStatus(t, markedRead, http.StatusOK)
	if !bytes.Contains(markedRead.recorder.Body.Bytes(), []byte(`"is_read":true`)) {
		t.Fatalf("mark-read response did not confirm the change: %s", markedRead.recorder.Body.String())
	}
	markedAll := patch("/api/v1/notifications/read-all", teamAToken, nil)
	requireStatus(t, markedAll, http.StatusOK)
	if got := readNotifications(teamAToken).UnreadCount; got != 0 {
		t.Fatalf("Team A unread count after marking all read = %d, want 0", got)
	}
	if got := readNotifications(adminAToken).UnreadCount; got < 2 {
		t.Fatalf("Organization Admin notifications were affected by Team A read actions: %d", got)
	}

	requireStatus(t, put(taskPathA, teamAToken, map[string]string{
		"title": "Unauthorized edit", "description": "", "priority": "LOW",
	}), http.StatusForbidden)
	requireStatus(t, post("/api/v1/auth/logout", teamAToken, nil), http.StatusNoContent)
	requireStatus(t, get("/api/v1/auth/me", teamAToken), http.StatusUnauthorized)

	for _, test := range []struct {
		name   string
		method string
		path   string
		body   any
	}{
		{name: "read other organization's project", method: http.MethodGet, path: projectPathB},
		{name: "update other organization's project", method: http.MethodPut, path: projectPathB, body: map[string]string{
			"name": "Compromised", "description": "", "status": "ACTIVE",
		}},
		{name: "archive other organization's project", method: http.MethodDelete, path: projectPathB},
		{name: "read other organization's task", method: http.MethodGet, path: taskPathB},
		{name: "update other organization's task", method: http.MethodPut, path: taskPathB, body: map[string]string{
			"title": "Compromised", "description": "", "priority": "LOW",
		}},
		{name: "delete other organization's task", method: http.MethodDelete, path: taskPathB},
		{name: "update other organization's task status", method: http.MethodPatch, path: taskPathB + "/status", body: map[string]string{
			"status": "COMPLETED",
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			response := callAPI(t, ctx, router, test.method, test.path, adminAToken, test.body)
			requireStatus(t, response, http.StatusNotFound)
			if bytes.Contains(response.recorder.Body.Bytes(), []byte("Project B")) ||
				bytes.Contains(response.recorder.Body.Bytes(), []byte("Task B")) {
				t.Fatalf("cross-tenant response disclosed resource details: %s", response.recorder.Body.String())
			}
		})
	}
	tenantFilteredProjects := get("/api/v1/projects?q=Project", adminAToken)
	requireStatus(t, tenantFilteredProjects, http.StatusOK)
	var projectList struct {
		Projects []struct {
			ID uuid.UUID `json:"id"`
		} `json:"projects"`
	}
	if err := json.Unmarshal(tenantFilteredProjects.recorder.Body.Bytes(), &projectList); err != nil {
		t.Fatalf("decode tenant project list: %v", err)
	}
	projectIDs := make(map[uuid.UUID]bool, len(projectList.Projects))
	for _, project := range projectList.Projects {
		projectIDs[project.ID] = true
	}
	if len(projectList.Projects) != 2 || !projectIDs[projectA.ID] || !projectIDs[managerCreatedProject.ID] {
		t.Fatalf("Organization A project list leaked other-tenant projects: %+v", projectList.Projects)
	}
	type managerDashboardMetrics struct {
		ManagedProjects            int `json:"managed_projects"`
		TasksAssignedToTeamMembers int `json:"tasks_assigned_to_team_members"`
		OverdueTasks               int `json:"overdue_tasks"`
		PendingTasks               int `json:"pending_tasks"`
		ProjectProgress            []struct {
			ID uuid.UUID `json:"id"`
		} `json:"project_progress"`
	}
	type managerDashboardResponse struct {
		ProjectManager managerDashboardMetrics `json:"project_manager"`
	}

	baselineManagerDashboard := get("/api/v1/dashboard", projectManagerToken)
	requireStatus(t, baselineManagerDashboard, http.StatusOK)
	var baselineDashboard managerDashboardResponse
	if err := json.Unmarshal(baselineManagerDashboard.recorder.Body.Bytes(), &baselineDashboard); err != nil {
		t.Fatalf("decode baseline Project Manager dashboard: %v", err)
	}

	managerA2Response := post("/api/v1/organization/users", adminAToken, map[string]string{
		"name":      "Project Manager A2",
		"email":     emails["managerA2"],
		"password":  integrationPassword,
		"role_code": auth.RoleProjectManager,
	})
	requireStatus(t, managerA2Response, http.StatusCreated)
	var managerA2 struct {
		User integrationUser `json:"user"`
	}
	if err := json.Unmarshal(managerA2Response.recorder.Body.Bytes(), &managerA2); err != nil {
		t.Fatalf("decode second Organization A Project Manager: %v", err)
	}
	otherManagerProject := createProject(t, post, adminAToken, "Other Manager Project", &managerA2.User.ID)
	otherManagerProjectPath := "/api/v1/projects/" + otherManagerProject.ID.String()
	requireStatus(t, post(otherManagerProjectPath+"/members", adminAToken, map[string]string{
		"user_id": teamA.ID.String(),
	}), http.StatusCreated)
	otherManagerTask := createTask(t, post, adminAToken, otherManagerProject.ID, teamA.ID, "Other Manager Task")

	managerProjectList := get("/api/v1/projects", projectManagerToken)
	requireStatus(t, managerProjectList, http.StatusOK)
	var managerProjects struct {
		Projects []struct {
			ID uuid.UUID `json:"id"`
		} `json:"projects"`
		Total int `json:"total"`
	}
	if err := json.Unmarshal(managerProjectList.recorder.Body.Bytes(), &managerProjects); err != nil {
		t.Fatalf("decode Project Manager project list: %v", err)
	}
	managerListedProjectIDs := make(map[uuid.UUID]bool, len(managerProjects.Projects))
	for _, item := range managerProjects.Projects {
		managerListedProjectIDs[item.ID] = true
	}
	if managerProjects.Total != 2 ||
		!managerListedProjectIDs[projectA.ID] ||
		!managerListedProjectIDs[managerCreatedProject.ID] ||
		managerListedProjectIDs[otherManagerProject.ID] {
		t.Fatalf("Project Manager project list included projects outside their assignments: %+v", managerProjects)
	}

	managerTaskList := get("/api/v1/tasks", projectManagerToken)
	requireStatus(t, managerTaskList, http.StatusOK)
	var managerTasks struct {
		Tasks []struct {
			ID        uuid.UUID `json:"id"`
			ProjectID uuid.UUID `json:"project_id"`
		} `json:"tasks"`
	}
	if err := json.Unmarshal(managerTaskList.recorder.Body.Bytes(), &managerTasks); err != nil {
		t.Fatalf("decode Project Manager task list: %v", err)
	}
	for _, item := range managerTasks.Tasks {
		if item.ID == otherManagerTask.ID ||
			(item.ProjectID != projectA.ID && item.ProjectID != managerCreatedProject.ID) {
			t.Fatalf("Project Manager task list included a task outside their projects: %+v", managerTasks.Tasks)
		}
	}

	managerDashboard := get("/api/v1/dashboard", projectManagerToken)
	requireStatus(t, managerDashboard, http.StatusOK)
	var managerDashboardData managerDashboardResponse
	if err := json.Unmarshal(managerDashboard.recorder.Body.Bytes(), &managerDashboardData); err != nil {
		t.Fatalf("decode Project Manager dashboard: %v", err)
	}
	managerProjectIDs := make(map[uuid.UUID]bool, len(managerDashboardData.ProjectManager.ProjectProgress))
	for _, item := range managerDashboardData.ProjectManager.ProjectProgress {
		managerProjectIDs[item.ID] = true
	}
	if baselineDashboard.ProjectManager.ManagedProjects != 2 ||
		managerDashboardData.ProjectManager.ManagedProjects != baselineDashboard.ProjectManager.ManagedProjects ||
		managerDashboardData.ProjectManager.TasksAssignedToTeamMembers != baselineDashboard.ProjectManager.TasksAssignedToTeamMembers ||
		managerDashboardData.ProjectManager.OverdueTasks != baselineDashboard.ProjectManager.OverdueTasks ||
		managerDashboardData.ProjectManager.PendingTasks != baselineDashboard.ProjectManager.PendingTasks ||
		!managerProjectIDs[projectA.ID] ||
		!managerProjectIDs[managerCreatedProject.ID] ||
		managerProjectIDs[otherManagerProject.ID] {
		t.Fatalf(
			"Project Manager dashboard changed after another manager's project/task was added: before=%+v after=%+v",
			baselineDashboard.ProjectManager,
			managerDashboardData.ProjectManager,
		)
	}
	stillPrivateProject, err := client.Project.Query().
		Where(project.IDEQ(projectB.ID), project.TenantIDEQ(adminB.TenantID)).
		Only(ctx)
	if err != nil || stillPrivateProject.Name != "Project B" {
		t.Fatalf("cross-tenant requests changed Project B: project=%+v error=%v", stillPrivateProject, err)
	}
	stillPrivateTask, err := client.Task.Query().
		Where(taskModel.IDEQ(taskB.ID), taskModel.TenantIDEQ(adminB.TenantID)).
		Only(ctx)
	if err != nil || stillPrivateTask.Title != "Task B" {
		t.Fatalf("cross-tenant requests changed Task B: task=%+v error=%v", stillPrivateTask, err)
	}
	teamBMembership, err := client.Membership.Query().
		Where(membership.TenantIDEQ(adminB.TenantID), membership.UserIDEQ(teamB.ID)).
		Only(ctx)
	if err != nil {
		t.Fatalf("load Organization B project membership: %v", err)
	}
	if _, err := client.Task.Create().
		SetTenantID(adminA.TenantID).
		SetProjectID(projectA.ID).
		SetAssignedMembershipID(teamBMembership.ID).
		SetTitle("Invalid cross-tenant assignment").
		Save(ctx); !sqlgraph.IsConstraintError(err) {
		t.Fatalf("database error for cross-tenant task assignment = %v, want foreign-key constraint failure", err)
	}

	requireStatus(t, deleteRequest(taskPathA, adminAToken), http.StatusNoContent)
	requireStatus(t, get(taskPathA, adminAToken), http.StatusNotFound)
	requireStatus(t, deleteRequest(projectPathA+"/members/"+teamA.ID.String(), adminAToken), http.StatusNoContent)
	requireStatus(t, deleteRequest(projectPathA, adminAToken), http.StatusNoContent)
	requireStatus(t, deleteRequest(projectPathB, adminBToken), http.StatusNoContent)

	adminUser, err := client.User.Query().Where(user.EmailEQ(emails["adminA"])).Only(ctx)
	if err != nil {
		t.Fatalf("read registration password hash: %v", err)
	}
	if adminUser.PasswordHash == integrationPassword || adminUser.PasswordHash == "" {
		t.Fatal("registration did not persist a password hash")
	}
}

type registeredOrganization struct {
	UserID   uuid.UUID
	TenantID uuid.UUID
}

type integrationUser struct {
	ID uuid.UUID `json:"id"`
}

type integrationProject struct {
	ID              uuid.UUID         `json:"id"`
	ProjectManagers []integrationUser `json:"project_managers"`
}

type integrationTask struct {
	ID      uuid.UUID `json:"id"`
	Status  string    `json:"status"`
	DueDate string    `json:"due_date"`
}

func integrationRouter(t *testing.T, client *ent.Client) *gin.Engine {
	t.Helper()
	manager, err := token.NewManager(
		[]byte("integration-test-secret-key-at-least-32-bytes"),
		"projectsphere-integration-test",
		10*time.Minute,
	)
	if err != nil {
		t.Fatalf("create test JWT manager: %v", err)
	}
	authentication := authService.New(authRepository.New(client), manager)
	authorizer := projectAuthorization.New(client)
	router := gin.New()
	router.Use(gin.Recovery())
	authRoutes.RegisterAuth(router, authHandler.New(authentication), authentication)
	orgRoutes.Register(router, orgHandler.New(orgService.New(orgRepository.New(client))), authentication)
	projectRoutes.Register(
		router,
		projectHandler.New(projectService.New(projectRepository.New(client), authorizer)),
		authentication,
		authorizer,
	)
	taskRoutes.Register(
		router,
		taskHandler.New(taskService.New(taskRepository.New(client), authorizer)),
		authentication,
		authorizer,
	)
	commentRoutes.Register(
		router,
		commentHandler.New(commentService.New(commentRepository.New(client), authorizer)),
		authentication,
		authorizer,
	)
	fileStorage, err := storage.NewLocal(t.TempDir())
	if err != nil {
		t.Fatalf("create integration attachment storage: %v", err)
	}
	attachmentAPIService := attachmentService.New(
		attachmentRepository.New(client),
		authorizer,
		fileStorage,
		1024,
		map[string]struct{}{
			"application/pdf": {},
			"image/jpeg":      {},
			"image/png":       {},
			"text/plain":      {},
		},
	)
	attachmentRoutes.Register(
		router,
		attachmentHandler.New(attachmentAPIService, 1024),
		authentication,
		authorizer,
	)
	dashboardRoutes.Register(
		router,
		dashboardHandler.New(dashboardService.New(dashboardRepository.New(client), authorizer)),
		authentication,
	)
	notificationRoutes.Register(
		router,
		notificationHandler.New(notificationService.New(notificationRepository.New(client))),
		authentication,
	)
	auditHandler := auditAPI.NewHandler(auditAPI.New(client))
	auditAPI.RegisterTenant(router, auditHandler, authentication)
	auditAPI.RegisterPlatform(router, auditHandler, authentication)
	return router
}

func callAPI(
	t *testing.T,
	ctx context.Context,
	router *gin.Engine,
	method, path, bearer string,
	payload any,
) *integrationResponse {
	t.Helper()
	var body []byte
	if payload != nil {
		var err error
		body, err = json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal %s %s request: %v", method, path, err)
		}
	}
	request, err := http.NewRequestWithContext(ctx, method, path, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("create %s %s request: %v", method, path, err)
	}
	if payload != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	if bearer != "" {
		request.Header.Set("Authorization", "Bearer "+bearer)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return &integrationResponse{recorder: recorder}
}

func callMultipartAPI(
	t *testing.T,
	ctx context.Context,
	router *gin.Engine,
	path string,
	bearer string,
	filename string,
	content []byte,
) *integrationResponse {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	file, err := writer.CreateFormFile("file", filename)
	if err != nil {
		t.Fatalf("create multipart attachment field: %v", err)
	}
	if _, err := file.Write(content); err != nil {
		t.Fatalf("write multipart attachment: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("finish multipart attachment: %v", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, path, &body)
	if err != nil {
		t.Fatalf("create multipart request: %v", err)
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	if bearer != "" {
		request.Header.Set("Authorization", "Bearer "+bearer)
	}
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	return &integrationResponse{recorder: recorder}
}

func requireStatus(t *testing.T, response *integrationResponse, expected int) {
	t.Helper()
	if response.recorder.Code != expected {
		t.Fatalf("status = %d, want %d; body: %s", response.recorder.Code, expected, response.recorder.Body.String())
	}
}

func registerOrganization(
	t *testing.T,
	post func(string, string, any) *integrationResponse,
	name, email string,
) registeredOrganization {
	t.Helper()
	response := post("/api/v1/auth/register", "", map[string]string{
		"organization_name": name,
		"admin_name":        "Organization Admin",
		"email":             email,
		"password":          integrationPassword,
	})
	requireStatus(t, response, http.StatusCreated)
	var result struct {
		User struct {
			ID       uuid.UUID `json:"id"`
			TenantID uuid.UUID `json:"tenant_id"`
		} `json:"user"`
	}
	if err := json.Unmarshal(response.recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode registration response: %v", err)
	}
	if result.User.ID == uuid.Nil || result.User.TenantID == uuid.Nil {
		t.Fatalf("registration returned incomplete identity: %+v", result.User)
	}
	return registeredOrganization{UserID: result.User.ID, TenantID: result.User.TenantID}
}

func login(
	t *testing.T,
	post func(string, string, any) *integrationResponse,
	email, password string,
) string {
	t.Helper()
	response := post("/api/v1/auth/login", "", map[string]string{"email": email, "password": password})
	requireStatus(t, response, http.StatusOK)
	var result struct {
		AccessToken string `json:"access_token"`
		User        struct {
			Role string `json:"role"`
		} `json:"user"`
	}
	if err := json.Unmarshal(response.recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	if result.AccessToken == "" {
		t.Fatal("login response did not include an access token")
	}
	return result.AccessToken
}

func createOrganizationUser(
	t *testing.T,
	post func(string, string, any) *integrationResponse,
	bearer, email, name string,
) integrationUser {
	t.Helper()
	response := post("/api/v1/organization/users", bearer, map[string]string{
		"name": name, "email": email, "password": integrationPassword, "role_code": auth.RoleTeamMember,
	})
	requireStatus(t, response, http.StatusCreated)
	var result struct {
		User integrationUser `json:"user"`
	}
	if err := json.Unmarshal(response.recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode organization user response: %v", err)
	}
	if result.User.ID == uuid.Nil {
		t.Fatal("user creation returned an empty user ID")
	}
	return result.User
}

func createProject(
	t *testing.T,
	post func(string, string, any) *integrationResponse,
	bearer, name string,
	projectManagerID *uuid.UUID,
) integrationProject {
	t.Helper()
	body := map[string]any{
		"name": name, "description": name + " description",
	}
	if projectManagerID != nil {
		body["project_manager_id"] = projectManagerID.String()
	}
	response := post("/api/v1/projects", bearer, body)
	requireStatus(t, response, http.StatusCreated)
	var result struct {
		Project integrationProject `json:"project"`
	}
	if err := json.Unmarshal(response.recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode project response: %v", err)
	}
	if result.Project.ID == uuid.Nil {
		t.Fatal("project creation returned an empty project ID")
	}
	return result.Project
}

func createTask(
	t *testing.T,
	post func(string, string, any) *integrationResponse,
	bearer string,
	projectID, assigneeID uuid.UUID,
	title string,
) integrationTask {
	t.Helper()
	response := post("/api/v1/tasks", bearer, map[string]string{
		"project_id": projectID.String(), "title": title, "description": title + " description",
		"assigned_user_id": assigneeID.String(),
		"due_date":         time.Now().UTC().AddDate(0, 0, -1).Format("2006-01-02"),
	})
	requireStatus(t, response, http.StatusCreated)
	var result struct {
		Task integrationTask `json:"task"`
	}
	if err := json.Unmarshal(response.recorder.Body.Bytes(), &result); err != nil {
		t.Fatalf("decode task response: %v", err)
	}
	if result.Task.ID == uuid.Nil || result.Task.Status != "TODO" {
		t.Fatalf("task creation returned unexpected task: %+v", result.Task)
	}
	return result.Task
}

func cleanupIntegrationFixtures(
	t *testing.T,
	db *sql.DB,
	tenantIDs []uuid.UUID,
	emails map[string]string,
) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	allTenantIDs := append([]uuid.UUID(nil), tenantIDs...)
	seenTenants := make(map[uuid.UUID]struct{}, len(tenantIDs))
	for _, tenantID := range tenantIDs {
		seenTenants[tenantID] = struct{}{}
	}
	for _, email := range emails {
		var tenantID uuid.UUID
		err := db.QueryRowContext(ctx, `
			SELECT m.tenant_id
			FROM memberships m
			JOIN users u ON u.id = m.user_id
			WHERE u.email = $1
		`, email).Scan(&tenantID)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			t.Errorf("find integration tenant for %s cleanup: %v", email, err)
			continue
		}
		if _, exists := seenTenants[tenantID]; !exists {
			allTenantIDs = append(allTenantIDs, tenantID)
			seenTenants[tenantID] = struct{}{}
		}
	}
	for _, tenantID := range allTenantIDs {
		for _, statement := range []string{
			`DELETE FROM "auth_sessions" WHERE "user_id" IN (
				SELECT "user_id" FROM "memberships" WHERE "tenant_id" = $1
			)`,
			`DELETE FROM "comments" WHERE "tenant_id" = $1`,
			`DELETE FROM "attachments" WHERE "tenant_id" = $1`,
			`DELETE FROM "notifications" WHERE "tenant_id" = $1`,
			`DELETE FROM "audit_logs" WHERE "tenant_id" = $1`,
			`DELETE FROM "tasks" WHERE "tenant_id" = $1`,
			`DELETE FROM "project_members" WHERE "tenant_id" = $1`,
			`DELETE FROM "projects" WHERE "tenant_id" = $1`,
			`DELETE FROM "role_permissions" WHERE "tenant_id" = $1`,
			`DELETE FROM "memberships" WHERE "tenant_id" = $1`,
			`DELETE FROM "roles" WHERE "tenant_id" = $1`,
			`DELETE FROM "tenants" WHERE "id" = $1`,
		} {
			if _, err := db.ExecContext(ctx, statement, tenantID); err != nil {
				t.Errorf("clean tenant %s integration fixtures: %v", tenantID, err)
				break
			}
		}
	}
	for _, email := range emails {
		if _, err := db.ExecContext(ctx, `
			DELETE FROM "auth_sessions"
			WHERE "user_id" IN (SELECT "id" FROM "users" WHERE "email" = $1)
		`, email); err != nil {
			t.Errorf("clean sessions for %s: %v", email, err)
			continue
		}
		if _, err := db.ExecContext(ctx, `DELETE FROM "users" WHERE "email" = $1`, email); err != nil {
			t.Errorf("clean integration user %s: %v", email, err)
		}
	}
}

func upperASCII(value string) string {
	result := []byte(value)
	for i, character := range result {
		if character >= 'a' && character <= 'z' {
			result[i] = character - ('a' - 'A')
		}
	}
	return string(result)
}
