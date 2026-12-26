# EDA Publish Path Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A todo create, update or delete writes exactly one proto event into `todo.outbox` in the same Postgres transaction as the row, and an in-process forwarder moves it to the configured bus with full `EventMetadata` and the producer's `traceparent`.

**Architecture:** Event contracts are protos with an `(event)` option and `EventMetadata metadata = 1`. A GoWrap-generated decorator around `biz.TodoRepo` runs the repo call and `outbox.Store` inside one `*sql.Tx` carried in ctx. A watermill router (a kratos `transport.Server`) runs one forwarder handler per module that reads `<svc>.outbox` and republishes to the bus topic named in the message header.

**Tech Stack:** Go 1.26, kratos v3, Ent (sql/schemaconfig), buf v2, GoWrap v1.5.0, `github.com/ThreeDotsLabs/watermill` (latest v1), `github.com/ThreeDotsLabs/watermill-sql/v4`, OpenTelemetry `propagation.TraceContext`, PostgreSQL 17.

**Spec:** `doc/plans/eda.md` (§3 contracts, §4 runtime "Publishing", phases 1, 2, 3a and 3b of §6).

**Scope split.** `eda.md` covers three subsystems. This plan is the first:

| Plan | Covers from eda.md | Starts when |
|---|---|---|
| **1. Publish path (this file)** | Phase 1 (publish-side protos, `conf.Events`), Phase 2 core (factory, marshal, topic, router), Phase 3a, Phase 3b | now |
| 2. Consume path | `(consumer)` option, profile `ProfileDeletedEvent`, middleware (recoverer, tracing, metrics, retry, poison, inbox), `<svc>.inbox` migration, `protoc-gen-go-event`, `<Svc>Events` registrar markers, profile→todo reference flow (phase 2 remainder and phase 4) | plan 1 merged |
| 3. Docs | Spikes 0b/0c, JSON Schema, `protoc-gen-asyncapi`, `eventcatalog/`, `task docs:*`, CLAUDE.md "Add an event" checklist (phases 5 and 6) | plan 1 Task 1 merged |

Spike 0a (Ent tx with a watermill-sql tx publisher) is not a separate step here. Task 4's design settles it (an Ent client over `entsql.Conn{ExecQuerier: *sql.Tx}`), and Task 4's integration test proves it.

## Global Constraints

- Every event message has `share.event.v1.EventMetadata metadata = 1;`. Anything else fails validation.
- The topic is `<svc>.<aggregate>.<past-tense-verb>`. The message name is `<Aggregate><PastTenseVerb>Event`.
- `(event).ttl`: empty or `0s` means the event never expires.
- Builders set only `aggregate_id` and optionally `occurred_at`, `expire_at` and `attributes`. The Store fills `id` (UUIDv7), `type`, `version`, `source`, `topic`, `created_at`, `traceparent`, `correlation_id`, and `occurred_at` when it is empty.
- `biz` never imports event protos. Builders and protos live in `data`.
- The outbox table lives in the module's schema (`todo.outbox`). It is created at startup by `outbox.InitSchema`, not by a SQL migration. (Changed after execution: Task 4 first shipped a migration, which was replaced.)
- Proto imports are relative to the buf module roots (`share_proto/...`, `todo/...`).
- Never hand-edit `*.pb.go` or `*.gen.go`. Run `task api` or `task generate`.
- Conventional Commits. Each task leaves `go build ./... && go test ./...` green.
- Postgres integration tests read `TEST_DATABASE_SOURCE` and call `t.Skip` when it is unset. Run them against `deployment/local/compose.yaml`.

## Review Focus

