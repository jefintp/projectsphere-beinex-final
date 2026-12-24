package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"projectsphere/backend/ent"
	"projectsphere/backend/ent/task"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/authorization"
	authdto "projectsphere/backend/internal/auth/dto"
	"projectsphere/backend/internal/tasks/dto"
	"projectsphere/backend/internal/tasks/repository"
)

type fakeTaskRepository struct {
	createTenantID uuid.UUID
	createUserID   uuid.UUID
	createCalls    int
	listCalls      int
	listScope      authorization.TaskScope
	listFilters    repository.TaskFilters
	getCalls       int
	record         *repository.TaskRecord
	statusUpdates  int
	nextStatus     string
	statusTenantID uuid.UUID
	statusMemberID *uuid.UUID
}

func (r *fakeTaskRepository) CreateTask(
	_ context.Context,
	tenantID, userID, projectID uuid.UUID,
	_ *uuid.UUID,
	title, description, priority string,
	dueDate *time.Time,
) (*repository.TaskRecord, error) {
	r.createCalls++
	r.createTenantID = tenantID
	r.createUserID = userID
	return &repository.TaskRecord{Task: &ent.Task{
		ID: uuid.New(), TenantID: tenantID, ProjectID: projectID,
		Title: title, Description: description, Priority: task.Priority(priority),
		Status: task.StatusTODO, DueDate: dueDate,
	}}, nil
}

func (r *fakeTaskRepository) ListTasks(
	_ context.Context,
	scope authorization.TaskScope,
	filters repository.TaskFilters,
) ([]*repository.TaskRecord, int, error) {
	r.listCalls++
	r.listScope = scope
	r.listFilters = filters
	return nil, 0, nil
}

func (r *fakeTaskRepository) GetTask(_ context.Context, _, _ uuid.UUID) (*repository.TaskRecord, error) {
	r.getCalls++
	return r.record, nil
}

func (*fakeTaskRepository) UpdateTask(
	context.Context, uuid.UUID, uuid.UUID, string, string, string, *time.Time,
) (*repository.TaskRecord, error) {
	return nil, nil
}

func (*fakeTaskRepository) DeleteTask(context.Context, uuid.UUID, uuid.UUID) error {
	return nil
}

func (*fakeTaskRepository) AssignTask(
	context.Context, uuid.UUID, uuid.UUID, uuid.UUID, uuid.UUID,
) (*repository.TaskRecord, error) {
	return nil, nil
}

func (r *fakeTaskRepository) UpdateTaskStatus(
	_ context.Context,
	tenantID, _, _ uuid.UUID,
	_, nextStatus string,
	memberID *uuid.UUID,
) error {
	r.statusUpdates++
	r.statusTenantID = tenantID
	r.nextStatus = nextStatus
	r.statusMemberID = memberID
	r.record.Task.Status = task.Status(nextStatus)
	return nil
}

type fakeTaskAuthorizer struct {
	scope      authorization.TaskScope
	projectErr error
	taskErr    error
	scopeErr   error
}

func (a fakeTaskAuthorizer) CanAccessProject(context.Context, authdto.Principal, uuid.UUID) error {
	return a.projectErr
}

func (a fakeTaskAuthorizer) CanAccessTask(context.Context, authdto.Principal, uuid.UUID) error {
	return a.taskErr
}

func (a fakeTaskAuthorizer) TaskScopeFor(
	context.Context,
	authdto.Principal,
) (authorization.TaskScope, error) {
	return a.scope, a.scopeErr
}

func TestCreateTaskUsesAuthenticatedTenantAndCreator(t *testing.T) {
	tenantID, userID, projectID := uuid.New(), uuid.New(), uuid.New()
	repo := &fakeTaskRepository{}
	service := New(repo, fakeTaskAuthorizer{scope: authorization.TaskScope{TenantID: tenantID}})

	response, err := service.CreateTask(context.Background(), authdto.Principal{
		UserID: userID, Role: auth.RoleProjectManager, TenantID: &tenantID,
	}, dto.CreateTaskRequest{ProjectID: projectID, Title: "  Ship feature  "})
	if err != nil {
		t.Fatalf("CreateTask() error = %v", err)
	}

	if repo.createTenantID != tenantID || repo.createUserID != userID {
		t.Fatal("task creation did not use tenant and creator from the authenticated principal")
	}
	if response.Title != "Ship feature" || response.Priority != dto.PriorityMedium {
		t.Fatalf("task response has unexpected normalized fields: %+v", response)
	}
}

