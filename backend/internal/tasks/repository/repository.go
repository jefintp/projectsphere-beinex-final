package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql/sqlgraph"
	"projectsphere/backend/ent"
	auditlogmodel "projectsphere/backend/ent/auditlog"
	"projectsphere/backend/ent/membership"
	"projectsphere/backend/ent/predicate"
	"projectsphere/backend/ent/project"
	projectmember "projectsphere/backend/ent/projectmember"
	taskmodel "projectsphere/backend/ent/task"
	"projectsphere/backend/ent/tenant"
	"projectsphere/backend/ent/user"
	auditrepo "projectsphere/backend/internal/audit"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/authorization"
	notificationrepo "projectsphere/backend/internal/notifications/repository"

	notificationmodel "projectsphere/backend/ent/notification"

	"github.com/google/uuid"
)

type Repository struct {
	client *ent.Client
}

type TaskRecord struct {
	Task       *ent.Task
	Assignee   *ent.User
	AssigneeID *uuid.UUID
	Creator    *ent.User
}

type TaskFilters struct {
	Search         string
	ProjectID      *uuid.UUID
	Status         string
	Priority       string
	AssignedUserID *uuid.UUID
	DueAfter       *time.Time
	DueBefore      *time.Time
	SortBy         string
	SortOrder      string
	Offset         int
	Limit          int
}

func New(client *ent.Client) *Repository {
	return &Repository{client: client}
}

func (r *Repository) CreateTask(
	ctx context.Context,
	tenantID uuid.UUID,
	creatorUserID uuid.UUID,
	projectID uuid.UUID,
	assignedUserID *uuid.UUID,
	title string,
	description string,
	priority string,
	dueDate *time.Time,
) (result *TaskRecord, err error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin task creation: %w", err)
	}
	committed := false
	defer rollbackUnlessCommitted(tx, &committed, &err, "task creation")()

	activeTenant, err := tx.Tenant.Query().
		Where(tenant.IDEQ(tenantID), tenant.StatusEQ(tenant.StatusACTIVE)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("verify organization for task creation: %w", err)
	}
	projectEntity, err := tx.Project.Query().
		Where(project.IDEQ(projectID), project.TenantIDEQ(tenantID)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find tenant project for task creation: %w", err)
	}
	if projectEntity.Status == project.StatusARCHIVED {
		return nil, auth.ErrArchivedProject
	}
	creator, err := activeMembership(ctx, tx, tenantID, creatorUserID)
	if err != nil {
		return nil, err
	}

	var assignee *ent.Membership
	if assignedUserID != nil {
		assignee, err = activeMembership(ctx, tx, tenantID, *assignedUserID)
		if err != nil {
			return nil, err
		}
		if err := requireActiveProjectMember(ctx, tx, tenantID, projectID, assignee.ID); err != nil {
			return nil, err
		}
	}

	builder := tx.Task.Create().
		SetTenant(activeTenant).
		SetProject(projectEntity).
		SetCreatedBy(creator).
		SetTitle(title).
		SetDescription(description).
		SetPriority(taskmodel.Priority(priority))
	if dueDate != nil {
		builder.SetDueDate(*dueDate)
	}
	if assignee != nil {
		builder.SetAssignee(assignee)
	}
	created, err := builder.Save(ctx)
	if err != nil {
		return nil, writeError(err)
	}
	created.Edges.CreatedBy = creator
	if assignee != nil {
		created.Edges.Assignee = assignee
		if err := notificationrepo.CreateForMemberships(
			ctx,
			tx,
			tenantID,
			creatorUserID,
			notificationmodel.EventTypeTASK_ASSIGNED,
			fmt.Sprintf("You were assigned task %q.", created.Title),
			&created.ID,
			nil,
			assignee.ID,
		); err != nil {
			return nil, err
		}
	}
	result = taskRecord(created)
	if actorUserID, ok := auditrepo.ActorUserID(ctx); ok {
		if err := auditrepo.RecordTenantEventTxForUser(
			ctx, tx, tenantID, actorUserID, "task_created",
			auditlogmodel.EntityTypeTASK, created.ID,
		); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit task creation: %w", err)
	}
	committed = true
	return result, nil
}