1. **Repo write succeeds, Store fails** (for example, the outbox table is missing): the todo row must not exist afterwards. Test: Task 6 `TestOutboxRollsBackRepoWriteOnStoreError`.
2. **A usecase already opened a tx and calls two repo methods**: both events and both rows commit or roll back together, and no second `BEGIN` is issued. Test: Task 4 `TestInTxJoinsOuterTx`.
3. **The bus publish fails inside the forwarder** (bus down): the outbox message is nacked and retried, not lost. Test: Task 5 `TestForwarderNacksOnBusError`.
4. **An event whose `expire_at` passed while it sat in the outbox**: it is acked and dropped, and the bus never sees it. Test: Task 5 `TestForwarderDropsExpired`.
5. **A builder returns an event of the wrong type** (copy-paste of a builder): the call returns an error, and the row is rolled back. Test: Task 6 `TestOutboxPrototypeMismatchFails`.

---

### Task 1: Event contracts and the `Events` config

**Files:**
- Create: `internal/share_proto/event/v1/options.proto`
- Create: `internal/share_proto/event/v1/metadata.proto`
- Create: `services/todo/event/v1/todo.proto`
- Modify: `internal/conf/conf.proto` (add `Events`, `Bootstrap.events = 4`)
- Modify: `configs/config.yaml`, `deployment/local/config.yaml` (add the `events:` block)
- Modify: `services/todo/Taskfile.yml` (`api` also passes `--path services/todo/event`)
- Modify: `.github/workflows/go.yml` (add a `buf breaking` step)
- Delete: the stray, untracked `internal/event/*.pb.go` and the empty `internal/events`, `internal/outbox`, `internal/retry`, `internal/todo`, `internal/shared` and `services/todo/events` directories

**Interfaces:**
- Produces:
  - Go package `github.com/alichz2001/gombrella/internal/share_proto/event/v1` (import alias `sharev1`): `EventOptions{Topic, Version, Aggregate, Ttl string}`, extension `E_Event` on `MessageOptions` (field 50001), and `EventMetadata` with exactly the 14 fields in eda.md §3.1.
  - Go package `github.com/alichz2001/gombrella/services/todo/event/v1` (alias `todoeventv1`): `TodoCreatedEvent{Metadata, Todo *api.Todo}`, `TodoUpdatedEvent{Metadata, Todo *api.Todo}`, `TodoDeletedEvent{Metadata, TodoId string}`. Topics are `todo.todo.created`, `todo.todo.updated` and `todo.todo.deleted`. All have version `1.0.0`, aggregate `todo` and ttl `0s`.
  - `conf.Events{Driver string; Postgres *Events_Postgres{PollInterval *durationpb.Duration}; DisabledForwarders []string}`.

- [ ] **Step 1: Write the protos.** `options.proto` and `metadata.proto` use package `share.event.v1`. `todo.proto` uses package `todo.event.v1` and imports `todo/api/todo.proto` (message `todo.share.Todo`). `(consumer)` is left to plan 2.
- [ ] **Step 2: Add `Events` to `conf.proto`.** Write a comment on each field. `driver` is `gochannel` or `postgres`. `disabled_forwarders` holds module names whose forwarder does not run (the default is all on).
- [ ] **Step 3: Add config.** Add `events: {driver: postgres, postgres: {poll_interval: 1s}}` to both config files.
- [ ] **Step 4: Generate.** Run `task api && task config && go build ./...`. Expected: exit 0, and `services/todo/event/v1/todo.pb.go` exists.
- [ ] **Step 5: Lint.** Run `buf lint`. Expected: no findings in the new files.
- [ ] **Step 6: Add the CI step.** Insert it before "Generate code":
  `buf breaking --against "https://github.com/${{ github.repository }}.git#branch=main" --path services/todo/event`. Install buf through the `task init` that already runs, so this step goes after it. Split "Generate code" if needed.
- [ ] **Step 7: Commit.** `feat(events): add event option, metadata and todo event contracts`

### Task 2: `eventbus` core: Event, topic validation, marshal

**Files:**
- Create: `internal/eventbus/event.go`, `internal/eventbus/topic.go`, `internal/eventbus/marshal.go`
- Test: `internal/eventbus/topic_test.go`, `internal/eventbus/marshal_test.go`

