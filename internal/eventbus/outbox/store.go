package outbox

import (
	"context"
	"errors"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	wsql "github.com/ThreeDotsLabs/watermill-sql/v4/pkg/sql"
	"github.com/ThreeDotsLabs/watermill/message"

	"github.com/alichz2001/gombrella/internal/eventbus"
)

// ErrNoTx is returned by Store when ctx carries no transaction.
var ErrNoTx = errors.New("outbox: no transaction in context")

// Store writes events to the outbox in the transaction carried by ctx.
type Store interface {
	Store(ctx context.Context, events ...eventbus.Event) error
}

type store struct {
	source string
	logger watermill.LoggerAdapter
}

// NewStore returns a Store writing to "<source>"."outbox".
func NewStore(source string, logger watermill.LoggerAdapter) Store {
	return store{source: source, logger: logger}
}

func (s store) Store(ctx context.Context, events ...eventbus.Event) error {
	tx, ok := TxFromContext(ctx)
	if !ok {
		return ErrNoTx
	}
	if len(events) == 0 {
		return nil
	}
	now := time.Now()
	msgs := make([]*message.Message, 0, len(events))
	for _, ev := range events {
		if err := eventbus.Stamp(ctx, ev, s.source, now); err != nil {
			return err
		}
		msg, err := eventbus.Marshal(ev)
		if err != nil {
			return err
		}
		msg.SetContext(ctx)
		msgs = append(msgs, msg)
	}
	// Watermill binds a publisher to one tx; it holds no resources, so one per call.
	pub, err := wsql.NewPublisher(wsql.TxFromStdSQL(tx), wsql.PublisherConfig{SchemaAdapter: SchemaAdapter(s.source)}, s.logger)
	if err != nil {
		return err
	}
	return pub.Publish(OutboxTopic, msgs...)
}
