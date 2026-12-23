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
	notificationmodel "projectsphere/backend/ent/notification"
	"projectsphere/backend/ent/predicate"
	projectmodel "projectsphere/backend/ent/project"
	"projectsphere/backend/ent/projectmember"
	"projectsphere/backend/ent/role"
	"projectsphere/backend/ent/tenant"
	"projectsphere/backend/ent/user"
	auditrepo "projectsphere/backend/internal/audit"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/authorization"
	notificationrepo "projectsphere/backend/internal/notifications/repository"
	"projectsphere/backend/internal/projects/dto"

	"github.com/google/uuid"
)

type Repository struct {
	client *ent.Client
}

type ProjectRecord struct {
	Project         *ent.Project
	Creator         *ent.User
	CreatorRole     string
	ProjectManagers []*ent.User
}

type ProjectMemberRecord struct {
	ProjectMember *ent.ProjectMember
	User          *ent.User
	RoleCode      string
}

type EligibleMemberRecord struct {
	User     *ent.User
	RoleCode string
}

type ProjectFilters struct {
	Search    string
	Status    string
	Priority  string
	SortBy    string
	SortOrder string
	Offset    int
	Limit     int
}

type EligibleMemberFilters struct {
	Search string
	Offset int
	Limit  int
}

func New(client *ent.Client) *Repository {
	return &Repository{client: client}
}

func (r *Repository) CreateProject(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
	projectManagerUserID *uuid.UUID,
	name string,
	description string,
	status string,
	priority string,
	startDate *time.Time,
	endDate *time.Time,
) (result *ProjectRecord, err error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin project creation: %w", err)
	}
	committed := false
	defer rollbackUnlessCommitted(tx, &committed, &err, "project creation")()

	activeTenant, err := tx.Tenant.Query().
		Where(tenant.IDEQ(tenantID), tenant.StatusEQ(tenant.StatusACTIVE)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("verify organization for project creation: %w", err)
	}
	creator, err := tx.Membership.Query().
		Where(
			membership.TenantIDEQ(tenantID),
			membership.UserIDEQ(userID),
			membership.StatusEQ(membership.StatusACTIVE),
		).
		WithUser().
		WithRole().
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, auth.ErrForbidden
	}
	if err != nil {
		return nil, fmt.Errorf("find active project creator membership: %w", err)
	}
	if creator.Edges.User == nil || creator.Edges.Role == nil {
		return nil, errors.New("active project creator membership is missing its user or role")
	}
	manager := creator
	if projectManagerUserID != nil {
		manager, err = tx.Membership.Query().
			Where(
				membership.TenantIDEQ(tenantID),
				membership.UserIDEQ(*projectManagerUserID),
				membership.StatusEQ(membership.StatusACTIVE),
				membership.HasRoleWith(
					role.TenantIDEQ(tenantID),
					role.CodeEQ(auth.RoleProjectManager),
				),
				membership.HasUserWith(user.IsActiveEQ(true)),
			).
			WithUser().
			WithRole().
			Only(ctx)
		if ent.IsNotFound(err) {
			return nil, auth.ErrInvalidRole
		}
		if err != nil {
			return nil, fmt.Errorf("find selected project manager membership: %w", err)
		}
		if manager.Edges.User == nil || manager.Edges.Role == nil {
			return nil, errors.New("selected project manager membership is missing its user or role")
		}
	} else if creator.Edges.Role.Code != auth.RoleProjectManager {
		manager = nil
	}

	if status == "" {
		status = dto.StatusPlanned
	}
	if priority == "" {
		priority = dto.PriorityMedium
	}
	builder := tx.Project.Create().
		SetTenant(activeTenant).
		SetCreatedBy(creator).
		SetName(name).
		SetDescription(description).
		SetStatus(projectmodel.Status(status)).
		SetPriority(projectmodel.Priority(priority))
	if startDate != nil {
		builder.SetStartDate(*startDate)
	}
	if endDate != nil {
		builder.SetEndDate(*endDate)
	}
	created, err := builder.Save(ctx)
	if err != nil {
		return nil, writeError(err)
	}
	created.Edges.CreatedBy = creator
	if manager != nil {
		if _, err := tx.ProjectMember.Create().
			SetTenant(activeTenant).
			SetProject(created).
			SetMembership(manager).
			Save(ctx); err != nil {
			return nil, fmt.Errorf("assign project manager: %w", err)
		}
	}
	result = projectRecord(created)
	if manager != nil {
		result.ProjectManagers = []*ent.User{manager.Edges.User}
	}
	if actorUserID, ok := auditrepo.ActorUserID(ctx); ok {
		if err := auditrepo.RecordTenantEventTxForUser(
			ctx, tx, tenantID, actorUserID, "project_created",
			auditlogmodel.EntityTypePROJECT, created.ID,
		); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit project creation: %w", err)
	}
	committed = true
	return result, nil
}

