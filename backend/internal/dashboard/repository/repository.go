package repository

import (
	"context"
	"fmt"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/google/uuid"
	"projectsphere/backend/ent"
	"projectsphere/backend/ent/auditlog"
	"projectsphere/backend/ent/membership"
	"projectsphere/backend/ent/predicate"
	"projectsphere/backend/ent/project"
	"projectsphere/backend/ent/projectmember"
	"projectsphere/backend/ent/role"
	"projectsphere/backend/ent/task"
	"projectsphere/backend/ent/tenant"
	"projectsphere/backend/ent/user"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/authorization"
	"projectsphere/backend/internal/dashboard/dto"
)

const (
	maxRecentActivity  = 5
	maxProjectProgress = 8
	maxUpcomingTasks   = 5
)

type Repository struct {
	client *ent.Client
}

func New(client *ent.Client) *Repository {
	return &Repository{client: client}
}

func (r *Repository) SuperAdminSummary(ctx context.Context) (dto.SuperAdminMetrics, error) {
	active, err := r.client.Tenant.Query().
		Where(tenant.StatusEQ(tenant.StatusACTIVE)).
		Count(ctx)
	if err != nil {
		return dto.SuperAdminMetrics{}, fmt.Errorf("count active organizations: %w", err)
	}
	inactive, err := r.client.Tenant.Query().
		Where(tenant.StatusEQ(tenant.StatusINACTIVE)).
		Count(ctx)
	if err != nil {
		return dto.SuperAdminMetrics{}, fmt.Errorf("count inactive organizations: %w", err)
	}
	return dto.SuperAdminMetrics{
		TotalOrganizations:    active + inactive,
		ActiveOrganizations:   active,
		InactiveOrganizations: inactive,
	}, nil
}

func (r *Repository) OrganizationAdminSummary(
	ctx context.Context,
	tenantID uuid.UUID,
) (dto.OrganizationAdminMetrics, error) {
	users, err := r.client.Membership.Query().
		Where(membership.TenantIDEQ(tenantID)).
		Count(ctx)
	if err != nil {
		return dto.OrganizationAdminMetrics{}, fmt.Errorf("count organization users: %w", err)
	}
	organizationAdmins, err := r.countMembersByRole(ctx, tenantID, auth.RoleOrganizationAdmin)
	if err != nil {
		return dto.OrganizationAdminMetrics{}, fmt.Errorf("count organization admins: %w", err)
	}
	projectManagers, err := r.countMembersByRole(ctx, tenantID, auth.RoleProjectManager)
	if err != nil {
		return dto.OrganizationAdminMetrics{}, fmt.Errorf("count project managers: %w", err)
	}
	teamMembers, err := r.countMembersByRole(ctx, tenantID, auth.RoleTeamMember)
	if err != nil {
		return dto.OrganizationAdminMetrics{}, fmt.Errorf("count team members: %w", err)
	}
	projects, err := r.client.Project.Query().
		Where(project.TenantIDEQ(tenantID)).
		Count(ctx)
	if err != nil {
		return dto.OrganizationAdminMetrics{}, fmt.Errorf("count organization projects: %w", err)
	}
	totalTasks, err := r.countTasks(ctx, tenantID, nil)
	if err != nil {
		return dto.OrganizationAdminMetrics{}, fmt.Errorf("count organization tasks: %w", err)
	}
	completedTasks, err := r.countTasks(ctx, tenantID, nil, task.StatusEQ(task.StatusCOMPLETED))
	if err != nil {
		return dto.OrganizationAdminMetrics{}, fmt.Errorf("count completed organization tasks: %w", err)
	}
	pendingTasks, err := r.countTasks(ctx, tenantID, nil, task.StatusEQ(task.StatusTODO))
	if err != nil {
		return dto.OrganizationAdminMetrics{}, fmt.Errorf("count pending organization tasks: %w", err)
	}
	inProgressTasks, err := r.countTasks(ctx, tenantID, nil, task.StatusEQ(task.StatusIN_PROGRESS))
	if err != nil {
		return dto.OrganizationAdminMetrics{}, fmt.Errorf("count in-progress organization tasks: %w", err)
	}
	overdueTasks, err := r.countTasks(ctx, tenantID, nil,
		task.DueDateLT(utcDate(time.Now())),
		task.StatusNEQ(task.StatusCOMPLETED),
	)
	if err != nil {
		return dto.OrganizationAdminMetrics{}, fmt.Errorf("count overdue organization tasks: %w", err)
	}

	entries, err := r.client.AuditLog.Query().
		Where(auditlog.TenantIDEQ(tenantID)).
		Order(auditlog.ByCreatedAt(sql.OrderDesc())).
		Limit(maxRecentActivity).
		WithActorMembership(func(query *ent.MembershipQuery) {
			query.WithUser()
		}).
		WithActorUser().
		All(ctx)
	if err != nil {
		return dto.OrganizationAdminMetrics{}, fmt.Errorf("load recent organization activity: %w", err)
	}
	activity := make([]dto.Activity, 0, len(entries))
	for _, entry := range entries {
		actorName := "System"
		if entry.Edges.ActorUser != nil {
			actorName = entry.Edges.ActorUser.Name
		} else if entry.Edges.ActorMembership != nil && entry.Edges.ActorMembership.Edges.User != nil {
			actorName = entry.Edges.ActorMembership.Edges.User.Name
		}
		activity = append(activity, dto.Activity{
			Action:     entry.Action,
			EntityType: string(entry.EntityType),
			ActorName:  actorName,
			OccurredAt: entry.CreatedAt,
		})
	}

	return dto.OrganizationAdminMetrics{
		TotalUsers:         users,
		OrganizationAdmins: organizationAdmins,
		ProjectManagers:    projectManagers,
		TeamMembers:        teamMembers,
		TotalProjects:      projects,
		TotalTasks:         totalTasks,
		CompletedTasks:     completedTasks,
		InProgressTasks:    inProgressTasks,
		PendingTasks:       pendingTasks,
		OverdueTasks:       overdueTasks,
		RecentActivity:     activity,
	}, nil
}

