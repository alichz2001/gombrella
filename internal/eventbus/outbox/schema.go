// Package outbox writes events to a module's transactional outbox table in the
// same database transaction as the business write.
package outbox

import (
	"fmt"

	wsql "github.com/ThreeDotsLabs/watermill-sql/v4/pkg/sql"
)

// OutboxTopic is the watermill topic every outbox row is published under; the
// event's real topic travels in the eventbus.HeaderTopic header.
const OutboxTopic = "outbox"

// SchemaAdapter is watermill's PostgreSQL schema with the messages table at
// "<source>"."outbox". InitSchema creates the tables at startup.
func SchemaAdapter(source string) wsql.SchemaAdapter {
	return wsql.DefaultPostgreSQLSchema{
		GenerateMessagesTableName: func(string) string { return fmt.Sprintf(`%q.%q`, source, "outbox") },
		// The payload is binary proto, which the default JSON column rejects.
		GeneratePayloadType: func(string) string { return "BYTEA" },
	}
}

// OffsetsAdapter is watermill's PostgreSQL offsets adapter with the offsets
// table at "<source>"."outbox_offsets".
func OffsetsAdapter(source string) wsql.OffsetsAdapter {
	return wsql.DefaultPostgreSQLOffsetsAdapter{
		GenerateMessagesOffsetsTableName: func(string) string { return fmt.Sprintf(`%q.%q`, source, "outbox_offsets") },
	}
}