func TestUpdateTaskStatusDoesNotNotifyWhenStatusIsUnchanged(t *testing.T) {
	tenantID, taskID := uuid.New(), uuid.New()
	repo := &fakeTaskRepository{record: &repository.TaskRecord{Task: &ent.Task{
		ID: taskID, TenantID: tenantID, Status: task.StatusIN_PROGRESS,
	}}}
	service := New(repo, fakeTaskAuthorizer{
		scope: authorization.TaskScope{TenantID: tenantID},
	})

	response, err := service.UpdateTaskStatus(context.Background(), authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleProjectManager, TenantID: &tenantID,
	}, taskID, dto.UpdateTaskStatusRequest{Status: string(task.StatusIN_PROGRESS)})
	if err != nil {
		t.Fatalf("UpdateTaskStatus() error = %v", err)
	}
	if response.Status != string(task.StatusIN_PROGRESS) || repo.statusUpdates != 0 {
		t.Fatalf("unchanged status update returned %+v after %d repository writes", response, repo.statusUpdates)
	}
}

func TestListTasksAppliesValidatedDueDateFilters(t *testing.T) {
	tenantID := uuid.New()
	dueAfter := "2026-07-01"
	dueBefore := "2026-07-31"
	repo := &fakeTaskRepository{}
	service := New(repo, fakeTaskAuthorizer{scope: authorization.TaskScope{TenantID: tenantID}})

	_, err := service.ListTasks(context.Background(), authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleOrganizationAdmin, TenantID: &tenantID,
	}, dto.TaskListQuery{
		DueAfter: &dueAfter, DueBefore: &dueBefore,
	})
	if err != nil {
		t.Fatalf("ListTasks() error = %v", err)
	}
	if repo.listCalls != 1 || repo.listFilters.DueAfter == nil || repo.listFilters.DueBefore == nil {
		t.Fatalf("repository due-date filters = %+v, want both bounds", repo.listFilters)
	}
	if got := repo.listFilters.DueAfter.Format("2006-01-02"); got != dueAfter {
		t.Fatalf("due_after = %q, want %q", got, dueAfter)
	}
	if got := repo.listFilters.DueBefore.Format("2006-01-02"); got != dueBefore {
		t.Fatalf("due_before = %q, want %q", got, dueBefore)
	}
}

func TestProjectManagerTaskListUsesManagedProjectScope(t *testing.T) {
	tenantID := uuid.New()
	membershipID := uuid.New()
	repo := &fakeTaskRepository{}
	service := New(repo, fakeTaskAuthorizer{scope: authorization.TaskScope{
		TenantID: tenantID, ProjectManagerMembershipID: &membershipID,
	}})

	_, err := service.ListTasks(context.Background(), authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleProjectManager, TenantID: &tenantID,
	}, dto.TaskListQuery{})
	if err != nil {
		t.Fatalf("ListTasks() error = %v", err)
	}
	if repo.listScope.TenantID != tenantID || repo.listScope.ProjectManagerMembershipID == nil ||
		*repo.listScope.ProjectManagerMembershipID != membershipID {
		t.Fatal("Project Manager task listing was not scoped to their managed projects")
	}
}

func TestCrossTenantTaskAccessStopsBeforeRepository(t *testing.T) {
	repo := &fakeTaskRepository{}
	service := New(repo, fakeTaskAuthorizer{taskErr: auth.ErrNotFound})
	tenantID := uuid.New()

	_, err := service.GetTask(context.Background(), authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleProjectManager, TenantID: &tenantID,
	}, uuid.New())
	if err != auth.ErrNotFound {
		t.Fatalf("GetTask() error = %v, want not found", err)
	}
	if repo.getCalls != 0 {
		t.Fatal("repository was called after cross-tenant access was denied")
	}
}

func TestTeamMemberCannotCreateTask(t *testing.T) {
	repo := &fakeTaskRepository{}
	tenantID := uuid.New()
	service := New(repo, fakeTaskAuthorizer{})

	_, err := service.CreateTask(context.Background(), authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleTeamMember, TenantID: &tenantID,
	}, dto.CreateTaskRequest{ProjectID: uuid.New(), Title: "Forbidden"})
	if err != auth.ErrForbidden {
		t.Fatalf("CreateTask() error = %v, want forbidden", err)
	}
	if repo.createCalls != 0 {
		t.Fatal("repository was called for a Team Member task creation")
	}
}