func (r *Repository) countMembersByRole(ctx context.Context, tenantID uuid.UUID, roleCode string) (int, error) {
	return r.client.Membership.Query().
		Where(
			membership.TenantIDEQ(tenantID),
			membership.HasRoleWith(
				role.TenantIDEQ(tenantID),
				role.CodeEQ(roleCode),
			),
		).
		Count(ctx)
}

func (r *Repository) ProjectManagerSummary(
	ctx context.Context,
	managerUserID uuid.UUID,
	projectScope authorization.ProjectScope,
	taskScope authorization.TaskScope,
) (dto.ProjectManagerMetrics, error) {
	managedProjectPredicates := projectManagerProjectPredicates(projectScope.TenantID, managerUserID)
	managedProjects, err := r.client.Project.Query().
		Where(managedProjectPredicates...).
		Count(ctx)
	if err != nil {
		return dto.ProjectManagerMetrics{}, fmt.Errorf("count managed projects: %w", err)
	}
	projectRecords, err := r.client.Project.Query().
		Where(managedProjectPredicates...).
		Order(project.ByUpdatedAt(sql.OrderDesc())).
		Limit(maxProjectProgress).
		All(ctx)
	if err != nil {
		return dto.ProjectManagerMetrics{}, fmt.Errorf("load managed project progress: %w", err)
	}
	progress := make([]dto.ProjectProgress, 0, len(projectRecords))
	projectIDs := make([]uuid.UUID, 0, len(projectRecords))
	progressByID := make(map[uuid.UUID]int, len(projectRecords))
	for _, record := range projectRecords {
		projectIDs = append(projectIDs, record.ID)
		progressByID[record.ID] = len(progress)
		progress = append(progress, dto.ProjectProgress{
			ID:   record.ID,
			Name: record.Name,
		})
	}
	if len(projectIDs) > 0 {
		var counts []struct {
			ProjectID uuid.UUID `json:"project_id"`
			Status    string    `json:"status"`
			Count     int       `json:"count"`
		}
		err := r.client.Task.Query().
			Where(
				task.TenantIDEQ(projectScope.TenantID),
				task.ProjectIDIn(projectIDs...),
				task.HasProjectWith(project.TenantIDEQ(projectScope.TenantID)),
			).
			GroupBy(task.FieldProjectID, task.FieldStatus).
			Aggregate(ent.Count()).
			Scan(ctx, &counts)
		if err != nil {
			return dto.ProjectManagerMetrics{}, fmt.Errorf("aggregate project task progress: %w", err)
		}
		for _, count := range counts {
			index, exists := progressByID[count.ProjectID]
			if !exists {
				continue
			}
			progress[index].TotalTasks += count.Count
			if count.Status == string(task.StatusCOMPLETED) {
				progress[index].CompletedTasks += count.Count
			}
		}
		for i := range progress {
			if progress[i].TotalTasks > 0 {
				progress[i].Percent = progress[i].CompletedTasks * 100 / progress[i].TotalTasks
			}
		}
	}

	tasksAssignedToTeamMembers, err := r.countTasks(ctx, taskScope.TenantID, nil,
		task.HasProjectWith(managedProjectPredicates...),
		task.HasAssigneeWith(
			membership.TenantIDEQ(taskScope.TenantID),
			membership.StatusEQ(membership.StatusACTIVE),
			membership.HasRoleWith(
				role.TenantIDEQ(taskScope.TenantID),
				role.CodeEQ(auth.RoleTeamMember),
			),
			membership.HasUserWith(user.IsActiveEQ(true)),
		),
	)
	if err != nil {
		return dto.ProjectManagerMetrics{}, fmt.Errorf("count tasks assigned to team members: %w", err)
	}
	today := utcDate(time.Now())
	overdueTasks, err := r.countTasks(ctx, taskScope.TenantID, nil,
		task.HasProjectWith(managedProjectPredicates...),
		task.DueDateLT(today),
		task.StatusNEQ(task.StatusCOMPLETED),
	)
	if err != nil {
		return dto.ProjectManagerMetrics{}, fmt.Errorf("count overdue tasks: %w", err)
	}
	pendingTasks, err := r.countTasks(
		ctx,
		taskScope.TenantID,
		nil,
		task.HasProjectWith(managedProjectPredicates...),
		task.StatusEQ(task.StatusTODO),
	)
	if err != nil {
		return dto.ProjectManagerMetrics{}, fmt.Errorf("count pending tasks: %w", err)
	}

	return dto.ProjectManagerMetrics{
		ManagedProjects:            managedProjects,
		ProjectProgress:            progress,
		TasksAssignedToTeamMembers: tasksAssignedToTeamMembers,
		OverdueTasks:               overdueTasks,
		PendingTasks:               pendingTasks,
	}, nil
}