func (r *Repository) ListTasks(
	ctx context.Context,
	scope authorization.TaskScope,
	filters TaskFilters,
) ([]*TaskRecord, int, error) {
	if err := r.requireActiveTenant(ctx, scope.TenantID); err != nil {
		return nil, 0, err
	}
	total, err := r.taskQuery(scope, filters).Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count tenant tasks: %w", err)
	}
	tasks, err := r.taskQuery(scope, filters).
		WithAssignee(func(query *ent.MembershipQuery) {
			query.WithUser()
		}).
		WithCreatedBy(func(query *ent.MembershipQuery) {
			query.WithUser()
		}).
		Order(taskOrder(filters.SortBy, filters.SortOrder), ent.Asc(taskmodel.FieldID)).
		Offset(filters.Offset).
		Limit(filters.Limit).
		All(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("list tenant tasks: %w", err)
	}
	result := make([]*TaskRecord, 0, len(tasks))
	for _, item := range tasks {
		result = append(result, taskRecord(item))
	}
	return result, total, nil
}

func (r *Repository) GetTask(ctx context.Context, tenantID, taskID uuid.UUID) (*TaskRecord, error) {
	if err := r.requireActiveTenant(ctx, tenantID); err != nil {
		return nil, err
	}
	item, err := r.client.Task.Query().
		Where(
			taskmodel.IDEQ(taskID),
			taskmodel.TenantIDEQ(tenantID),
			taskmodel.HasProjectWith(project.TenantIDEQ(tenantID)),
		).
		WithAssignee(func(query *ent.MembershipQuery) {
			query.WithUser()
		}).
		WithCreatedBy(func(query *ent.MembershipQuery) {
			query.WithUser()
		}).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get tenant task: %w", err)
	}
	return taskRecord(item), nil
}

func (r *Repository) UpdateTask(
	ctx context.Context,
	tenantID uuid.UUID,
	taskID uuid.UUID,
	title string,
	description string,
	priority string,
	dueDate *time.Time,
) (result *TaskRecord, err error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin task update: %w", err)
	}
	committed := false
	defer rollbackUnlessCommitted(tx, &committed, &err, "task update")()

	if err := requireActiveTenant(ctx, tx, tenantID); err != nil {
		return nil, err
	}
	builder := tx.Task.Update().
		Where(
			taskmodel.IDEQ(taskID),
			taskmodel.TenantIDEQ(tenantID),
			taskmodel.HasProjectWith(project.TenantIDEQ(tenantID)),
		).
		SetTitle(title).
		SetDescription(description).
		SetPriority(taskmodel.Priority(priority))
	if dueDate == nil {
		builder.ClearDueDate()
	} else {
		builder.SetDueDate(*dueDate)
	}
	updated, err := builder.Save(ctx)
	if err != nil {
		return nil, writeError(err)
	}
	if updated != 1 {
		return nil, auth.ErrNotFound
	}
	if actorUserID, ok := auditrepo.ActorUserID(ctx); ok {
		if err := auditrepo.RecordTenantEventTxForUser(
			ctx, tx, tenantID, actorUserID, "task_updated",
			auditlogmodel.EntityTypeTASK, taskID,
		); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit task update: %w", err)
	}
	committed = true
	return r.GetTask(ctx, tenantID, taskID)
}

