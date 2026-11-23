package audit

import (
	"context"
	"encoding/json"
	"fmt"

	platformdb "github.com/diuk-solution/best-fleet/internal/platform/db"
)

// Record inserts one audit row using the caller's DB handle (often a transaction).
func Record(ctx context.Context, q platformdb.DBTX, entry Entry) error {
	if entry.Action == "" {
		return fmt.Errorf("record audit: action is required")
	}
	if entry.EntityType == "" {
		return fmt.Errorf("record audit: entity_type is required")
	}
	if entry.EntityID == "" {
		return fmt.Errorf("record audit: entity_id is required")
	}

	aq, ok := q.(DBTX)
	if !ok {
		return fmt.Errorf("record audit: unsupported db handle")
	}

	_, err := New(aq).InsertAuditLog(ctx, InsertAuditLogParams{
		ActorUserID: entry.ActorUserID,
		ActorLabel:  entry.ActorLabel,
		Action:      entry.Action,
		EntityType:  entry.EntityType,
		EntityID:    entry.EntityID,
		OldValue:    rawPtr(entry.OldValue),
		NewValue:    rawPtr(entry.NewValue),
		Source:      entry.Source,
	})
	if err != nil {
		return fmt.Errorf("record audit: %w", err)
	}
	return nil
}

// ListByEntity returns audit rows for one entity, newest first.
func ListByEntity(ctx context.Context, q platformdb.DBTX, entityType, entityID string) ([]AuditLog, error) {
	aq, ok := q.(DBTX)
	if !ok {
		return nil, fmt.Errorf("list audit by entity: unsupported db handle")
	}

	rows, err := New(aq).ListAuditLogByEntity(ctx, ListAuditLogByEntityParams{
		EntityType: entityType,
		EntityID:   entityID,
	})
	if err != nil {
		return nil, fmt.Errorf("list audit by entity: %w", err)
	}
	return rows, nil
}

func rawPtr(v json.RawMessage) *json.RawMessage {
	if v == nil {
		return nil
	}
	return &v
}