func (r *Repository) ListProjects(
	ctx context.Context,
	scope authorization.ProjectScope,
	filters ProjectFilters,
) ([]*ProjectRecord, int, error) {
	if err := r.requireActiveTenant(ctx, scope.TenantID); err != nil {
		return nil, 0, err
	}
	total, err := r.projectQuery(scope, filters).Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count tenant projects: %w", err)
	}
	projects, err := r.projectQuery(scope, filters).
		WithCreatedBy(func(query *ent.MembershipQuery) {
			query.WithUser().WithRole()
		}).
		Order(projectOrder(filters.SortBy, filters.SortOrder), ent.Asc(projectmodel.FieldID)).
		Offset(filters.Offset).
		Limit(filters.Limit).
		All(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("list tenant projects: %w", err)
	}
	result := make([]*ProjectRecord, 0, len(projects))
	for _, item := range projects {
		result = append(result, projectRecord(item))
	}
	if err := r.loadProjectManagers(ctx, scope.TenantID, result); err != nil {
		return nil, 0, fmt.Errorf("load project managers: %w", err)
	}
	return result, total, nil
}

func (r *Repository) GetProject(ctx context.Context, tenantID, projectID uuid.UUID) (*ProjectRecord, error) {
	if err := r.requireActiveTenant(ctx, tenantID); err != nil {
		return nil, err
	}
	item, err := r.client.Project.Query().
		Where(projectmodel.IDEQ(projectID), projectmodel.TenantIDEQ(tenantID)).
		WithCreatedBy(func(query *ent.MembershipQuery) {
			query.WithUser().WithRole()
		}).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get tenant project: %w", err)
	}
	record := projectRecord(item)
	if err := r.loadProjectManagers(ctx, tenantID, []*ProjectRecord{record}); err != nil {
		return nil, fmt.Errorf("load project managers: %w", err)
	}
	return record, nil
}

func (r *Repository) UpdateProject(
	ctx context.Context,
	tenantID uuid.UUID,
	projectID uuid.UUID,
	name string,
	description string,
	status string,
	priority string,
	startDate *time.Time,
	endDate *time.Time,
) (*ProjectRecord, error) {
	if err := r.requireActiveTenant(ctx, tenantID); err != nil {
		return nil, err
	}
	builder := r.client.Project.Update().
		Where(projectmodel.IDEQ(projectID), projectmodel.TenantIDEQ(tenantID)).
		SetName(name).
		SetDescription(description).
		SetStatus(projectmodel.Status(status)).
		SetPriority(projectmodel.Priority(priority))
	if startDate == nil {
		builder.ClearStartDate()
	} else {
		builder.SetStartDate(*startDate)
	}
	if endDate == nil {
		builder.ClearEndDate()
	} else {
		builder.SetEndDate(*endDate)
	}
	updated, err := builder.Save(ctx)
	if err != nil {
		return nil, writeError(err)
	}
	if updated != 1 {
		return nil, auth.ErrNotFound
	}
	if actorUserID, ok := auditrepo.ActorUserID(ctx); ok {
		if err := auditrepo.RecordTenantEvent(ctx, r.client, tenantID, actorUserID,
			"project_updated", auditlogmodel.EntityTypePROJECT, projectID); err != nil {
			return nil, err
		}
	}
	return r.GetProject(ctx, tenantID, projectID)
}

