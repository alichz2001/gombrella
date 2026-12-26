package eventbus

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/ThreeDotsLabs/watermill"
	wsql "github.com/ThreeDotsLabs/watermill-sql/v4/pkg/sql"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/pubsub/gochannel"

	"github.com/alichz2001/gombrella/internal/conf"
)

// Bus is the message transport: one publisher and a subscriber per consumer group.
type Bus struct {
	Publisher     message.Publisher
	NewSubscriber func(group string) (message.Subscriber, error)
}

// NewBus builds the bus for the configured events.driver.
func NewBus(c *conf.Events, d *conf.Data, logger *slog.Logger) (*Bus, func(), error) {
	if c == nil {
		return nil, nil, errors.New("events: config block missing (set events.driver to gochannel, postgres or nats)")
	}
	wl := watermill.NewSlogLogger(logger)
	switch c.GetDriver() {
	case "gochannel":
		ch := gochannel.NewGoChannel(gochannel.Config{}, wl)
		return &Bus{
			Publisher: ch,
			// shortcut: gochannel ignores consumer groups, tests only
			NewSubscriber: func(string) (message.Subscriber, error) { return ch, nil },
		}, func() { _ = ch.Close() }, nil
	case "postgres":
		db, err := sql.Open(d.GetDatabase().GetDriver(), d.GetDatabase().GetSource())
		if err != nil {
			return nil, nil, fmt.Errorf("eventbus: open db: %w", err)
		}
		// The payload is binary proto, which the default JSON column rejects.
		schema := wsql.DefaultPostgreSQLSchema{GeneratePayloadType: func(string) string { return "BYTEA" }}
		// shortcut: bus topic tables auto-created in public; add migrations or move to a broker before prod; these topic tables also grow unbounded
		pub, err := wsql.NewPublisher(wsql.BeginnerFromStdSQL(db), wsql.PublisherConfig{
			SchemaAdapter:        schema,
			AutoInitializeSchema: true,
		}, wl)
		if err != nil {
			_ = db.Close()
			return nil, nil, err
		}
		poll := c.GetPostgres().GetPollInterval().AsDuration()
		var (
			mu   sync.Mutex
			subs []message.Subscriber
		)
		return &Bus{
			Publisher: pub,
			NewSubscriber: func(group string) (message.Subscriber, error) {
				s, err := wsql.NewSubscriber(wsql.BeginnerFromStdSQL(db), wsql.SubscriberConfig{
					SchemaAdapter:    schema,
					OffsetsAdapter:   wsql.DefaultPostgreSQLOffsetsAdapter{},
					ConsumerGroup:    group,
					PollInterval:     poll,
					InitializeSchema: true,
				}, wl)
				if err == nil {
					mu.Lock()
					subs = append(subs, s)
					mu.Unlock()
				}
				return s, err
			},
		}, func() {
			_ = pub.Close()
			mu.Lock()
			defer mu.Unlock()
			for _, s := range subs {
				_ = s.Close()
			}
			_ = db.Close()
		}, nil
	case "nats":
		return newNATSBus(c.GetNats().GetUrl(), wl)
	}
	return nil, nil, fmt.Errorf("events.driver must be gochannel, postgres or nats, got %q", c.GetDriver())
}
