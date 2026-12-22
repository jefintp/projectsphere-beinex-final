package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"entgo.io/ent/dialect/sql/sqlgraph"
	"github.com/google/uuid"
	"projectsphere/backend/ent"
	auditlogmodel "projectsphere/backend/ent/auditlog"
	commentmodel "projectsphere/backend/ent/comment"
	"projectsphere/backend/ent/membership"
	notificationmodel "projectsphere/backend/ent/notification"
	"projectsphere/backend/ent/project"
	taskmodel "projectsphere/backend/ent/task"
	"projectsphere/backend/ent/tenant"
	"projectsphere/backend/ent/user"
	auditrepo "projectsphere/backend/internal/audit"
	"projectsphere/backend/internal/auth"
	notificationrepo "projectsphere/backend/internal/notifications/repository"
)

type Repository struct {
	client *ent.Client
}

type CommentRecord struct {
	Comment *ent.Comment
	Author  *ent.User
}

func New(client *ent.Client) *Repository {
	return &Repository{client: client}
}

func (r *Repository) ListComments(
	ctx context.Context,
	tenantID uuid.UUID,
	taskID uuid.UUID,
) ([]*CommentRecord, error) {
	if err := r.requireActiveTenant(ctx, tenantID); err != nil {
		return nil, err
	}
	items, err := r.client.Comment.Query().
		Where(
			commentmodel.TenantIDEQ(tenantID),
			commentmodel.TaskIDEQ(taskID),
			commentmodel.HasTaskWith(
				taskmodel.IDEQ(taskID),
				taskmodel.TenantIDEQ(tenantID),
				taskmodel.HasProjectWith(project.TenantIDEQ(tenantID)),
			),
		).
		WithAuthor(func(query *ent.MembershipQuery) {
			query.WithUser()
		}).
		Order(ent.Asc(commentmodel.FieldCreatedAt), ent.Asc(commentmodel.FieldID)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list tenant task comments: %w", err)
	}
	records := make([]*CommentRecord, 0, len(items))
	for _, item := range items {
		records = append(records, commentRecord(item))
	}
	return records, nil
}

func (r *Repository) CreateComment(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
	taskID uuid.UUID,
	content string,
) (result *CommentRecord, err error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin comment creation: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
				err = errors.Join(err, fmt.Errorf("rollback comment creation: %w", rollbackErr))
			}
		}
	}()

	organization, err := tx.Tenant.Query().
		Where(tenant.IDEQ(tenantID), tenant.StatusEQ(tenant.StatusACTIVE)).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("verify organization for comment creation: %w", err)
	}
	task, err := tx.Task.Query().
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
		return nil, fmt.Errorf("find tenant task for comment creation: %w", err)
	}
	author, err := tx.Membership.Query().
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
		return nil, fmt.Errorf("find active comment author membership: %w", err)
	}
	created, err := tx.Comment.Create().
		SetTenant(organization).
		SetTask(task).
		SetAuthor(author).
		SetContent(content).
		Save(ctx)
	if err != nil {
		return nil, writeError(err)
	}
	created.Edges.Author = author
	created.Edges.Task = task
	created.Edges.Tenant = organization
	var recipientIDs []uuid.UUID
	if task.CreatedByMembershipID != nil {
		recipientIDs = append(recipientIDs, *task.CreatedByMembershipID)
	}
	if task.AssignedMembershipID != nil {
		recipientIDs = append(recipientIDs, *task.AssignedMembershipID)
	}
	if err := notificationrepo.CreateForMemberships(
		ctx,
		tx,
		tenantID,
		userID,
		notificationmodel.EventTypeTASK_COMMENTED,
		fmt.Sprintf("New comment on task %q.", task.Title),
		&task.ID,
		nil,
		recipientIDs...,
	); err != nil {
		return nil, err
	}
	result = commentRecord(created)
	if err := auditrepo.RecordTenantEventTxForUser(
		ctx, tx, tenantID, userID, "comment_created",
		auditlogmodel.EntityTypeCOMMENT, created.ID,
	); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit comment creation: %w", err)
	}
	committed = true
	return result, nil
}

func (r *Repository) requireActiveTenant(ctx context.Context, tenantID uuid.UUID) error {
	if _, err := r.client.Tenant.Query().
		Where(tenant.IDEQ(tenantID), tenant.StatusEQ(tenant.StatusACTIVE)).
		Only(ctx); ent.IsNotFound(err) {
		return auth.ErrNotFound
	} else if err != nil {
		return fmt.Errorf("verify active organization for comments: %w", err)
	}
	return nil
}

func commentRecord(item *ent.Comment) *CommentRecord {
	record := &CommentRecord{Comment: item}
	if item.Edges.Author != nil {
		record.Author = item.Edges.Author.Edges.User
	}
	return record
}

func writeError(err error) error {
	if sqlgraph.IsConstraintError(err) {
		return auth.ErrCommentConflict
	}
	return fmt.Errorf("write task comment: %w", err)
}
