package dto

import (
	"time"

	"github.com/google/uuid"
)

type Response struct {
	Role              string                    `json:"role"`
	SuperAdmin        *SuperAdminMetrics        `json:"super_admin,omitempty"`
	OrganizationAdmin *OrganizationAdminMetrics `json:"organization_admin,omitempty"`
	ProjectManager    *ProjectManagerMetrics    `json:"project_manager,omitempty"`
	TeamMember        *TeamMemberMetrics        `json:"team_member,omitempty"`
}

type SuperAdminMetrics struct {
	TotalOrganizations    int `json:"total_organizations"`
	ActiveOrganizations   int `json:"active_organizations"`
	InactiveOrganizations int `json:"inactive_organizations"`
}

type OrganizationAdminMetrics struct {
	TotalUsers         int        `json:"total_users"`
	OrganizationAdmins int        `json:"organization_admins"`
	ProjectManagers    int        `json:"project_managers"`
	TeamMembers        int        `json:"team_members"`
	TotalProjects      int        `json:"total_projects"`
	TotalTasks         int        `json:"total_tasks"`
	CompletedTasks     int        `json:"completed_tasks"`
	InProgressTasks    int        `json:"in_progress_tasks"`
	PendingTasks       int        `json:"pending_tasks"`
	OverdueTasks       int        `json:"overdue_tasks"`
	RecentActivity     []Activity `json:"recent_activity"`
}

type Activity struct {
	Action     string    `json:"action"`
	EntityType string    `json:"entity_type"`
	ActorName  string    `json:"actor_name"`
	OccurredAt time.Time `json:"occurred_at"`
}

type ProjectManagerMetrics struct {
	ManagedProjects            int               `json:"managed_projects"`
	ProjectProgress            []ProjectProgress `json:"project_progress"`
	TasksAssignedToTeamMembers int               `json:"tasks_assigned_to_team_members"`
	OverdueTasks               int               `json:"overdue_tasks"`
	PendingTasks               int               `json:"pending_tasks"`
}

type ProjectProgress struct {
	ID             uuid.UUID `json:"id"`
	Name           string    `json:"name"`
	TotalTasks     int       `json:"total_tasks"`
	CompletedTasks int       `json:"completed_tasks"`
	Percent        int       `json:"percent"`
}

type TeamMemberMetrics struct {
	AssignedTasks         int                `json:"assigned_tasks"`
	InProgressTasks       int                `json:"in_progress_tasks"`
	CompletedTasks        int                `json:"completed_tasks"`
	OverdueTasks          int                `json:"overdue_tasks"`
	UpcomingDeadlineCount int                `json:"upcoming_deadline_count"`
	UpcomingDeadlines     []UpcomingDeadline `json:"upcoming_deadlines"`
}

type UpcomingDeadline struct {
	ID      uuid.UUID `json:"id"`
	Title   string    `json:"title"`
	Project string    `json:"project"`
	DueDate string    `json:"due_date"`
}