func (r *Repository) DeleteTask(ctx context.Context, tenantID, taskID uuid.UUID) (err error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin task deletion: %w", err)
	}
	committed := false
	defer rollbackUnlessCommitted(tx, &committed, &err, "task deletion")()

	if err := requireActiveTenant(ctx, tx, tenantID); err != nil {
		return err
	}
	deleted, err := tx.Task.Delete().
		Where(
			taskmodel.IDEQ(taskID),
			taskmodel.TenantIDEQ(tenantID),
			taskmodel.HasProjectWith(project.TenantIDEQ(tenantID)),
		).
		Exec(ctx)
	if err != nil {
		if sqlgraph.IsConstraintError(err) {
			return auth.ErrTaskHasDependents
		}
		return fmt.Errorf("delete tenant task: %w", err)
	}
	if deleted != 1 {
		return auth.ErrNotFound
	}
	if actorUserID, ok := auditrepo.ActorUserID(ctx); ok {
		if err := auditrepo.RecordTenantEventTxForUser(
			ctx, tx, tenantID, actorUserID, "task_deleted",
			auditlogmodel.EntityTypeTASK, taskID,
		); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit task deletion: %w", err)
	}
	committed = true
	return nil
}

func (r *Repository) AssignTask(
	ctx context.Context,
	tenantID uuid.UUID,
	actorUserID uuid.UUID,
	taskID uuid.UUID,
	assignedUserID uuid.UUID,
) (*TaskRecord, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin task assignment: %w", err)
	}
	committed := false
	defer rollbackUnlessCommitted(tx, &committed, &err, "task assignment")()

	if err := requireActiveTenant(ctx, tx, tenantID); err != nil {
		return nil, err
	}
	taskEntity, err := tx.Task.Query().
		Where(
			taskmodel.IDEQ(taskID),
			taskmodel.TenantIDEQ(tenantID),
			taskmodel.HasProjectWith(project.TenantIDEQ(tenantID)),
		).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find tenant task for assignment: %w", err)
	}
	assignee, err := activeMembership(ctx, tx, tenantID, assignedUserID)
	if err != nil {
		return nil, err
	}
	if err := requireActiveProjectMember(ctx, tx, tenantID, taskEntity.ProjectID, assignee.ID); err != nil {
		return nil, err
	}
	previousAssigneeID := taskEntity.AssignedMembershipID
	_, err = tx.Task.UpdateOneID(taskID).
		Where(taskmodel.TenantIDEQ(tenantID)).
		SetAssignee(assignee).
		Save(ctx)
	if err != nil {
		return nil, writeError(err)
	}
	if previousAssigneeID == nil || *previousAssigneeID != assignee.ID {
		eventType := notificationmodel.EventTypeTASK_ASSIGNED
		if previousAssigneeID != nil {
			eventType = notificationmodel.EventTypeTASK_REASSIGNED
		}
		if err := notificationrepo.CreateForMemberships(
			ctx,
			tx,
			tenantID,
			actorUserID,
			eventType,
			fmt.Sprintf("You were assigned task %q.", taskEntity.Title),
			&taskEntity.ID,
			nil,
			assignee.ID,
		); err != nil {
			return nil, err
		}
	}
	if actorUserID, ok := auditrepo.ActorUserID(ctx); ok {
		if err := auditrepo.RecordTenantEventTxForUser(
			ctx, tx, tenantID, actorUserID, "task_assigned",
			auditlogmodel.EntityTypeTASK, taskEntity.ID,
		); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit task assignment: %w", err)
	}
	committed = true
	return r.GetTask(ctx, tenantID, taskID)
}