func (r *Repository) ArchiveProject(ctx context.Context, tenantID, projectID uuid.UUID) (err error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin project archive: %w", err)
	}
	committed := false
	defer rollbackUnlessCommitted(tx, &committed, &err, "project archive")()

	if err := requireActiveTenant(ctx, tx, tenantID); err != nil {
		return err
	}
	updated, err := tx.Project.Update().
		Where(projectmodel.IDEQ(projectID), projectmodel.TenantIDEQ(tenantID)).
		SetStatus(projectmodel.StatusARCHIVED).
		Save(ctx)
	if err != nil {
		return writeError(err)
	}
	if updated != 1 {
		return auth.ErrNotFound
	}
	if actorUserID, ok := auditrepo.ActorUserID(ctx); ok {
		if err := auditrepo.RecordTenantEventTxForUser(
			ctx, tx, tenantID, actorUserID, "project_archived",
			auditlogmodel.EntityTypePROJECT, projectID,
		); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit project archive: %w", err)
	}
	committed = true
	return nil
}

func (r *Repository) ListMembers(
	ctx context.Context,
	tenantID uuid.UUID,
	projectID uuid.UUID,
	offset int,
	limit int,
) ([]*ProjectMemberRecord, int, error) {
	if err := r.requireActiveTenant(ctx, tenantID); err != nil {
		return nil, 0, err
	}
	if _, err := r.client.Project.Query().
		Where(projectmodel.IDEQ(projectID), projectmodel.TenantIDEQ(tenantID)).
		Only(ctx); ent.IsNotFound(err) {
		return nil, 0, auth.ErrNotFound
	} else if err != nil {
		return nil, 0, fmt.Errorf("verify project before listing members: %w", err)
	}
	total, err := r.client.ProjectMember.Query().
		Where(
			projectmember.TenantIDEQ(tenantID),
			projectmember.ProjectIDEQ(projectID),
			projectmember.StatusEQ(projectmember.StatusACTIVE),
		).
		Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count project members: %w", err)
	}
	members, err := r.client.ProjectMember.Query().
		Where(
			projectmember.TenantIDEQ(tenantID),
			projectmember.ProjectIDEQ(projectID),
			projectmember.StatusEQ(projectmember.StatusACTIVE),
		).
		WithMembership(func(query *ent.MembershipQuery) {
			query.WithUser().WithRole()
		}).
		Order(projectmember.ByJoinedAt(), projectmember.ByID()).
		Offset(offset).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("list project members: %w", err)
	}
	result := make([]*ProjectMemberRecord, 0, len(members))
	for _, item := range members {
		record, err := projectMemberRecord(item)
		if err != nil {
			return nil, 0, err
		}
		result = append(result, record)
	}
	return result, total, nil
}

