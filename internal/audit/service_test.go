package audit_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"

	"github.com/diuk-solution/best-fleet/internal/audit"
	platformdb "github.com/diuk-solution/best-fleet/internal/platform/db"
)

func TestRecordWritesRow(t *testing.T) {
	conn := openTestDB(t)
	ctx := context.Background()

	entityID := "vessel-demo-1"
	newValue := json.RawMessage(`{"status":"created"}`)

	err := audit.Record(ctx, conn, audit.Entry{
		ActorLabel: "tester",
		Action:     "create",
		EntityType: "vessel",
		EntityID:   entityID,
		NewValue:   newValue,
		Source:     "test",
	})
	if err != nil {
		t.Fatalf("Record: %v", err)
	}

	rows, err := audit.ListByEntity(ctx, conn, "vessel", entityID)
	if err != nil {
		t.Fatalf("ListByEntity: %v", err)
	}
	if len(rows) == 0 {
		t.Fatal("expected at least one audit row")
	}
	found := false
	for _, row := range rows {
		if row.Action == "create" && row.Source == "test" && row.ActorLabel == "tester" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("inserted audit row not found in ListByEntity")
	}
}

func TestAuditLogRejectsUpdateAndDelete(t *testing.T) {
	conn := openTestDB(t)
	ctx := context.Background()

	entityID := "vessel-demo-mutation"
	if err := audit.Record(ctx, conn, audit.Entry{
		ActorLabel: "tester",
		Action:     "create",
		EntityType: "vessel",
		EntityID:   entityID,
		Source:     "test",
	}); err != nil {
		t.Fatalf("Record: %v", err)
	}

	rows, err := audit.ListByEntity(ctx, conn, "vessel", entityID)
	if err != nil {
		t.Fatalf("ListByEntity: %v", err)
	}
	if len(rows) == 0 {
		t.Fatal("expected an audit row to mutate")
	}
	id := rows[0].ID

	if _, err := conn.ExecContext(ctx, `UPDATE audit_log SET action = 'tampered' WHERE id = $1`, id); err == nil {
		t.Fatal("expected UPDATE on audit_log to fail")
	}
	if _, err := conn.ExecContext(ctx, `DELETE FROM audit_log WHERE id = $1`, id); err == nil {
		t.Fatal("expected DELETE on audit_log to fail")
	}
}

func TestRecordRollsBackWithCallerTx(t *testing.T) {
	conn := openTestDB(t)
	ctx := context.Background()
	entityID := "vessel-demo-rollback"

	rollbackErr := errors.New("force rollback")
	err := platformdb.WithTx(ctx, conn, func(tx *sql.Tx) error {
		if err := audit.Record(ctx, tx, audit.Entry{
			ActorLabel: "tester",
			Action:     "create",
			EntityType: "vessel",
			EntityID:   entityID,
			Source:     "test",
		}); err != nil {
			return err
		}
		return rollbackErr
	})
	if !errors.Is(err, rollbackErr) {
		t.Fatalf("WithTx error = %v, want %v", err, rollbackErr)
	}

	rows, err := audit.ListByEntity(ctx, conn, "vessel", entityID)
	if err != nil {
		t.Fatalf("ListByEntity: %v", err)
	}
	for _, row := range rows {
		if row.Source == "test" && row.Action == "create" {
			t.Fatal("audit row should have rolled back with caller transaction")
		}
	}
}
