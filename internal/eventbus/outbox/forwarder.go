package outbox

import (
	"database/sql"
	"log/slog"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	wsql "github.com/ThreeDotsLabs/watermill-sql/v4/pkg/sql"
	"github.com/ThreeDotsLabs/watermill/message"

	"github.com/alichz2001/gombrella/internal/eventbus"
)

// shortcut: outbox rows are never pruned after the forwarder acks them, add a job deleting rows below outbox_offsets.offset_acked before prod

// AddForwarder republishes every outbox message to the bus under its
// eventbus.HeaderTopic. Expired messages are acked and dropped; a bus error
// nacks the message so it is redelivered.
func AddForwarder(r *message.Router, source string, sub message.Subscriber, bus message.Publisher, logger *slog.Logger) {
	r.AddConsumerHandler(source+".outbox.forwarder", OutboxTopic, sub, func(msg *message.Message) error {
		if eventbus.Expired(msg, time.Now()) {
			logger.Info("outbox: dropping expired event", "uuid", msg.UUID, "source", source)
			return nil
		}
		topic := msg.Metadata.Get(eventbus.HeaderTopic)
		if topic == "" {
			// Unroutable and never fixable by redelivery; dropping avoids wedging the consumer group.
			logger.Error("outbox: dropping event without topic header", "uuid", msg.UUID, "source", source)
			return nil
		}
		return bus.Publish(topic, msg.Copy())
	})
}

// NewForwarderSubscriber reads the module's outbox as consumer group "forwarder".
// The tables are created up front by InitSchema, not on Subscribe.
func NewForwarderSubscriber(source string, db *sql.DB, poll time.Duration, logger watermill.LoggerAdapter) (message.Subscriber, error) {
	return newSubscriber(source, db, poll, logger)
}

// InitSchema creates "<source>"."outbox" and "<source>"."outbox_offsets" if they
// do not exist. Call it at startup, before any server accepts requests: the
// tx-bound Store cannot create tables. The "<source>" schema itself must exist.
func InitSchema(source string, db *sql.DB, logger watermill.LoggerAdapter) error {
	sub, err := newSubscriber(source, db, 0, logger)
	if err != nil {
		return err
	}
	defer sub.Close()
	return sub.SubscribeInitialize(OutboxTopic)
}

func newSubscriber(source string, db *sql.DB, poll time.Duration, logger watermill.LoggerAdapter) (*wsql.Subscriber, error) {
	return wsql.NewSubscriber(wsql.BeginnerFromStdSQL(db), wsql.SubscriberConfig{
		SchemaAdapter:  SchemaAdapter(source),
		OffsetsAdapter: OffsetsAdapter(source),
		ConsumerGroup:  "forwarder",
		PollInterval:   poll,
	}, logger)
}