func (r *Repository) ListEligibleMembers(
	ctx context.Context,
	tenantID uuid.UUID,
	projectID uuid.UUID,
	filters EligibleMemberFilters,
) ([]*EligibleMemberRecord, int, error) {
	if err := r.requireActiveTenant(ctx, tenantID); err != nil {
		return nil, 0, err
	}
	projectEntity, err := r.client.Project.Query().
		Where(projectmodel.IDEQ(projectID), projectmodel.TenantIDEQ(tenantID)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, 0, auth.ErrNotFound
	}
	if err != nil {
		return nil, 0, fmt.Errorf("verify project before listing eligible members: %w", err)
	}
	if projectEntity.Status == projectmodel.StatusARCHIVED {
		return nil, 0, auth.ErrArchivedProject
	}

	activeMembers, err := r.client.ProjectMember.Query().
		Where(
			projectmember.TenantIDEQ(tenantID),
			projectmember.ProjectIDEQ(projectID),
			projectmember.StatusEQ(projectmember.StatusACTIVE),
		).
		Select(projectmember.FieldMembershipID).
		All(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("load existing project memberships: %w", err)
	}
	existingMembershipIDs := make([]uuid.UUID, 0, len(activeMembers))
	for _, member := range activeMembers {
		existingMembershipIDs = append(existingMembershipIDs, member.MembershipID)
	}

	query := r.client.Membership.Query().Where(
		membership.TenantIDEQ(tenantID),
		membership.StatusEQ(membership.StatusACTIVE),
		membership.HasRoleWith(role.TenantIDEQ(tenantID)),
		membership.HasUserWith(user.IsActiveEQ(true)),
	)
	if len(existingMembershipIDs) > 0 {
		query = query.Where(membership.IDNotIn(existingMembershipIDs...))
	}
	if search := strings.TrimSpace(filters.Search); search != "" {
		query = query.Where(membership.HasUserWith(user.Or(
			user.NameContainsFold(search),
			user.EmailContainsFold(search),
		)))
	}
	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("count eligible project members: %w", err)
	}
	eligible, err := query.
		WithUser().
		WithRole().
		Order(membership.ByJoinedAt(), membership.ByID()).
		Offset(filters.Offset).
		Limit(filters.Limit).
		All(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("list eligible project members: %w", err)
	}
	result := make([]*EligibleMemberRecord, 0, len(eligible))
	for _, member := range eligible {
		if member.Edges.User == nil || member.Edges.Role == nil {
			return nil, 0, errors.New("eligible membership is missing its user or role relation")
		}
		result = append(result, &EligibleMemberRecord{
			User:     member.Edges.User,
			RoleCode: member.Edges.Role.Code,
		})
	}
	return result, total, nil
}

func (r *Repository) AddMember(
	ctx context.Context,
	tenantID uuid.UUID,
	projectID uuid.UUID,
	userID uuid.UUID,
) (result *ProjectMemberRecord, err error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin project member addition: %w", err)
	}
	committed := false
	defer rollbackUnlessCommitted(tx, &committed, &err, "project member addition")()

	if err := requireActiveTenant(ctx, tx, tenantID); err != nil {
		return nil, err
	}
	projectEntity, err := tx.Project.Query().
		Where(projectmodel.IDEQ(projectID), projectmodel.TenantIDEQ(tenantID)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find project for member addition: %w", err)
	}
	if projectEntity.Status == projectmodel.StatusARCHIVED {
		return nil, auth.ErrArchivedProject
	}
	member, err := tx.Membership.Query().
		Where(
			membership.TenantIDEQ(tenantID),
			membership.UserIDEQ(userID),
			membership.StatusEQ(membership.StatusACTIVE),
			membership.HasUserWith(user.IsActiveEQ(true)),
		).
		WithUser().
		WithRole().
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find active tenant membership for project: %w", err)
	}
	existing, err := tx.ProjectMember.Query().
		Where(
			projectmember.TenantIDEQ(tenantID),
			projectmember.ProjectIDEQ(projectID),
			projectmember.MembershipIDEQ(member.ID),
		).
		Only(ctx)
	if err != nil && !ent.IsNotFound(err) {
		return nil, fmt.Errorf("check existing project membership: %w", err)
	}
	if existing != nil && existing.Status == projectmember.StatusACTIVE {
		return nil, auth.ErrProjectMemberConflict
	}
	var projectMember *ent.ProjectMember
	if existing != nil {
		projectMember, err = tx.ProjectMember.UpdateOneID(existing.ID).
			Where(projectmember.TenantIDEQ(tenantID), projectmember.ProjectIDEQ(projectID)).
			SetStatus(projectmember.StatusACTIVE).
			SetJoinedAt(time.Now().UTC()).
			Save(ctx)
	} else {
		projectMember, err = tx.ProjectMember.Create().
			SetTenantID(tenantID).
			SetProject(projectEntity).
			SetMembership(member).
			Save(ctx)
	}
	if err != nil {
		if sqlgraph.IsConstraintError(err) {
			return nil, auth.ErrProjectMemberConflict
		}
		return nil, writeError(err)
	}
	projectMember.Edges.Membership = member
	result, err = projectMemberRecord(projectMember)
	if err != nil {
		return nil, err
	}
	if err := notificationrepo.CreateInTransaction(
		ctx,
		tx,
		tenantID,
		member,
		notificationmodel.EventTypePROJECT_MEMBER_ADDED,
		fmt.Sprintf("You were added to project %q.", projectEntity.Name),
		nil,
		&projectEntity.ID,
	); err != nil {
		return nil, err
	}
	if actorUserID, ok := auditrepo.ActorUserID(ctx); ok {
		if err := auditrepo.RecordTenantEventTxForUser(
			ctx, tx, tenantID, actorUserID, "project_member_added",
			auditlogmodel.EntityTypePROJECT_MEMBER, projectMember.ID,
		); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit project member addition: %w", err)
	}
	committed = true
	return result, nil
}

