package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"entgo.io/ent/dialect/sql/sqlgraph"
	"projectsphere/backend/ent"
	"projectsphere/backend/ent/membership"
	"projectsphere/backend/ent/predicate"
	projectmodel "projectsphere/backend/ent/project"
	"projectsphere/backend/ent/projectmember"
	"projectsphere/backend/ent/tenant"
	"projectsphere/backend/ent/user"
	"projectsphere/backend/internal/auth"
	"projectsphere/backend/internal/auth/authorization"
	"projectsphere/backend/internal/projects/dto"

	"github.com/google/uuid"
)

type Repository struct {
	client *ent.Client
}

type ProjectRecord struct {
	Project *ent.Project
	Creator *ent.User
}

type ProjectMemberRecord struct {
	ProjectMember *ent.ProjectMember
	User          *ent.User
	RoleCode      string
}

type ProjectFilters struct {
	Search    string
	Status    string
	SortBy    string
	SortOrder string
	Offset    int
	Limit     int
}

func New(client *ent.Client) *Repository {
	return &Repository{client: client}
}

func (r *Repository) CreateProject(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
	name string,
	description string,
	status string,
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
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, auth.ErrForbidden
	}
	if err != nil {
		return nil, fmt.Errorf("find active project creator membership: %w", err)
	}

	if status == "" {
		status = dto.StatusPlanned
	}
	builder := tx.Project.Create().
		SetTenant(activeTenant).
		SetCreatedBy(creator).
		SetName(name).
		SetDescription(description).
		SetStatus(projectmodel.Status(status))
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
	result = projectRecord(created)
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
			query.WithUser()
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
	return result, total, nil
}

func (r *Repository) GetProject(ctx context.Context, tenantID, projectID uuid.UUID) (*ProjectRecord, error) {
	if err := r.requireActiveTenant(ctx, tenantID); err != nil {
		return nil, err
	}
	item, err := r.client.Project.Query().
		Where(projectmodel.IDEQ(projectID), projectmodel.TenantIDEQ(tenantID)).
		WithCreatedBy(func(query *ent.MembershipQuery) {
			query.WithUser()
		}).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get tenant project: %w", err)
	}
	return projectRecord(item), nil
}

func (r *Repository) UpdateProject(
	ctx context.Context,
	tenantID uuid.UUID,
	projectID uuid.UUID,
	name string,
	description string,
	status string,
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
		SetStatus(projectmodel.Status(status))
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
	return r.GetProject(ctx, tenantID, projectID)
}

func (r *Repository) ArchiveProject(ctx context.Context, tenantID, projectID uuid.UUID) error {
	if err := r.requireActiveTenant(ctx, tenantID); err != nil {
		return err
	}
	updated, err := r.client.Project.Update().
		Where(projectmodel.IDEQ(projectID), projectmodel.TenantIDEQ(tenantID)).
		SetStatus(projectmodel.StatusARCHIVED).
		Save(ctx)
	if err != nil {
		return writeError(err)
	}
	if updated != 1 {
		return auth.ErrNotFound
	}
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
	if item.Edges.CreatedBy != nil && item.Edges.CreatedBy.Edges.User != nil {
		record.Creator = item.Edges.CreatedBy.Edges.User
	}
	return record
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