**Interfaces:**
- Consumes: `sharev1.EventMetadata` and `sharev1.E_Event` (Task 1), and `todoeventv1.*` as test fixtures.
- Produces:
  - `type Event interface { proto.Message; GetMetadata() *sharev1.EventMetadata }`
  - `func Options(ev proto.Message) (*sharev1.EventOptions, error)`: returns an error when the option is missing or `topic` is empty.
  - `func Validate(prototype proto.Message) error`: requires the `(event)` option, a parseable `ttl` (empty is allowed), and field number 1 named `metadata` of type `share.event.v1.EventMetadata`.
  - `func Stamp(ctx context.Context, ev Event, source string, now time.Time) error`: creates the metadata through protoreflect when it is nil, then fills the Store-owned fields listed in Global Constraints. The `id` comes from `uuid.NewV7()`. `expire_at` is set to `occurred_at + ttl` only when it is unset and ttl > 0. `traceparent` comes from `propagation.TraceContext{}.Inject` on a `propagation.MapCarrier`. `correlation_id` keeps any value already set, otherwise uses the span's trace ID, otherwise the event id. (Plan 2 adds propagation through ctx.)
  - Header constants: `HeaderID = "ce_id"`, `HeaderType = "ce_type"`, `HeaderSource = "ce_source"`, `HeaderTime = "ce_time"`, `HeaderTopic = "topic"`, `HeaderAggregateID = "aggregate_id"`, `HeaderExpireAt = "expire_at"`, `HeaderTraceparent = "traceparent"`. Times use RFC3339Nano.
  - `func Marshal(ev Event) (*message.Message, error)`: the message UUID is `metadata.id`, the payload is `proto.Marshal(ev)`, and the headers are copied from metadata.
  - `func Unmarshal(msg *message.Message, into Event) error`
  - `func Expired(msg *message.Message, now time.Time) bool`: false when the header is empty.

- [ ] **Step 1: Write the failing tests.**
  - `TestValidateAcceptsTodoEvents`: `Validate` returns nil for all three todo events.
  - `TestValidateRejects`: table cases. `&sharev1.EventMetadata{}` (no option), `&emptypb.Empty{}`, and a test-only proto in `internal/eventbus/testdata/bad.proto` with the option but `metadata = 2`. Each returns a non-nil error.
  - `TestStampFillsStoreFields`: the event has only `AggregateId: "a1"` set. After `Stamp(ctx, ev, "todo", t0)`, `Type == "todo.event.v1.TodoCreatedEvent"`, `Topic == "todo.todo.created"`, `Version == "1.0.0"`, `Source == "todo"`, `CreatedAt == t0`, `OccurredAt == t0`, `ExpireAt == nil`, and `Id` parses as a UUID version 7.
  - `TestStampKeepsOccurredAt`: a builder-set `OccurredAt` is not overwritten.
  - `TestStampNilMetadata`: `&TodoDeletedEvent{}` gets a non-nil metadata.
  - `TestStampTraceparent`: given a ctx with a recording span from `sdktrace.NewTracerProvider()`, `Traceparent` has the form `00-<traceid>-<spanid>-01`, and `CorrelationId` equals the trace ID.
  - `TestMarshalRoundTrip`: `Marshal` then `Unmarshal` gives `proto.Equal`, `msg.UUID == Id`, and the `topic`, `aggregate_id` and `traceparent` headers equal the metadata.
  - `TestExpired`: empty header → false, past → true, future → false.
- [ ] **Step 2: Run.** `go test ./internal/eventbus/...`. Expected: FAIL (undefined).
- [ ] **Step 3: Implement** the three files to the signatures above. To generate the test-only proto, add `internal/eventbus/testdata` to buf inputs, or check in a `protoc` comment. Prefer a `buf.gen.yaml` input path so `task api` covers it.
- [ ] **Step 4: Run.** `go test ./internal/eventbus/...`. Expected: PASS.
- [ ] **Step 5: Commit.** `feat(eventbus): event validation, metadata stamping and message codec`