func (r *Repository) RemoveMember(
	ctx context.Context,
	tenantID uuid.UUID,
	projectID uuid.UUID,
	userID uuid.UUID,
) error {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return fmt.Errorf("begin project member removal: %w", err)
	}
	committed := false
	defer rollbackUnlessCommitted(tx, &committed, &err, "project member removal")()

	if err := requireActiveTenant(ctx, tx, tenantID); err != nil {
		return err
	}
	member, err := tx.ProjectMember.Query().
		Where(
			projectmember.TenantIDEQ(tenantID),
			projectmember.ProjectIDEQ(projectID),
			projectmember.HasMembershipWith(
				membership.TenantIDEQ(tenantID),
				membership.UserIDEQ(userID),
			),
		).
		Only(ctx)
	if ent.IsNotFound(err) {
		return auth.ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("find project membership for removal: %w", err)
	}
	if _, err := tx.ProjectMember.UpdateOneID(member.ID).
		Where(projectmember.TenantIDEQ(tenantID), projectmember.ProjectIDEQ(projectID)).
		SetStatus(projectmember.StatusINACTIVE).
		Save(ctx); err != nil {
		return writeError(err)
	}
	if actorUserID, ok := auditrepo.ActorUserID(ctx); ok {
		if err := auditrepo.RecordTenantEventTxForUser(
			ctx, tx, tenantID, actorUserID, "project_member_removed",
			auditlogmodel.EntityTypePROJECT_MEMBER, member.ID,
		); err != nil {
			return err
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit project member removal: %w", err)
	}
	committed = true
	return nil
}

func (r *Repository) projectQuery(
	scope authorization.ProjectScope,
	filters ProjectFilters,
) *ent.ProjectQuery {
	predicates := []predicate.Project{projectmodel.TenantIDEQ(scope.TenantID)}
	if scope.MembershipID != nil {
		predicates = append(predicates, projectmodel.HasProjectMembersWith(
			projectmember.TenantIDEQ(scope.TenantID),
			projectmember.MembershipIDEQ(*scope.MembershipID),
			projectmember.StatusEQ(projectmember.StatusACTIVE),
		))
	}
	if filters.Status != "" {
		predicates = append(predicates, projectmodel.StatusEQ(projectmodel.Status(filters.Status)))
	}
	if filters.Priority != "" {
		predicates = append(predicates, projectmodel.PriorityEQ(projectmodel.Priority(filters.Priority)))
	}
	if search := strings.TrimSpace(filters.Search); search != "" {
		predicates = append(predicates, projectmodel.Or(
			projectmodel.NameContainsFold(search),
			projectmodel.DescriptionContainsFold(search),
		))
	}
	return r.client.Project.Query().Where(predicates...)
}

func projectOrder(sortBy, sortOrder string) projectmodel.OrderOption {
	descending := sortOrder == "desc"
	var field string
	switch sortBy {
	case "name":
		field = projectmodel.FieldName
	case "created_at":
		field = projectmodel.FieldCreatedAt
	case "start_date":
		field = projectmodel.FieldStartDate
	case "priority":
		field = projectmodel.FieldPriority
	default:
		field = projectmodel.FieldUpdatedAt
	}
	if descending {
		return projectmodel.OrderOption(ent.Desc(field))
	}
	return projectmodel.OrderOption(ent.Asc(field))
}