func projectManagerProjectPredicates(tenantID, managerUserID uuid.UUID) []predicate.Project {
	managerMembershipPredicates := []predicate.Membership{
		membership.TenantIDEQ(tenantID),
		membership.UserIDEQ(managerUserID),
		membership.StatusEQ(membership.StatusACTIVE),
		membership.HasRoleWith(
			role.TenantIDEQ(tenantID),
			role.CodeEQ(auth.RoleProjectManager),
		),
	}

	return []predicate.Project{
		project.TenantIDEQ(tenantID),
		project.Or(
			project.HasProjectMembersWith(
				projectmember.TenantIDEQ(tenantID),
				projectmember.StatusEQ(projectmember.StatusACTIVE),
				projectmember.HasMembershipWith(managerMembershipPredicates...),
			),
			project.HasCreatedByWith(managerMembershipPredicates...),
		),
	}
}

func (r *Repository) TeamMemberSummary(
	ctx context.Context,
	scope authorization.TaskScope,
) (dto.TeamMemberMetrics, error) {
	assignedTasks, err := r.countTasks(ctx, scope.TenantID, scope.MembershipID)
	if err != nil {
		return dto.TeamMemberMetrics{}, fmt.Errorf("count assigned tasks: %w", err)
	}
	inProgressTasks, err := r.countTasks(ctx, scope.TenantID, scope.MembershipID,
		task.StatusEQ(task.StatusIN_PROGRESS),
	)
	if err != nil {
		return dto.TeamMemberMetrics{}, fmt.Errorf("count tasks in progress: %w", err)
	}
	completedTasks, err := r.countTasks(ctx, scope.TenantID, scope.MembershipID,
		task.StatusEQ(task.StatusCOMPLETED),
	)
	if err != nil {
		return dto.TeamMemberMetrics{}, fmt.Errorf("count completed assigned tasks: %w", err)
	}
	today := utcDate(time.Now())
	overdueTasks, err := r.countTasks(ctx, scope.TenantID, scope.MembershipID,
		task.DueDateLT(today),
		task.StatusNEQ(task.StatusCOMPLETED),
	)
	if err != nil {
		return dto.TeamMemberMetrics{}, fmt.Errorf("count overdue assigned tasks: %w", err)
	}
	deadlineEnd := today.AddDate(0, 0, 7)
	upcomingPredicates := []predicate.Task{
		task.DueDateGTE(today),
		task.DueDateLTE(deadlineEnd),
		task.StatusNEQ(task.StatusCOMPLETED),
	}
	upcomingCount, err := r.countTasks(ctx, scope.TenantID, scope.MembershipID, upcomingPredicates...)
	if err != nil {
		return dto.TeamMemberMetrics{}, fmt.Errorf("count upcoming deadlines: %w", err)
	}
	upcomingTasks, err := scopedTasks(r.client, scope).
		Where(upcomingPredicates...).
		Order(task.ByDueDate(sql.OrderAsc())).
		Limit(maxUpcomingTasks).
		WithProject().
		All(ctx)
	if err != nil {
		return dto.TeamMemberMetrics{}, fmt.Errorf("load upcoming deadlines: %w", err)
	}
	deadlines := make([]dto.UpcomingDeadline, 0, len(upcomingTasks))
	for _, item := range upcomingTasks {
		if item.DueDate == nil || item.Edges.Project == nil {
			continue
		}
		deadlines = append(deadlines, dto.UpcomingDeadline{
			ID:      item.ID,
			Title:   item.Title,
			Project: item.Edges.Project.Name,
			DueDate: item.DueDate.Format("2006-01-02"),
		})
	}

	return dto.TeamMemberMetrics{
		AssignedTasks:         assignedTasks,
		InProgressTasks:       inProgressTasks,
		CompletedTasks:        completedTasks,
		OverdueTasks:          overdueTasks,
		UpcomingDeadlineCount: upcomingCount,
		UpcomingDeadlines:     deadlines,
	}, nil
}

func (r *Repository) countTasks(
	ctx context.Context,
	tenantID uuid.UUID,
	membershipID *uuid.UUID,
	predicates ...predicate.Task,
) (int, error) {
	query := scopedTasks(r.client, authorization.TaskScope{TenantID: tenantID, MembershipID: membershipID})
	if len(predicates) > 0 {
		query = query.Where(predicates...)
	}
	return query.Count(ctx)
}

func scopedTasks(client *ent.Client, scope authorization.TaskScope) *ent.TaskQuery {
	query := client.Task.Query().Where(
		task.TenantIDEQ(scope.TenantID),
		task.HasProjectWith(project.TenantIDEQ(scope.TenantID)),
	)
	if scope.MembershipID != nil {
		query = query.Where(
			task.AssignedMembershipIDEQ(*scope.MembershipID),
			task.HasProjectWith(project.HasProjectMembersWith(
				projectmember.TenantIDEQ(scope.TenantID),
				projectmember.MembershipIDEQ(*scope.MembershipID),
				projectmember.StatusEQ(projectmember.StatusACTIVE),
			)),
		)
	}
	return query
}

func utcDate(now time.Time) time.Time {
	year, month, day := now.UTC().Date()
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}