func TestTaskManagementRoleMatrix(t *testing.T) {
	tenantID := uuid.New()
	tests := []struct {
		name       string
		role       string
		withTenant bool
		canManage  bool
	}{
		{name: "super admin is platform scoped", role: auth.RoleSuperAdmin, withTenant: true},
		{name: "organization admin", role: auth.RoleOrganizationAdmin, withTenant: true, canManage: true},
		{name: "project manager", role: auth.RoleProjectManager, withTenant: true, canManage: true},
		{name: "team member", role: auth.RoleTeamMember, withTenant: true},
		{name: "missing tenant", role: auth.RoleProjectManager},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			principal := authdto.Principal{Role: test.role}
			if test.withTenant {
				principal.TenantID = &tenantID
			}
			err := canManageTasks(principal)
			if (err == nil) != test.canManage {
				t.Fatalf("canManageTasks() error = %v, canManage = %t", err, test.canManage)
			}
		})
	}
}

func TestTeamMemberCanMoveAssignedTaskToReview(t *testing.T) {
	tenantID, membershipID, taskID := uuid.New(), uuid.New(), uuid.New()
	repo := &fakeTaskRepository{record: &repository.TaskRecord{Task: &ent.Task{
		ID: taskID, TenantID: tenantID, Status: task.StatusIN_PROGRESS,
	}}}
	service := New(repo, fakeTaskAuthorizer{scope: authorization.TaskScope{
		TenantID: tenantID, MembershipID: &membershipID,
	}})

	response, err := service.UpdateTaskStatus(context.Background(), authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleTeamMember, TenantID: &tenantID,
	}, taskID, dto.UpdateTaskStatusRequest{Status: dto.StatusReview})
	if err != nil {
		t.Fatalf("UpdateTaskStatus() error = %v", err)
	}
	if repo.statusUpdates != 1 || repo.statusTenantID != tenantID ||
		repo.statusMemberID == nil || *repo.statusMemberID != membershipID {
		t.Fatal("status update was not scoped to the authenticated tenant and membership")
	}
	if response.Status != dto.StatusReview {
		t.Fatalf("response status = %q, want %q", response.Status, dto.StatusReview)
	}
}

func TestTeamMemberCannotCompleteTask(t *testing.T) {
	tenantID, taskID := uuid.New(), uuid.New()
	repo := &fakeTaskRepository{record: &repository.TaskRecord{Task: &ent.Task{
		ID: taskID, TenantID: tenantID, Status: task.StatusIN_PROGRESS,
	}}}
	service := New(repo, fakeTaskAuthorizer{scope: authorization.TaskScope{
		TenantID: tenantID, MembershipID: ptrUUID(uuid.New()),
	}})

	_, err := service.UpdateTaskStatus(context.Background(), authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleTeamMember, TenantID: &tenantID,
	}, taskID, dto.UpdateTaskStatusRequest{Status: dto.StatusCompleted})
	if err != auth.ErrTaskStatusConflict {
		t.Fatalf("UpdateTaskStatus() error = %v, want status conflict", err)
	}
	if repo.statusUpdates != 0 {
		t.Fatal("repository was called for a disallowed Team Member status transition")
	}
}

func TestTeamMemberStatusUpdateRequiresMembershipScope(t *testing.T) {
	tenantID, taskID := uuid.New(), uuid.New()
	repo := &fakeTaskRepository{record: &repository.TaskRecord{Task: &ent.Task{
		ID: taskID, TenantID: tenantID, Status: task.StatusIN_PROGRESS,
	}}}
	service := New(repo, fakeTaskAuthorizer{scope: authorization.TaskScope{TenantID: tenantID}})

	_, err := service.UpdateTaskStatus(context.Background(), authdto.Principal{
		UserID: uuid.New(), Role: auth.RoleTeamMember, TenantID: &tenantID,
	}, taskID, dto.UpdateTaskStatusRequest{Status: dto.StatusReview})
	if err != auth.ErrForbidden {
		t.Fatalf("UpdateTaskStatus() error = %v, want forbidden", err)
	}
	if repo.statusUpdates != 0 {
		t.Fatal("repository was called without a trusted Team Member membership scope")
	}
}

func ptrUUID(value uuid.UUID) *uuid.UUID {
	return &value
}