### Task 3: Bus factory and router server

**Files:**
- Create: `internal/eventbus/bus.go`, `internal/eventbus/router.go`, `internal/eventbus/wire.go`
- Test: `internal/eventbus/bus_test.go`, `internal/eventbus/router_test.go`

**Interfaces:**
- Consumes: `conf.Events` and `conf.Data` (Task 1).
- Produces:
  - `type Bus struct { Publisher message.Publisher; NewSubscriber func(group string) (message.Subscriber, error) }`
  - `func NewBus(c *conf.Events, d *conf.Data, logger *slog.Logger) (*Bus, func(), error)`
    - `gochannel`: one `gochannel.GoChannel`, with `NewSubscriber` returning it whatever the group. Add the comment `shortcut: gochannel ignores consumer groups, tests only`.
    - `postgres`: opens its own `*sql.DB` from `d.Database`. Publisher: `sql.NewPublisher(sql.BeginnerFromStdSQL(db), {SchemaAdapter: sql.DefaultPostgreSQLSchema{}, AutoInitializeSchema: true})`. Subscriber: the same schema, plus `DefaultPostgreSQLOffsetsAdapter`, `ConsumerGroup: group`, and `PollInterval` from config. Add the comment `shortcut: bus topic tables auto-created in public; add migrations or move to a broker before prod`.
    - Any other driver returns `fmt.Errorf("events.driver must be gochannel or postgres, got %q", ...)`.
    - Use `watermill.NewSlogLogger(logger)` as the logger adapter.
  - `type Router struct { *message.Router }` implements kratos `transport.Server`. `Start(ctx)` blocks in `Run(ctx)`. `Stop(ctx)` calls `Close()`.
  - `func NewRouter(logger *slog.Logger) (*Router, error)`
  - `var ProviderSet = wire.NewSet(NewBus, NewRouter)`

- [ ] **Step 1: Write the failing tests.**
  - `TestNewBusRejectsUnknownDriver`: `""` and `"kafka"` return an error.
  - `TestGoChannelRoundTrip`: `Marshal` a `TodoCreatedEvent`, publish it to its topic, receive it on `NewSubscriber("x")`, and `Unmarshal` gives `proto.Equal`.
  - `TestRouterStartStopWithoutHandlers`: `Start` runs in a goroutine, `Stop` returns nil within 2s, and `Start` returns nil. If watermill refuses to `Run` with zero handlers, make `Start` wait on `ctx.Done()` or `Stop`.
- [ ] **Step 2: Run.** Expected: FAIL.
- [ ] **Step 3: Implement.** Run `go get` for watermill and watermill-sql/v4.
- [ ] **Step 4: Run** `go test ./internal/eventbus/...`. Expected: PASS.
- [ ] **Step 5: Commit.** `feat(eventbus): bus factory and router transport server`

### Task 4: Outbox runtime: Transactor, Store, migration, `Data.DB(ctx)`

**Files:**
- Create: `internal/eventbus/outbox/tx.go`, `internal/eventbus/outbox/store.go`, `internal/eventbus/outbox/schema.go`
- Move: `services/todo/data/migrations/*` → `services/todo/migrations/` (the path fix from eda.md §1)
- Create: `services/todo/migrations/20261209000000_outbox.sql` and `services/todo/migrations/atlas.sum` (`atlas migrate hash --dir file://services/todo/migrations`)
- Modify: `deployment/local/compose.yaml` (new mount paths, and the outbox file as `03-todo-outbox.sql`)
- Modify: `services/todo/data/data.go`, and every `r.data.db` in `services/todo/data/todo.go`
- Test: `internal/eventbus/outbox/tx_test.go`, `internal/eventbus/outbox/store_test.go`