func projectRecord(item *ent.Project) *ProjectRecord {
	record := &ProjectRecord{Project: item}
	if item.Edges.CreatedBy != nil && item.Edges.CreatedBy.Edges.Role != nil {
		record.CreatorRole = item.Edges.CreatedBy.Edges.Role.Code
	}
	if item.Edges.CreatedBy != nil && item.Edges.CreatedBy.Edges.User != nil {
		record.Creator = item.Edges.CreatedBy.Edges.User
	}
	return record
}

func (r *Repository) loadProjectManagers(
	ctx context.Context,
	tenantID uuid.UUID,
	records []*ProjectRecord,
) error {
	if len(records) == 0 {
		return nil
	}
	recordsByProjectID := make(map[uuid.UUID]*ProjectRecord, len(records))
	projectIDs := make([]uuid.UUID, 0, len(records))
	for _, record := range records {
		recordsByProjectID[record.Project.ID] = record
		projectIDs = append(projectIDs, record.Project.ID)
	}
	members, err := r.client.ProjectMember.Query().
		Where(
			projectmember.TenantIDEQ(tenantID),
			projectmember.ProjectIDIn(projectIDs...),
			projectmember.StatusEQ(projectmember.StatusACTIVE),
			projectmember.HasMembershipWith(
				membership.TenantIDEQ(tenantID),
				membership.StatusEQ(membership.StatusACTIVE),
				membership.HasRoleWith(
					role.TenantIDEQ(tenantID),
					role.CodeEQ(auth.RoleProjectManager),
				),
				membership.HasUserWith(user.IsActiveEQ(true)),
			),
		).
		WithMembership(func(query *ent.MembershipQuery) {
			query.WithUser()
		}).
		Order(projectmember.ByJoinedAt(), projectmember.ByID()).
		All(ctx)
	if err != nil {
		return fmt.Errorf("query active project managers: %w", err)
	}
	for _, member := range members {
		record, exists := recordsByProjectID[member.ProjectID]
		if !exists || member.Edges.Membership == nil || member.Edges.Membership.Edges.User == nil {
			return errors.New("project manager membership is missing its project or user relation")
		}
		record.ProjectManagers = append(record.ProjectManagers, member.Edges.Membership.Edges.User)
	}
	return nil
}

func projectMemberRecord(item *ent.ProjectMember) (*ProjectMemberRecord, error) {
	if item.Edges.Membership == nil ||
		item.Edges.Membership.Edges.User == nil ||
		item.Edges.Membership.Edges.Role == nil {
		return nil, errors.New("project membership is missing its user or role relation")
	}
	return &ProjectMemberRecord{
		ProjectMember: item,
		User:          item.Edges.Membership.Edges.User,
		RoleCode:      item.Edges.Membership.Edges.Role.Code,
	}, nil
}

func (r *Repository) requireActiveTenant(ctx context.Context, tenantID uuid.UUID) error {
	if _, err := r.client.Tenant.Query().
		Where(tenant.IDEQ(tenantID), tenant.StatusEQ(tenant.StatusACTIVE)).
		Only(ctx); ent.IsNotFound(err) {
		return auth.ErrNotFound
	} else if err != nil {
		return fmt.Errorf("verify active project organization: %w", err)
	}
	return nil
}

func requireActiveTenant(ctx context.Context, tx *ent.Tx, tenantID uuid.UUID) error {
	if _, err := tx.Tenant.Query().
		Where(tenant.IDEQ(tenantID), tenant.StatusEQ(tenant.StatusACTIVE)).
		Only(ctx); ent.IsNotFound(err) {
		return auth.ErrNotFound
	} else if err != nil {
		return fmt.Errorf("verify active project organization: %w", err)
	}
	return nil
}

func writeError(err error) error {
	if sqlgraph.IsConstraintError(err) {
		return auth.ErrConflict
	}
	return fmt.Errorf("write project management record: %w", err)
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