func (r *Repository) UpdateTaskStatus(
	ctx context.Context,
	tenantID uuid.UUID,
	actorUserID uuid.UUID,
	taskID uuid.UUID,
	expectedStatus string,
	nextStatus string,
	teamMemberID *uuid.UUID,
) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin task status update: %w", err)
	}
	committed := false
	defer rollbackUnlessCommitted(tx, &committed, &err, "task status update")()

	if err := requireActiveTenant(ctx, tx, tenantID); err != nil {
		return err
	}
	taskEntity, err := tx.Task.Query().
		Where(
			taskmodel.IDEQ(taskID),
			taskmodel.TenantIDEQ(tenantID),
			taskmodel.HasProjectWith(project.TenantIDEQ(tenantID)),
		).
		Only(ctx)
	if ent.IsNotFound(err) {
		return auth.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("find tenant task for status update: %w", err)
	}
	predicates := []predicate.Task{
		taskmodel.IDEQ(taskID),
		taskmodel.TenantIDEQ(tenantID),
		taskmodel.StatusEQ(taskmodel.Status(expectedStatus)),
		taskmodel.HasProjectWith(project.TenantIDEQ(tenantID)),
	}
	if teamMemberID != nil {
		predicates = append(
			predicates,
			taskmodel.AssignedMembershipIDEQ(*teamMemberID),
			taskmodel.HasProjectWith(project.HasProjectMembersWith(
				projectmember.TenantIDEQ(tenantID),
				projectmember.MembershipIDEQ(*teamMemberID),
				projectmember.StatusEQ(projectmember.StatusACTIVE),
			)),
		)
	}
	updated, err := tx.Task.Update().Where(predicates...).SetStatus(taskmodel.Status(nextStatus)).Save(ctx)
	if err != nil {
		return writeError(err)
	}
	if updated != 1 {
		return auth.ErrTaskStatusConflict
	}
	var recipientIDs []uuid.UUID
	if taskEntity.CreatedByMembershipID != nil {
		recipientIDs = append(recipientIDs, *taskEntity.CreatedByMembershipID)
	}
	if taskEntity.AssignedMembershipID != nil {
		recipientIDs = append(recipientIDs, *taskEntity.AssignedMembershipID)
	}
	if err := notificationrepo.CreateForMemberships(
		ctx,
		tx,
		tenantID,
		actorUserID,
		notificationmodel.EventTypeTASK_STATUS_CHANGED,
		fmt.Sprintf("Task %q status changed from %s to %s.", taskEntity.Title, expectedStatus, nextStatus),
		&taskEntity.ID,
		nil,
		recipientIDs...,
	); err != nil {
		return err
	}
	if actorUserID, ok := auditrepo.ActorUserID(ctx); ok {
		if err := auditrepo.RecordTenantEventTxForUser(
			ctx, tx, tenantID, actorUserID, "task_status_changed",
			auditlogmodel.EntityTypeTASK, taskEntity.ID,
		); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit task status update: %w", err)
	}
	committed = true
	return nil
}

func (r *Repository) taskQuery(
	scope authorization.TaskScope,
	filters TaskFilters,
) *ent.TaskQuery {
	predicates := []predicate.Task{
		taskmodel.TenantIDEQ(scope.TenantID),
		taskmodel.HasProjectWith(project.TenantIDEQ(scope.TenantID)),
	}
	if scope.ProjectManagerMembershipID != nil {
		predicates = append(predicates, taskmodel.HasProjectWith(project.HasProjectMembersWith(
			projectmember.TenantIDEQ(scope.TenantID),
			projectmember.MembershipIDEQ(*scope.ProjectManagerMembershipID),
			projectmember.StatusEQ(projectmember.StatusACTIVE),
		)))
	}
	if scope.MembershipID != nil {
		predicates = append(predicates,
			taskmodel.AssignedMembershipIDEQ(*scope.MembershipID),
			taskmodel.HasProjectWith(project.HasProjectMembersWith(
				projectmember.TenantIDEQ(scope.TenantID),
				projectmember.MembershipIDEQ(*scope.MembershipID),
				projectmember.StatusEQ(projectmember.StatusACTIVE),
			)),
		)
	}
	if filters.ProjectID != nil {
		predicates = append(predicates, taskmodel.ProjectIDEQ(*filters.ProjectID))
	}
	if filters.Status != "" {
		predicates = append(predicates, taskmodel.StatusEQ(taskmodel.Status(filters.Status)))
	}
	if filters.Priority != "" {
		predicates = append(predicates, taskmodel.PriorityEQ(taskmodel.Priority(filters.Priority)))
	}
	if filters.DueAfter != nil {
		predicates = append(predicates, taskmodel.DueDateGTE(*filters.DueAfter))
	}
	if filters.DueBefore != nil {
		predicates = append(predicates, taskmodel.DueDateLTE(*filters.DueBefore))
	}
	if filters.AssignedUserID != nil {
		predicates = append(predicates, taskmodel.HasAssigneeWith(
			membership.UserIDEQ(*filters.AssignedUserID),
			membership.TenantIDEQ(scope.TenantID),
		))
	}
	if search := strings.TrimSpace(filters.Search); search != "" {
		predicates = append(predicates, taskmodel.Or(
			taskmodel.TitleContainsFold(search),
			taskmodel.DescriptionContainsFold(search),
		))
	}
	return r.client.Task.Query().Where(predicates...)
}