**Interfaces:**
- Consumes: `eventbus.Event`, `Stamp` and `Marshal` (Task 2).
- Produces:
  - `type Transactor interface { InTx(ctx context.Context, fn func(ctx context.Context) error) error }`
  - `func NewTransactor(db *sql.DB) Transactor`: joins a tx already in ctx (it calls `fn(ctx)` and issues no BEGIN). Otherwise it begins, then commits on nil or rolls back on error or panic, and re-panics.
  - `func TxFromContext(ctx context.Context) (*sql.Tx, bool)`
  - `type Store interface { Store(ctx context.Context, events ...eventbus.Event) error }`
  - `func NewStore(source string, logger watermill.LoggerAdapter) Store`: returns `ErrNoTx` when ctx has no tx. It calls `Stamp` with `time.Now()` and `Marshal`, then publishes all messages to topic `OutboxTopic = "outbox"` through `sql.NewPublisher(sql.TxFromStdSQL(tx), {SchemaAdapter: SchemaAdapter(source)})`. The real topic stays in the `topic` header. eda.md said `forwarder.NewPublisher`. The header-based forward in Task 5 makes that envelope unnecessary.
  - `var ErrNoTx = errors.New("outbox: no transaction in context")`
  - `func SchemaAdapter(source string) sql.SchemaAdapter` and `func OffsetsAdapter(source string) sql.OffsetsAdapter`: watermill's Postgres defaults, with table names `"<source>"."outbox"` and `"<source>"."outbox_offsets"`.
  - In `services/todo/data`: `Data{ sql *sql.DB; db *ent.Client; driver string; debug bool }`. `NewData` opens `*sql.DB` itself and builds the client with `ent.NewClient(ent.Driver(entsql.OpenDB(driver, sqlDB)))`. Add `func (d *Data) DB(ctx context.Context) *ent.Client`, which returns `ent.NewClient(ent.Driver(entsql.NewDriver(d.driver, entsql.Conn{ExecQuerier: tx})))` when `outbox.TxFromContext` finds a tx, and `d.db` otherwise (`.Debug()` when debug). Add `func (d *Data) SQL() *sql.DB`.
- Note: Transactor and Store are **not** Wire providers. Profile and todo would both provide `*sql.DB`, `Transactor` and `Store`, and Wire rejects duplicate types. `NewTodoRepo` builds them from `*Data` (Task 6).

- [ ] **Step 1: Write the outbox migration.** Generate the DDL from watermill rather than writing it by hand: a throwaway test prints `SchemaAdapter("todo").SchemaInitializingQueries(...)` for topic `outbox`, plus the offsets adapter's queries. Paste the output into the migration verbatim, then delete the throwaway test.
- [ ] **Step 2: Write the failing tests** (Postgres, skipped without `TEST_DATABASE_SOURCE`).
  - `TestInTxCommits`: an insert into a temp table inside `InTx` is visible afterwards.
  - `TestInTxRollsBackOnError`: `fn` returns an error. The row is absent and the error is returned unchanged (`errors.Is`).
  - `TestInTxRollsBackOnPanic`: the panic propagates and the row is absent.
  - `TestInTxJoinsOuterTx`: in a nested `InTx`, the inner `fn` sees the same `*sql.Tx` as the outer one, and an outer error rolls back the inner write.
  - `TestStoreWithoutTx` (no DB needed): returns `ErrNoTx`.
  - `TestStoreWritesOutboxRow`: `InTx(Store(TodoCreatedEvent))`, then `SELECT count(*) FROM todo.outbox WHERE uuid = $1` with the stamped id returns 1.
  - `TestStoreRollbackLeavesNoRow`: `Store` succeeds and `fn` then returns an error, so the count is 0.
  - `TestEntJoinsTx` (in `services/todo/data`, `data_test.go`): inside `InTx`, `d.DB(ctx).Todo.Create()...` followed by a returned error leaves no todo row. This is spike 0a.
