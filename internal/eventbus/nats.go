package eventbus

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/ThreeDotsLabs/watermill"
	wmjs "github.com/ThreeDotsLabs/watermill-nats/v2/pkg/jetstream"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// NATSStream is the JetStream stream, and its only subject, for a topic.
// Stream names can't contain dots, so todo.todo.created becomes todo_todo_created.
func NATSStream(topic string) string { return strings.ReplaceAll(topic, ".", "_") }

func natsStreamConfig(topic string) jetstream.StreamConfig {
	name := NATSStream(topic)
	return jetstream.StreamConfig{Name: name, Subjects: []string{name}}
}

func newNATSBus(url string, wl watermill.LoggerAdapter) (*Bus, func(), error) {
	if url == "" {
		return nil, nil, errors.New("events.nats.url is required for the nats driver")
	}
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, nil, fmt.Errorf("eventbus: connect nats: %w", err)
	}
	js, err := jetstream.New(nc)
	if err != nil {
		nc.Close()
		return nil, nil, err
	}
	pub, err := wmjs.NewPublisher(wmjs.PublisherConfig{
		URL:             url,
		Logger:          wl,
		ConfigureStream: natsStreamConfig,
		// JetStream drops a message whose ID it saw recently, so forwarder retries don't duplicate.
		TrackMessageID: true,
	})
	if err != nil {
		nc.Close()
		return nil, nil, err
	}
	var (
		mu   sync.Mutex
		subs []message.Subscriber
	)
	return &Bus{
		Publisher: &streamEnsuringPublisher{Publisher: pub, js: js},
		NewSubscriber: func(group string) (message.Subscriber, error) {
			s, err := wmjs.NewSubscriber(wmjs.SubscriberConfig{
				URL:                 url,
				Logger:              wl,
				ConfigureStream:     natsStreamConfig,
				ResourceInitializer: durableConsumer(group),
			})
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
		nc.Close()
	}, nil
}

// durableConsumer gives each consumer group one durable consumer per topic.
// JetStream keeps its position, so a restarted group resumes after its last
// ack, and replicas of one module share its messages.
func durableConsumer(group string) wmjs.ResourceInitializer {
	return func(ctx context.Context, js jetstream.JetStream, topic string) (jetstream.Consumer, func(context.Context, watermill.LoggerAdapter), error) {
		st, err := js.CreateOrUpdateStream(ctx, natsStreamConfig(topic))
		if err != nil {
			return nil, nil, fmt.Errorf("eventbus: ensure stream %s: %w", NATSStream(topic), err)
		}
		c, err := st.CreateOrUpdateConsumer(ctx, jetstream.ConsumerConfig{
			Durable:   NATSStream(group + "__" + topic),
			AckPolicy: jetstream.AckExplicitPolicy,
		})
		// No closer: deleting the consumer would lose the group's position.
		return c, nil, err
	}
}

// streamEnsuringPublisher creates a topic's stream before its first publish;
// JetStream rejects publishes to a subject no stream covers.
type streamEnsuringPublisher struct {
	message.Publisher
	js    jetstream.JetStream
	ready sync.Map
}

func (p *streamEnsuringPublisher) Publish(topic string, msgs ...*message.Message) error {
	if _, ok := p.ready.Load(topic); !ok {
		if _, err := p.js.CreateOrUpdateStream(context.Background(), natsStreamConfig(topic)); err != nil {
			return fmt.Errorf("eventbus: ensure stream %s: %w", NATSStream(topic), err)
		}
		p.ready.Store(topic, struct{}{})
	}
	return p.Publisher.Publish(topic, msgs...)
}
