// Command eventbench measures the throughput of the event bus (-driver postgres
// or nats): direct publish, single consumer group, fan-out to several groups,
// and the full outbox path (tx write -> forwarder -> bus -> consumer).
//
// It writes to a new database next to the one in -db (eventbench_<unix>), so it
// never touches application tables, and keeps it for inspection unless -drop
// is set. The -db user needs CREATEDB; the outbox is PostgreSQL for every driver.
//
// With -driver nats it deletes and recreates the todo_todo_created stream on
// -nats, so point it at a NATS server you don't need data from (-reset confirms
// deleting a non-empty stream).
//
//	go run ./cmd/eventbench -db "$DATABASE_SOURCE" -n 20000
//	go run ./cmd/eventbench -db "$DATABASE_SOURCE" -driver nats -nats nats://127.0.0.1:14222
package main

import (
	"context"
	"database/sql"
	"errors"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"net/url"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/message"
	_ "github.com/lib/pq"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/alichz2001/gombrella/internal/conf"
	"github.com/alichz2001/gombrella/internal/eventbus"
	"github.com/alichz2001/gombrella/internal/eventbus/outbox"
	todoshare "github.com/alichz2001/gombrella/services/todo/api"
	todoeventv1 "github.com/alichz2001/gombrella/services/todo/event/v1"
)

var (
	dbSrc      = flag.String("db", os.Getenv("DATABASE_SOURCE"), "PostgreSQL URL of an existing database (a temp database is created beside it)")
	n          = flag.Int("n", 20000, "events per scenario")
	publishers = flag.Int("publishers", 8, "concurrent publishers in the publish scenario")
	groups     = flag.Int("groups", 4, "consumer groups in the fan-out scenario")
	writers    = flag.Int("writers", 8, "concurrent transactions writing to the outbox")
	work       = flag.Duration("work", 0, "simulated handler time per event")
	poll       = flag.Duration("poll", time.Second, "subscriber poll interval (configs/config.yaml uses 1s)")
	dropDB     = flag.Bool("drop", false, "drop the bench database at the end (kept by default)")
	driver     = flag.String("driver", "postgres", "bus driver: postgres or nats")
	natsURL    = flag.String("nats", "nats://127.0.0.1:4223", "NATS server for -driver nats; its todo_todo_created stream is deleted")
	reset      = flag.Bool("reset", false, "with -driver nats: allow deleting a todo_todo_created stream that already has messages")
)

func main() {
	flag.Parse()
	if *dbSrc == "" {
		log.Fatal("-db or DATABASE_SOURCE is required")
	}
	tmpSrc, drop := tempDatabase(*dbSrc)
	defer drop()

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	bus, closeBus, err := eventbus.NewBus(
		&conf.Events{
			Driver:   *driver,
			Postgres: &conf.Events_Postgres{PollInterval: durationpb.New(*poll)},
			Nats:     &conf.Events_Nats{Url: *natsURL},
		},
		&conf.Data{Database: &conf.Data_Database{Driver: "postgres", Source: tmpSrc}},
		logger)
	must(err)
	defer closeBus()
	db, err := sql.Open("postgres", tmpSrc)
	must(err)
	defer db.Close()

	o, err := eventbus.Options(&todoeventv1.TodoCreatedEvent{})
	must(err)
	topic := o.GetTopic()

	fmt.Printf("driver=%s events=%d payload=%dB work=%s poll=%s\n\n",
		*driver, *n, len(newMessage().Payload), *work, *poll)

	// 1. Publish: postgres does one INSERT per message, nats one JetStream publish ack.
	freshTopic(topic, true)
	d := publish(bus.Publisher, topic, *n, *publishers)
	row("publish, direct to bus", fmt.Sprintf("%d publishers", *publishers), *n, d)

	// 2. One consumer group drains the topic through the Hub.
	res := drain(bus, logger, []string{"single"}, *n, nil)
	row("consume, 1 group", "", *n, res["single"])

	// 3. Fan-out: each group has its own offset row and reads the same rows.
	names := make([]string, *groups)
	for i := range names {
		names[i] = fmt.Sprintf("fan%d", i)
	}
	res = drain(bus, logger, names, *n, nil)
	var slowest time.Duration
	for _, g := range names {
		slowest = max(slowest, res[g])
	}
	row("consume, fan-out", fmt.Sprintf("%d groups, per group", *groups), *n, slowest)
	row("consume, fan-out", fmt.Sprintf("%d groups, total", *groups), *n**groups, slowest)

	// 4. Full outbox path, measured per event from Stamp to handler.
	outboxPath(db, bus, logger, topic)
	fmt.Println()
	if *driver == "nats" {
		fmt.Println("lag per group: curl -s 'http://127.0.0.1:8223/jsz?consumers=true' (num_pending per consumer)")
		return
	}
	fmt.Println("lag per group: SELECT o.consumer_group, max(m.\"offset\") - o.offset_acked AS lag")
	fmt.Printf("  FROM \"watermill_offsets_%s\" o, \"watermill_%s\" m GROUP BY 1, o.offset_acked;\n", topic, topic)
}