- [ ] **Step 3: Run.** `TEST_DATABASE_SOURCE=postgres://postgres:postgres@127.0.0.1:5432/test?sslmode=disable go test ./internal/eventbus/outbox/... ./services/todo/data/...`. Expected: FAIL.
- [ ] **Step 4: Implement** `tx.go`, `store.go` and `schema.go`. Then change `Data` and switch the repo to `r.data.DB(ctx)`.
- [ ] **Step 5: Move migrations.** Fix the paths in `compose.yaml`, and run `docker compose -f deployment/local/compose.yaml down -v && ... up -d` so the init scripts run again. Check that `Taskfile.yml` `migrate:*`, CLAUDE.md, README and the `config.yaml` comment all name `services/todo/migrations/`.
- [ ] **Step 6: Run** the command from Step 3, then `go test ./...`. Expected: PASS.
- [ ] **Step 7: Commit.** `feat(outbox): tx-bound outbox store and todo outbox migration`

### Task 5: Forwarder and app wiring

**Files:**
- Create: `internal/eventbus/outbox/forwarder.go`
- Modify: `services/todo/pkg/registrar/registry.go` (add `RegisterTodoOutbox` and the `TodoOutbox` marker), `services/todo/pkg/registrar/todo.go`
- Create: `cmd/app/server/events.go` (`EventsServer` marker and `EventsServerFinalInjector`)
- Modify: `cmd/app/server/server.go` (ProviderSet), `cmd/app/wire.go` (add `eventbus.ProviderSet`, and `wireApp` takes `*conf.Events`), `cmd/app/main.go` (`newApp` takes `*eventbus.Router` and `server.EventsServer` and adds the router to `kratos.Server(...)`; `main` passes `bc.Events`)
- Test: `internal/eventbus/outbox/forwarder_test.go`

**Interfaces:**
- Consumes: `Bus` and `Router` (Task 3). `SchemaAdapter`, `OffsetsAdapter` and `OutboxTopic` (Task 4). `eventbus.Expired` and `HeaderTopic` (Task 2). `Data.SQL()` (Task 4).
- Produces:
  - `func AddForwarder(r *message.Router, source string, sub message.Subscriber, bus message.Publisher)`: adds a no-publisher handler named `<source>.outbox.forwarder` on `OutboxTopic`. An expired message is acked and dropped (log at info). Otherwise it calls `bus.Publish(msg.Metadata.Get(HeaderTopic), msg.Copy())`, and a publish error is returned so the message is nacked.
  - `func NewForwarderSubscriber(source string, db *sql.DB, poll time.Duration, logger watermill.LoggerAdapter) (message.Subscriber, error)`: consumer group `forwarder` on the module's adapters, with `AutoInitializeSchema: false`.
  - `func RegisterTodoOutbox(r *eventbus.Router, d *data.Data, bus *eventbus.Bus, c *conf.Events, logger *slog.Logger) (TodoOutbox, error)`: does nothing when `"todo"` is in `c.DisabledForwarders`.
  - `func EventsServerFinalInjector(_ todoregistrar.TodoOutbox) EventsServer`

- [ ] **Step 1: Write the failing tests.** All use gochannel for both the outbox side and the bus, plus a real `message.Router`.
  - `TestForwarderRepublishesToHeaderTopic`: a message marshaled from `TodoCreatedEvent` goes on `outbox` and arrives on `todo.todo.created` with the same UUID and headers.
  - `TestForwarderDropsExpired`: `expire_at` an hour in the past means nothing arrives within 500ms.
  - `TestForwarderNacksOnBusError`: a fake bus whose `Publish` fails once and then succeeds. The message is delivered on the second attempt, and the fake records 2 calls.
