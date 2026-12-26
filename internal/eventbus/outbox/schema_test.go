package outbox

import (
	"fmt"
	"testing"
	"time"

	"github.com/ThreeDotsLabs/watermill"
)

func TestInitSchemaCreatesOutboxTables(t *testing.T) {
	db := openDB(t)
	source := fmt.Sprintf("outbox_init_%d", time.Now().UnixNano())
	if _, err := db.Exec(fmt.Sprintf(`CREATE SCHEMA %q`, source)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = db.Exec(fmt.Sprintf(`DROP SCHEMA %q CASCADE`, source)) })

	// Twice: startup runs it on every boot, so it must be idempotent.
	for range 2 {
		if err := InitSchema(source, db, watermill.NopLogger{}); err != nil {
			t.Fatal(err)
		}
	}

	var payloadType string
	err := db.QueryRow(`SELECT data_type FROM information_schema.columns
		WHERE table_schema = $1 AND table_name = 'outbox' AND column_name = 'payload'`, source).Scan(&payloadType)
	if err != nil {
		t.Fatalf("outbox table missing: %v", err)
	}
	if payloadType != "bytea" {
		t.Fatalf("payload type = %q, want bytea", payloadType)
	}
	var offsets *string
	if err := db.QueryRow(`SELECT to_regclass($1)::text`, fmt.Sprintf(`%q.outbox_offsets`, source)).Scan(&offsets); err != nil || offsets == nil {
		t.Fatalf("outbox_offsets table missing: %v", err)
	}
}