// freshTopic empties the bench topic on NATS (stream and consumers). first is
// the run's first call: only then may a non-empty stream need -reset. On
// postgres the temp database already starts empty, so it does nothing.
func freshTopic(topic string, first bool) {
	if *driver != "nats" {
		return
	}
	nc, err := nats.Connect(*natsURL)
	must(err)
	defer nc.Close()
	js, err := jetstream.New(nc)
	must(err)
	ctx := context.Background()
	name := eventbus.NATSStream(topic)
	st, err := js.Stream(ctx, name)
	if errors.Is(err, jetstream.ErrStreamNotFound) {
		return
	}
	must(err)
	info, err := st.Info(ctx)
	must(err)
	if first && info.State.Msgs > 0 && !*reset {
		log.Fatalf("stream %s on %s has %d messages; pass -reset to delete it, or use a dedicated NATS server", name, *natsURL, info.State.Msgs)
	}
	must(js.DeleteStream(ctx, name))
}

func publish(pub message.Publisher, topic string, total, workers int) time.Duration {
	var next atomic.Int64
	var wg sync.WaitGroup
	start := time.Now()
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for next.Add(1) <= int64(total) {
				must(pub.Publish(topic, newMessage()))
			}
		}()
	}
	wg.Wait()
	return time.Since(start)
}

// drain registers each group on a fresh Hub and returns how long each took to
// handle `want` events. onEvent, if set, runs inside the handler.
func drain(bus *eventbus.Bus, logger *slog.Logger, groups []string, want int, onEvent func(*todoeventv1.TodoCreatedEvent)) map[string]time.Duration {
	r, err := eventbus.NewRouter(logger)
	must(err)
	hub := eventbus.NewHub(r, bus, logger)
	var start atomic.Pointer[time.Time]
	var mu sync.Mutex
	took := map[string]time.Duration{}
	done := make(chan struct{}, len(groups))
	for _, g := range groups {
		var count atomic.Int64
		must(hub.Register(g, eventbus.On(func(_ context.Context, ev *todoeventv1.TodoCreatedEvent) error {
			if *work > 0 {
				time.Sleep(*work)
			}
			if onEvent != nil {
				onEvent(ev)
			}
			if count.Add(1) == int64(want) {
				mu.Lock()
				took[g] = time.Since(*start.Load())
				mu.Unlock()
				done <- struct{}{}
			}
			return nil
		})))
	}
	now := time.Now()
	start.Store(&now)
	go func() { _ = r.Run(context.Background()) }()
	defer r.Close()
	timeout := time.After(10 * time.Minute)
	for range groups {
		select {
		case <-done:
		case <-timeout:
			log.Fatal("timeout waiting for consumers")
		}
	}
	return took
}