- [ ] **Step 2: Run.** Expected: FAIL.
- [ ] **Step 3: Implement** `forwarder.go`, the registrar, the marker and the wiring. Then run `task wire`.
- [ ] **Step 4: Run** `go build ./... && go test ./...`. Expected: PASS. Start the app against compose, and the log shows the `todo.outbox.forwarder` handler starting.
- [ ] **Step 5: Commit.** `feat(outbox): forwarder handler and app wiring`

### Task 6: Generated outbox repo wrapper, and todo events

**Files:**
- Create: `templates/gowrap/outbox.tmpl`
- Modify: `services/todo/Taskfile.yml`. Add an `outbox` task with `{{.GOWRAP}} -t ../../templates/gowrap/outbox.tmpl -p ./biz -i TodoRepo -o data/outbox_repo.gen.go`, and run it from `generate` **before** `tracing`.
- Create: `services/todo/data/events.go` (`registerTodoEvents`)
- Modify: `services/todo/dto/dto.go` (add `FromTodo`, because eda.md assumed it already existed)
- Modify: `services/todo/data/todo.go` (`NewTodoRepo`)
- Test: `services/todo/data/outbox_repo_test.go`, `services/todo/data/events_test.go`

**Interfaces:**
- Consumes: `Transactor`, `Store`, `NewTransactor`, `NewStore`, `Data.SQL()` (Task 4), `eventbus.Validate` and `eventbus.Event` (Task 2).
- Produces (generated, for `biz.TodoRepo`; the names are fixed by the template for every repo):
  - `type TodoRepoWithOutbox struct{...}` implementing `biz.TodoRepo`
  - `func NewTodoRepoWithOutbox(base biz.TodoRepo, tx outbox.Transactor, store outbox.Store) *TodoRepoWithOutbox`
  - `func (r *TodoRepoWithOutbox) Events() *TodoRepoEvents`, with one accessor per method that takes ctx: `CreateTodo() *TodoRepoCreateTodoEvents`, and so on.
  - Builder type per method: `TodoRepo<Method>Builder func(ctx context.Context, <results without error>) (eventbus.Event, error)`. When the only result is `error`, the builder takes the method's params except ctx (`DeleteTodo` → `func(ctx, id uuid.UUID)`).
  - `func (h *TodoRepo<Method>Events) RegisterEvent(prototype eventbus.Event, build TodoRepo<Method>Builder) *TodoRepo<Method>Events`: panics with the `Validate` error.
  - Call behaviour. With no builders, it calls base directly with no tx. Otherwise it runs `InTx`: base call, then each builder in registration order. A nil event is skipped. When `proto.MessageName(ev) != proto.MessageName(prototype)`, it returns an error naming both. It ends with `store.Store(ctx, evs...)` when `len(evs) > 0`. Any error rolls back.
  - `func FromTodo(t *model.Todo) *api.Todo` in `dto`. It sets all 7 fields, with status through `ConvertTodoStatus`.
  - `func NewTodoRepo(data *Data, provider trace.TracerProvider) biz.TodoRepo`. The signature is unchanged. It builds `NewTransactor(data.SQL())` and `NewStore("todo", ...)`, wraps them with outbox, registers events, then wraps with tracing (outermost).

- [ ] **Step 1: Write the failing template tests** in `outbox_repo_test.go`. Use a fake base `biz.TodoRepo`, a fake Transactor that records calls and runs `fn`, and a fake Store that records events and can return an error.
  - `TestOutboxBuilderReceivesOutput`: the `CreateTodo` builder gets the exact `*model.Todo` that base returned, and the store gets 1 event.
  - `TestOutboxDeleteBuilderGetsArgs`: the `DeleteTodo` builder gets the id passed to the call.
  - `TestOutboxNilEventSkipped`: the builder returns `(nil, nil)`, so the store is not called and the call returns nil.
  - `TestOutboxMultipleBuildersInOrder`: two builders give the store 2 events in registration order.
  - `TestOutboxPrototypeMismatchFails`: the prototype is `TodoCreatedEvent` but the builder returns `TodoDeletedEvent`. The call returns an error and the store is not called.
  - `TestOutboxBuilderErrorSkipsStore`: the builder error is returned (`errors.Is`) and the store is not called.
  - `TestOutboxBaseErrorSkipsBuilders`: base returns `ErrTodoNotFound`, so no builder runs and the error is returned.
  - `TestOutboxPassThroughWithoutBuilders`: `FindByID` and `ListTodos` make 0 Transactor calls.
  - `TestRegisterEventPanicsOnInvalidPrototype`: `RegisterEvent(&sharev1.EventMetadata{}, ...)` panics.
