package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"entgo.io/ent/dialect/sql/sqlgraph"
	"github.com/google/uuid"
	"projectsphere/backend/ent"
	attachmentmodel "projectsphere/backend/ent/attachment"
	auditlogmodel "projectsphere/backend/ent/auditlog"
	"projectsphere/backend/ent/membership"
	"projectsphere/backend/ent/project"
	taskmodel "projectsphere/backend/ent/task"
	"projectsphere/backend/ent/tenant"
	"projectsphere/backend/ent/user"
	auditrepo "projectsphere/backend/internal/audit"
	"projectsphere/backend/internal/auth"
)

type Repository struct {
	client *ent.Client
}

type AttachmentRecord struct {
	Attachment *ent.Attachment
	Uploader   *ent.User
}

func New(client *ent.Client) *Repository {
	return &Repository{client: client}
}

func (r *Repository) ListAttachments(
	ctx context.Context,
	tenantID uuid.UUID,
	taskID uuid.UUID,
) ([]*AttachmentRecord, error) {
	if err := r.requireActiveTenant(ctx, tenantID); err != nil {
		return nil, err
	}
	items, err := r.client.Attachment.Query().
		Where(
			attachmentmodel.TenantIDEQ(tenantID),
			attachmentmodel.TaskIDEQ(taskID),
			attachmentmodel.HasTaskWith(
				taskmodel.IDEQ(taskID),
				taskmodel.TenantIDEQ(tenantID),
				taskmodel.HasProjectWith(project.TenantIDEQ(tenantID)),
			),
		).
		WithUploadedBy(func(query *ent.MembershipQuery) {
			query.WithUser()
		}).
		Order(ent.Asc(attachmentmodel.FieldCreatedAt), ent.Asc(attachmentmodel.FieldID)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("list tenant task attachments: %w", err)
	}
	records := make([]*AttachmentRecord, 0, len(items))
	for _, item := range items {
		records = append(records, attachmentRecord(item))
	}
	return records, nil
}

func (r *Repository) CreateAttachment(
	ctx context.Context,
	tenantID uuid.UUID,
	userID uuid.UUID,
	taskID uuid.UUID,
	originalFilename string,
	contentType string,
	sizeBytes int64,
	storageKey string,
) (result *AttachmentRecord, err error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin attachment creation: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
				err = errors.Join(err, fmt.Errorf("rollback attachment creation: %w", rollbackErr))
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
		return nil, fmt.Errorf("verify organization for attachment creation: %w", err)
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
		return nil, fmt.Errorf("find tenant task for attachment creation: %w", err)
	}
	uploaderMembership, err := tx.Membership.Query().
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
		return nil, fmt.Errorf("find active attachment uploader membership: %w", err)
	}

	created, err := tx.Attachment.Create().
		SetTenant(organization).
		SetTask(task).
		SetUploadedBy(uploaderMembership).
		SetOriginalFilename(originalFilename).
		SetContentType(contentType).
		SetSizeBytes(sizeBytes).
		SetStoragePath(storageKey).
		Save(ctx)
	if err != nil {
		if sqlgraph.IsConstraintError(err) {
			return nil, auth.ErrConflict
		}
		return nil, fmt.Errorf("write task attachment metadata: %w", err)
	}
	created.Edges.Task = task
	created.Edges.Tenant = organization
	created.Edges.UploadedBy = uploaderMembership
	if err := auditrepo.RecordTenantEventTxForUser(
		ctx, tx, tenantID, userID, "attachment_uploaded",
		auditlogmodel.EntityTypeATTACHMENT, created.ID,
	); err != nil {
		return nil, err
	}
	result = attachmentRecord(created)
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit attachment creation: %w", err)
	}
	committed = true
	return result, nil
}

func (r *Repository) GetAttachment(
	ctx context.Context,
	tenantID uuid.UUID,
	taskID uuid.UUID,
	attachmentID uuid.UUID,
) (*AttachmentRecord, error) {
	if err := r.requireActiveTenant(ctx, tenantID); err != nil {
		return nil, err
	}
	item, err := r.client.Attachment.Query().
		Where(
			attachmentmodel.IDEQ(attachmentID),
			attachmentmodel.TenantIDEQ(tenantID),
			attachmentmodel.TaskIDEQ(taskID),
			attachmentmodel.HasTaskWith(
				taskmodel.IDEQ(taskID),
				taskmodel.TenantIDEQ(tenantID),
				taskmodel.HasProjectWith(project.TenantIDEQ(tenantID)),
			),
		).
		WithUploadedBy(func(query *ent.MembershipQuery) {
			query.WithUser()
		}).
		Only(ctx)
	if ent.IsNotFound(err) {
		return nil, auth.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find tenant task attachment: %w", err)
	}
	return attachmentRecord(item), nil
}

func (r *Repository) requireActiveTenant(ctx context.Context, tenantID uuid.UUID) error {
	if _, err := r.client.Tenant.Query().
		Where(tenant.IDEQ(tenantID), tenant.StatusEQ(tenant.StatusACTIVE)).
		Only(ctx); ent.IsNotFound(err) {
		return auth.ErrNotFound
	} else if err != nil {
		return fmt.Errorf("verify active organization for attachments: %w", err)
	}
	return nil
}

func attachmentRecord(item *ent.Attachment) *AttachmentRecord {
	record := &AttachmentRecord{Attachment: item}
	if item.Edges.UploadedBy != nil {
		record.Uploader = item.Edges.UploadedBy.Edges.User
	}
	return record
}