func outboxPath(db *sql.DB, bus *eventbus.Bus, logger *slog.Logger, topic string) {
	wl := watermill.NewSlogLogger(logger)
	_, err := db.Exec(`CREATE SCHEMA bench`)
	must(err)
	must(outbox.InitSchema("bench", db, wl))
	// The e2e group must only see events written by this scenario.
	if *driver == "nats" {
		freshTopic(topic, false)
	} else {
		// Start it at the end of the topic (the checkpoint trick).
		_, err = db.Exec(fmt.Sprintf(`INSERT INTO "watermill_offsets_%s" (consumer_group, offset_acked, last_processed_transaction_id)
		SELECT 'e2e', "offset", transaction_id FROM "watermill_%s" ORDER BY transaction_id DESC, "offset" DESC LIMIT 1`, topic, topic))
		must(err)
	}

	var mu sync.Mutex
	lat := make([]time.Duration, 0, *n)
	r, err := eventbus.NewRouter(logger)
	must(err)
	sub, err := outbox.NewForwarderSubscriber("bench", db, *poll, wl)
	must(err)
	outbox.AddForwarder(r.Router, "bench", sub, bus.Publisher, logger)
	hub := eventbus.NewHub(r, bus, logger)
	got := make(chan struct{})
	var count atomic.Int64
	must(hub.Register("e2e", eventbus.On(func(_ context.Context, ev *todoeventv1.TodoCreatedEvent) error {
		if *work > 0 {
			time.Sleep(*work)
		}
		d := time.Since(ev.GetMetadata().GetCreatedAt().AsTime())
		mu.Lock()
		lat = append(lat, d)
		mu.Unlock()
		if count.Add(1) == int64(*n) {
			close(got)
		}
		return nil
	})))
	go func() { _ = r.Run(context.Background()) }()
	defer r.Close()
	<-r.Running()

	tx := outbox.NewTransactor(db)
	st := outbox.NewStore("bench", wl)
	var next atomic.Int64
	var wg sync.WaitGroup
	start := time.Now()
	for range *writers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for next.Add(1) <= int64(*n) {
				must(tx.InTx(context.Background(), func(ctx context.Context) error {
					return st.Store(ctx, newEvent())
				}))
			}
		}()
	}
	wg.Wait()
	wrote := time.Since(start)
	select {
	case <-got:
	case <-time.After(10 * time.Minute):
		log.Fatalf("timeout: %d of %d events reached the consumer", count.Load(), *n)
	}
	total := time.Since(start)

	row("outbox write (tx commit)", fmt.Sprintf("%d writers", *writers), *n, wrote)
	row("outbox -> forwarder -> consumer", "end to end", *n, total)
	sort.Slice(lat, func(i, j int) bool { return lat[i] < lat[j] })
	p := func(q float64) time.Duration { return lat[int(q*float64(len(lat)-1))].Round(time.Millisecond) }
	fmt.Printf("%-34s %-22s p50=%s p95=%s p99=%s max=%s\n", "  latency, stamp -> handler", "", p(.5), p(.95), p(.99), p(1))
}

func row(name, detail string, events int, d time.Duration) {
	fmt.Printf("%-34s %-22s %8d events %9s %10.0f events/s\n",
		name, detail, events, d.Round(time.Millisecond), float64(events)/d.Seconds())
}

func newEvent() *todoeventv1.TodoCreatedEvent {
	return &todoeventv1.TodoCreatedEvent{Todo: &todoshare.Todo{
		Id: "0193a5b2-7c1e-7a00-8000-000000000001", Title: "benchmark todo", Content: "a short body of about forty bytes....",
	}}
}

func newMessage() *message.Message {
	ev := newEvent()
	must(eventbus.Stamp(context.Background(), ev, "bench", time.Now()))
	msg, err := eventbus.Marshal(ev)
	must(err)
	return msg
}

// tempDatabase creates eventbench_<unix> on the same server and returns its URL
// and a func that reports it, or drops it with -drop.
func tempDatabase(src string) (string, func()) {
	u, err := url.Parse(src)
	if err != nil || u.Scheme == "" {
		log.Fatalf("-db must be a postgres:// URL")
	}
	admin, err := sql.Open("postgres", src)
	must(err)
	name := fmt.Sprintf("eventbench_%d", time.Now().Unix())
	_, err = admin.Exec(`CREATE DATABASE ` + name)
	must(err)
	u.Path = "/" + name
	return u.String(), func() {
		defer admin.Close()
		if !*dropDB {
			fmt.Printf("\nkept database %s; inspect with:\n  docker exec -it gombrella-local-postgres-1 psql -U postgres -d %s\n", name, name)
			return
		}
		if _, err := admin.Exec(`DROP DATABASE ` + name + ` WITH (FORCE)`); err != nil {
			log.Printf("drop %s: %v", name, err)
		}
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