- [ ] **Step 2: Write `events_test.go`** (Postgres, skipped without the env var).
  - `TestCreateUpdateDeleteEmitOneEventEach`: through `NewTodoRepo`, create, update and delete one todo. Then `todo.outbox` holds exactly 3 rows for that aggregate, and their `ce_type` values are `TodoCreatedEvent`, `TodoUpdatedEvent` and `TodoDeletedEvent` in that order.
  - `TestOutboxRollsBackRepoWriteOnStoreError`: build the repo by hand with `NewTodoRepoWithOutbox(&todoRepo{data: d}, NewTransactor(d.SQL()), NewStore("todo_missing", ...))` plus `registerTodoEvents`. The `todo_missing.outbox` table does not exist. `CreateTodo` returns an error and no todo row with that title exists.
  - `TestUpdateMissingTodoWritesNoEvent`: an update of a random id returns `ErrTodoNotFound`, and the outbox row count is unchanged.
  - `TestEventCarriesProducerTrace`: the repo uses an `sdktrace` provider with an in-memory exporter. The outbox row's `traceparent` header contains the trace ID of the `TodoRepo.CreateTodo` span.
- [ ] **Step 3: Run.** Run `task todo:generate`. Expected: generation fails (no template yet), or the tests FAIL.
- [ ] **Step 4: Write `outbox.tmpl`.** Base it on `opentelemetry.tmpl`'s structure and use GoWrap's `.Interface.Methods`, `$method.AcceptsContext`, `$method.ReturnsError`, `$method.Params`, `$method.Results` and `$method.Pass`. Methods without ctx are emitted as plain delegation.
- [ ] **Step 5: Write** `dto.FromTodo`, `events.go` (the three builders, as in eda.md §4, using `dto.FromTodo`), and the new `NewTodoRepo`.
- [ ] **Step 6: Run.** `task todo:generate && go build ./... && TEST_DATABASE_SOURCE=... go test ./...`. Expected: PASS.
- [ ] **Step 7: End-to-end check.** Start the app against compose with `driver: postgres`, then `curl -XPOST localhost:8000/v1/todos -d '{"title":"x"}'`. Within about 2s, `SELECT count(*) FROM "watermill_todo.todo.created"` increases by 1, and Jaeger shows the `CreateTodo` span with the same trace ID as the message's `traceparent`.
- [ ] **Step 8: Commit.** `feat(todo): emit todo events through generated outbox repo wrapper`

---

## Self-review notes

- **Spec coverage.** §3.1 is covered by Tasks 1 and 2. §3.2 publish side by Task 1, with the consumer service moved to plan 2. §4 Publishing by Tasks 4, 5 and 6. Forwarder `expire_at` by Task 5. The migrations path fix by Task 4. `conf.Events` by Task 1 (retry settings moved to plan 2, where retry lives). The template tests from §4 by Task 6 Step 1, and the Postgres integration tests by Tasks 4 and 6.
- **Deliberate deviations from eda.md.**
  1. Transactor and Store are built in `NewTodoRepo`, not registered in `data.ProviderSet`, because duplicate Wire types across modules are not allowed.
  2. The forwarder is a router handler reading the `topic` header, not watermill's `forwarder` component, so there is one router server for the app.
  3. `dto.FromTodo` is added in this plan, since it does not exist yet.
  4. The `todo.inbox` migration moves to plan 2.
