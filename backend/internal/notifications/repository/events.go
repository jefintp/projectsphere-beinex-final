package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"projectsphere/backend/ent"
	"projectsphere/backend/ent/membership"
	notificationmodel "projectsphere/backend/ent/notification"
	"projectsphere/backend/ent/user"
)

func CreateForMemberships(
	ctx context.Context,
	tx *ent.Tx,
	tenantID uuid.UUID,
	actorUserID uuid.UUID,
	eventType notificationmodel.EventType,
	message string,
	taskID, projectID *uuid.UUID,
	membershipIDs ...uuid.UUID,
) error {
	uniqueIDs := make(map[uuid.UUID]struct{}, len(membershipIDs))
	ids := make([]uuid.UUID, 0, len(membershipIDs))
	for _, id := range membershipIDs {
		if id == uuid.Nil {
			continue
		}
		if _, exists := uniqueIDs[id]; exists {
			continue
		}
		uniqueIDs[id] = struct{}{}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil
	}

	recipients, err := tx.Membership.Query().
		Where(
			membership.IDIn(ids...),
			membership.TenantIDEQ(tenantID),
			membership.UserIDNEQ(actorUserID),
			membership.StatusEQ(membership.StatusACTIVE),
			membership.HasUserWith(user.IsActiveEQ(true)),
		).
		Order(membership.ByID()).
		All(ctx)
	if err != nil {
		return fmt.Errorf("find notification recipients: %w", err)
	}
	for _, recipient := range recipients {
		if err := CreateInTransaction(ctx, tx, tenantID, recipient, eventType, message, taskID, projectID); err != nil {
			return err
		}
	}
	return nil
}

func CreateInTransaction(
	ctx context.Context,
	tx *ent.Tx,
	tenantID uuid.UUID,
	recipient *ent.Membership,
	eventType notificationmodel.EventType,
	message string,
	taskID, projectID *uuid.UUID,
) error {
	builder := tx.Notification.Create().
		SetTenantID(tenantID).
		SetRecipientID(recipient.ID).
		SetEventType(eventType).
		SetMessage(message)
	if taskID != nil {
		builder.SetTaskID(*taskID)
	}
	if projectID != nil {
		builder.SetProjectID(*projectID)
	}
	if _, err := builder.Save(ctx); err != nil {
		return fmt.Errorf("create %s notification: %w", eventType, err)
	}
	return nil
}