func taskOrder(sortBy, sortOrder string) taskmodel.OrderOption {
	field := taskmodel.FieldUpdatedAt
	switch sortBy {
	case "title":
		field = taskmodel.FieldTitle
	case "created_at":
		field = taskmodel.FieldCreatedAt
	case "due_date":
		field = taskmodel.FieldDueDate
	case "status":
		field = taskmodel.FieldStatus
	case "priority":
		field = taskmodel.FieldPriority
	}
	if sortOrder == "asc" {
		return taskmodel.OrderOption(ent.Asc(field))
	}
	return taskmodel.OrderOption(ent.Desc(field))
}

func taskRecord(item *ent.Task) *TaskRecord {
	record := &TaskRecord{Task: item}
	if item.Edges.Assignee != nil {
		record.AssigneeID = &item.Edges.Assignee.UserID
		record.Assignee = item.Edges.Assignee.Edges.User
	}
	if item.Edges.CreatedBy != nil {
		record.Creator = item.Edges.CreatedBy.Edges.User
	}
	return record
}

func activeMembership(ctx context.Context, tx *ent.Tx, tenantID, userID uuid.UUID) (*ent.Membership, error) {
	member, err := tx.Membership.Query().
		Where(
			membership.TenantIDEQ(tenantID),
			membership.UserIDEQ(userID),
			membership.StatusEQ(membership.StatusACTIVE),
			membership.HasUserWith(user.IsActiveEQ(true)),
		).
		WithUser().
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find active task organization membership: %w", err)
	}
	return member, nil
}

func requireActiveProjectMember(
	ctx context.Context,
	tx *ent.Tx,
	tenantID uuid.UUID,
	projectID uuid.UUID,
	membershipID uuid.UUID,
) error {
	exists, err := tx.ProjectMember.Query().
		Where(
			projectmember.TenantIDEQ(tenantID),
			projectmember.ProjectIDEQ(projectID),
			projectmember.MembershipIDEQ(membershipID),
			projectmember.StatusEQ(projectmember.StatusACTIVE),
		).
		Exist(ctx)
	if err != nil {
		return fmt.Errorf("verify active project membership for task assignee: %w", err)
	}
	if !exists {
		return auth.ErrNotFound
	}
	return nil
}

func (r *Repository) requireActiveTenant(ctx context.Context, tenantID uuid.UUID) error {
	if _, err := r.client.Tenant.Query().
		Where(tenant.IDEQ(tenantID), tenant.StatusEQ(tenant.StatusACTIVE)).
		Only(ctx); ent.IsNotFound(err) {
		return auth.ErrNotFound
	} else if err != nil {
		return fmt.Errorf("verify active task organization: %w", err)
	}
	return nil
}

func requireActiveTenant(ctx context.Context, tx *ent.Tx, tenantID uuid.UUID) error {
	if _, err := tx.Tenant.Query().
		Where(tenant.IDEQ(tenantID), tenant.StatusEQ(tenant.StatusACTIVE)).
		Only(ctx); ent.IsNotFound(err) {
		return auth.ErrNotFound
	} else if err != nil {
		return fmt.Errorf("verify active task organization: %w", err)
	}
	return nil
}

func writeError(err error) error {
	if sqlgraph.IsConstraintError(err) {
		return auth.ErrConflict
	}
	return fmt.Errorf("write task management record: %w", err)
}

func rollbackUnlessCommitted(tx *ent.Tx, committed *bool, resultErr *error, operation string) func() {
	return func() {
		if !*committed {
			if err := tx.Rollback(); err != nil {
				*resultErr = errors.Join(*resultErr, fmt.Errorf("rollback %s: %w", operation, err))
			}
		}
	}
}
