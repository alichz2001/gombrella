# EDA for gombrella: scope and implementation plan

Status: proposal. Nothing is implemented yet.

Goal: let every module publish and consume events with the same conventions it
already uses for its APIs: proto-first contracts, Wire module sets, registrar
markers, generated wrappers, and per-module generated docs. Events are delivered
reliably through a transactional outbox. All modules' events are browsable in one
EventCatalog site.

## 1. What exists today, and what it means for the design

| Today | What follows from it |
|---|---|
| A single Postgres database. Each module owns a schema (`todo.*`, `profile.*`) and declares it in its Ent base model. | Each module's outbox and inbox tables live in its own schema, so there is no shared events table. Postgres is the default transport, which means no new infrastructure on day one. |
| buf modules at `services/` and `internal/`. `task api` generates Go code and OpenAPI. | Event protos go in each module next to `api/`. The same `buf generate` run produces the Go code, JSON Schema, and AsyncAPI. |
| Strict layering: service holds DTOs, biz holds DOs, data holds POs. | Proto events are a wire format, just like DTOs, so **biz never imports event protos**. Publishing goes through a biz interface that `data` implements. Consuming happens in `service`, which acts as an inbound adapter alongside HTTP and gRPC. |
| Registrars return zero-sized markers (`TodoHTTP`), and `newApp` requires them. | Event handler registration returns an `<Svc>Events` marker. The event router is a `kratos` `transport.Server` added to `newApp`. |
| Code generation uses GoWrap templates (metrics and tracing) and an in-repo generator (`pkg/service_internal_deligator`). | The new protoc plugins live in `pkg/` and are run the same way, through `go run`. |
| `internal/tracing` and the Prometheus registry are already wired. | The new code reuses them. It does not add a third-party OTel wrapper for watermill. |

The pre-existing problem below is fixed in phase 3, because it adds migrations:
todo migrations are stored in `services/todo/data/migrations/`, but
`Taskfile.yml` (`migrate:*`) and CLAUDE.md point to `services/todo/migrations/`.
Resolution: every module keeps its migrations in `services/<module>/data/migrations/`
(profile included), and Taskfile, compose, CLAUDE.md and README point there.

## 2. Target layout

```
internal/share_proto/event/v1/options.proto   custom options: (event) on messages, (consumer) on services
internal/share_proto/event/v1/metadata.proto  EventMetadata, field 1 of every event
templates/gowrap/outbox.tmpl                  outbox repo-wrapper generator (§4)
internal/eventbus/                            core, with no knowledge of any module
  bus.go         Publisher/Subscriber factory from conf.Events (postgres | gochannel; more drivers later)
  router.go      *message.Router wrapped as a kratos transport.Server (Start/Stop)
  marshal.go     proto <-> message, CloudEvents-style metadata (ce_id, ce_type, ce_source, ce_time)
  topic.go       topic name read from the (event) option via proto reflection
  middleware/    tracing (traceparent through internal/tracing), metrics (existing registry),
                 retry, poison queue, recoverer, inbox (idempotency)
  outbox/        tx-bound publisher, forwarder runner (kratos transport.Server), tx-in-ctx helper
pkg/protoc-gen-go-event/      generates typed publish helpers, a handler interface, and a Register func
pkg/protoc-gen-asyncapi/      generates services/<svc>/doc/asyncapi.yaml from event protos
services/<svc>/event/v1/*.proto  the module's event contract (package <svc>.event.v1)
services/<svc>/doc/
  asyncapi.yaml   generated, gitignored
  schemas/        generated JSON Schema (bufbuild protoschema-jsonschema), gitignored
  catalog/        handwritten EventCatalog MDX: service page, flows, ADRs (committed)
eventcatalog/                  a single EventCatalog v5 project that collects every module's doc/
```

## 3. Contracts (proto)

### 3.1 `EventMetadata`: the same on every event

```proto
// internal/share_proto/event/v1/metadata.proto
package share.event.v1;

message EventMetadata {
  string id = 1;                              // UUIDv7, the idempotency key for the inbox
  string type = 2;                            // full proto name, e.g. "todo.event.v1.TodoCreated"
  string version = 3;                         // schema version from the (event) option, e.g. "1.0.0"
  string source = 4;                          // producing module, e.g. "todo"
  string topic = 5;                           // from the (event) option
  google.protobuf.Timestamp occurred_at = 6;  // when the domain fact happened (set by the builder, default now)
  google.protobuf.Timestamp created_at = 7;   // when the event was stored in the outbox
  google.protobuf.Timestamp expire_at = 8;    // optional; expired events are dropped by the forwarder and the consumer
  string aggregate_type = 9;                  // e.g. "todo"
  string aggregate_id = 10;                   // used as the partition and ordering key on brokers
  string correlation_id = 11;                 // the request or flow this event belongs to
  string causation_id = 12;                   // ID of the event or command that caused this one
  string traceparent = 13;                    // W3C trace context, so a consumer span links to the producer
  map<string, string> attributes = 14;        // free-form extension; never business data
}
```

Rules:
- **Every event message has `share.event.v1.EventMetadata metadata = 1;`**
  `protoc-gen-go-event` fails the build when an `(event)` message is missing it
  or has it under another number or name.
- The builder fills in only domain-owned fields: the payload, `aggregate_id`, and
  optionally `occurred_at`, `expire_at` and `attributes`. The outbox store fills in
  everything else: `id`, `type`, `version`, `source`, `topic`, `created_at`,
  `traceparent`, `correlation_id`, and `occurred_at` when it is empty. Builder code
  never repeats these.
- `id`, `type`, `topic`, `aggregate_id`, `expire_at` and `traceparent` are also
  copied into the watermill message headers. Routing, expiry checks and dedup then
  work without unmarshalling the payload. The proto field is the source of truth.
- `eventbus.Event` is `interface{ proto.Message; GetMetadata() *eventv1.EventMetadata }`.
  The getter generated by protoc-gen-go already satisfies it, so there is no
  hand-written glue.

### 3.2 Module events

```proto
// services/todo/event/v1/todo.proto
package todo.event.v1;
import "share_proto/event/v1/options.proto";
import "share_proto/event/v1/metadata.proto";
import "todo/api/todo.proto";   // reuse todo.share.Todo instead of copying fields

message TodoCreatedEvent {
  option (share.event.v1.event) = { topic: "todo.todo.created" version: "1.0.0" aggregate: "todo" ttl: "0s" };
  share.event.v1.EventMetadata metadata = 1;
  todo.share.Todo todo = 2;
}
message TodoUpdatedEvent { /* same shape */ }
message TodoDeletedEvent {
  option (share.event.v1.event) = { topic: "todo.todo.deleted" version: "1.0.0" aggregate: "todo" };
  share.event.v1.EventMetadata metadata = 1;
  string todo_id = 2;
}

// What this module consumes. It drives both the codegen and the docs "receives" list.
service TodoEventHandler {
  option (share.event.v1.consumer) = { group: "todo" };
  rpc OnProfileDeleted(profile.event.v1.ProfileDeleted) returns (google.protobuf.Empty);
}
```

Rules to add to CLAUDE.md:
- The topic is `<svc>.<aggregate>.<past-tense-verb>`. The event message name is `<Aggregate><PastTenseVerb>Event`.
- `(event).ttl` is the default for `expire_at`. Empty or `0s` means the event never expires.
- Evolution is additive only, and `buf breaking` runs on `services/*/event`.
  A breaking change requires a new message or a new topic plus a version bump.
- A module consumes only another module's `event/v1` package, never its `api/` or
  internal packages.
- The envelope lives in watermill metadata. There is no wrapper proto. The payload
  is the raw proto message.

## 4. Runtime design

**Publishing: the outbox repo wrapper (code generated)**

Events come from repo calls, so the outbox wraps the repo interface. A generator
emits a decorator around `biz.<Resource>Repo`. Each method of the decorator runs the
real call and stores its registered events **in the same DB transaction**. Biz code
and the usecase do not change at all.

```
usecase ─► TodoRepoWithTracing ─► TodoRepoWithOutbox.CreateTodo(ctx, t)
                                    │ no builders registered? → call base directly, no tx
                                    └ tx.InTx(ctx, func(ctx) {         (joins an outer tx if ctx has one)
                                         out, err := base.CreateTodo(ctx, t)   writes todo.todo   ┐ one
                                         evs := builders(ctx, out)                                │ Postgres
                                         outbox.Store(ctx, evs...)            writes todo.outbox  ┘ tx
                                      })
forwarder (one per module, in-process): todo.outbox ─► real topic on the bus
```

**Generator.** This is a new GoWrap template, `templates/gowrap/outbox.tmpl`. It is
not a new binary: GoWrap already parses the interface for the tracing and metrics
wrappers in this repo, and it gives the template each method's params, results,
`ReturnsError` and `Pass`. Each module adds one Taskfile line:

```yaml
- '{{.GOWRAP}} -t ../../templates/gowrap/outbox.tmpl -p ./biz -i TodoRepo -o data/outbox_repo.gen.go'
```

**Generated API** (for `CreateTodo(ctx, *model.Todo) (*model.Todo, error)`):

```go
type TodoRepoWithOutbox struct { base biz.TodoRepo; tx outbox.Transactor; store outbox.Store; events *TodoRepoEvents }
func NewTodoRepoWithOutbox(base biz.TodoRepo, tx outbox.Transactor, store outbox.Store) *TodoRepoWithOutbox
func (r *TodoRepoWithOutbox) Events() *TodoRepoEvents

type TodoRepoEvents struct { createTodo TodoRepoCreateTodoEvents; /* one per method */ }
func (e *TodoRepoEvents) CreateTodo() *TodoRepoCreateTodoEvents

// The builder receives ctx and the repo results without the error. It is called
// only on success. Returning nil skips the event, which allows conditional events.
type TodoRepoCreateTodoBuilder func(ctx context.Context, out *model.Todo) (eventbus.Event, error)
func (h *TodoRepoCreateTodoEvents) RegisterEvent(prototype eventbus.Event, build TodoRepoCreateTodoBuilder) *TodoRepoCreateTodoEvents
```

- **Builder arguments.** The builder gets ctx, then the method's results without
  `error`. When a method returns only `error` (`DeleteTodo(ctx, id) error`), it has
  no output, so its builder gets the method's arguments instead:
  `func(ctx, id uuid.UUID) (eventbus.Event, error)`. That is the one deviation from
  "output only", and it applies only to methods with no output.
- **Why `prototype`.** Go methods cannot take type parameters, so the event type is
  passed as a value. `RegisterEvent` checks it at startup: the `(event)` option
  must exist and the `metadata = 1` field must be present, or it panics on
  construction. On every call, the event the builder returns must have the same
  `proto.MessageName` as the prototype. A mismatch fails the tx. The prototype also
  feeds the runtime event registry that docs and debugging use.
- **Multiple builders.** A method can register several events. They are stored in
  registration order in the same tx.
- **Failures roll everything back.** A builder error or a store error rolls back
  the repo write.
- Methods with no registered builders pass straight through with no tx, so read
  methods (`FindByID`, `ListTodos`) cost nothing. Methods without a ctx param are
  passed through unchanged.

**Runtime support** (`internal/eventbus/outbox`, about 150 lines in total):

- `Transactor{ InTx(ctx, func(ctx) error) error }` stores the ent `*Tx` (and its
  `*sql.Tx`) in ctx. When ctx already has a tx, it joins that tx, so usecase-level
  transactions and nested repo calls compose.
- `Store{ Store(ctx, ...eventbus.Event) error }` fills `EventMetadata` (§3.1),
  marshals the event, and publishes through a watermill-sql publisher bound to the
  ctx `*sql.Tx` and decorated with `forwarder.NewPublisher`. Watermill requires one
  publisher per tx, and the publisher is cheap to create. It errors if ctx has no tx.
- **Repo requirement.** Base repos must take their DB handle from ctx
  (`r.data.DB(ctx).Todo...` in place of `r.data.db.Todo...`). `Data.DB(ctx)`
  returns the tx client when one is present. This is a mechanical change in each
  data repo.

**Using it in todo** (`services/todo/data/`):

```go
// todo.go: constructor order. Tracing is outermost, so the span covers the tx and the outbox write.
func NewTodoRepo(data *Data, tx outbox.Transactor, store outbox.Store, provider trace.TracerProvider) biz.TodoRepo {
	repo := NewTodoRepoWithOutbox(&todoRepo{data: data}, tx, store)
	registerTodoEvents(repo.Events())
	return NewTodoRepoWithTracing(repo, provider.Tracer(...))
}

// events.go: DO → event proto. The proto is the PO role for the bus, so it stays inside data.
func registerTodoEvents(e *TodoRepoEvents) {
	e.CreateTodo().RegisterEvent(&eventv1.TodoCreatedEvent{}, func(ctx context.Context, out *model.Todo) (eventbus.Event, error) {
		return &eventv1.TodoCreatedEvent{
			Metadata: &sharev1.EventMetadata{AggregateId: out.ID.String(), OccurredAt: timestamppb.New(out.CreatedAt)},
			Todo:     dto.FromTodo(out),
		}, nil
	})
	e.UpdateTodo().RegisterEvent(&eventv1.TodoUpdatedEvent{}, /* same shape */)
	e.DeleteTodo().RegisterEvent(&eventv1.TodoDeletedEvent{}, func(ctx context.Context, id uuid.UUID) (eventbus.Event, error) {
		return &eventv1.TodoDeletedEvent{Metadata: &sharev1.EventMetadata{AggregateId: id.String()}, TodoId: id.String()}, nil
	})
}
```

- `data.ProviderSet` gains `outbox.NewTransactor`, `outbox.NewStore` and the Data's
  `*sql.DB`. Store and Transactor are created per module, because each module's
  outbox table lives in its own schema (`todo.outbox`).
- **Layering check.** `biz` sees only `biz.TodoRepo`. `Events()`, the protos and
  the builders all live in `data`. `dto.FromTodo` (DO → `todo.share.Todo`) already
  belongs to the todo module and is reused, not duplicated. If importing `dto` from
  `data` crosses an arrow, the builder converts inline.

**Forwarder.** It subscribes to `<svc>.outbox` and republishes to the configured
bus, dropping events whose `expire_at` has passed. It runs as a kratos server, so
it starts and stops with the app.

**Table creation.** Outbox tables are created at startup, not by per-module SQL
migrations. Each module's outbox registrar calls `outbox.InitSchema`, which runs
watermill's `SubscribeInitialize` (`CREATE ... IF NOT EXISTS`) before any server
accepts requests. The tx-bound publisher cannot do this itself, because watermill
forbids `AutoInitializeSchema` on a tx publisher. The module's schema still comes
from its own migrations.

**Tests.**
- The template output is tested on `TodoRepo` with a fake base, a fake Transactor
  and a fake Store. The tests check that builders get the outputs, that a nil event
  is skipped, that a prototype mismatch is an error, that a builder error means the
  store is not called and the error is returned, and that methods with no builders
  pass through.
- Integration tests in Postgres check two things. If the repo write fails, no
  outbox row is written. If the store fails, the todo row is rolled back.

**Consuming**

- The generated `TodoEventHandlerServer` interface is implemented in
  `services/todo/service/events.go`. It converts proto to DO, calls the usecase, and
  returns a biz error.
- The registrar calls `RegisterTodoEventHandler(router, impl, ...)`, wraps it with
  metrics and tracing middleware, and returns a `TodoEvents{}` marker.
  `appProviders` requires that marker.
- Delivery is at-least-once. The `inbox` middleware stores the message ID in
  `<svc>.inbox` inside the handler's tx. A duplicate is acked and skipped.
  Watermill's own `Deduplicator` is in-memory only, so it is not enough.
- The middleware order is: recoverer, tracing, metrics, retry (with
  `Permanent`/`RetryAfter` driven by `gerrors` retry metadata), poison queue to
  `<group>.poison`, then inbox.

**Bus abstraction:** `message.Publisher` and `message.Subscriber` are already the
abstraction, so no wrapper is added on top. `conf.Events.driver` selects the backend:

| driver | phase | use |
|---|---|---|
| `gochannel` | 2 | unit and integration tests |
| `postgres` (watermill-sql) | 2 | default, no new infra. Consumer groups need the default schema, not the queue schema. |
| `nats` / `kafka` / `amqp` | later, on demand | added when one is actually needed. Each driver is one case in `bus.go`. |

**Config:** add `Events` to `internal/conf/conf.proto` with these fields: driver,
postgres poll and ack-deadline settings, retry settings, and per-module forwarder
on/off. `wireApp` then takes a `*conf.Events`.

## 5. Docs pipeline (EventCatalog)

```
buf generate (task api)
  ├─ protoschema-jsonschema ─► services/<svc>/doc/schemas/*.json
  └─ protoc-gen-asyncapi    ─► services/<svc>/doc/asyncapi.yaml  (send = (event) messages,
                                                                  receive = (consumer) rpcs)
task docs:catalog
  eventcatalog/ generators: @eventcatalog/generator-asyncapi, one entry per services/*/doc/asyncapi.yaml
                + copy services/*/doc/catalog/** over the generated pages
  npm run build ─► eventcatalog/dist (static, base: "/catalog")
task docs:serve   → astro preview or the nginx service in deployment/local/compose.yaml
```

- There is one domain per bounded context and one EventCatalog service per module.
  Each module's `doc/` folder is the source of truth, and `eventcatalog/` stays a
  thin build shell.
- Serving: a static `dist/` behind nginx in compose. The Go binary does not embed
  the catalog. If you want it on the app port, an optional
  `http.FileServer` on `/catalog` reading `dist/` is about 5 lines.
- Fallback, if the AsyncAPI generator does not fit (for example, `$ref` resolution
  to the JSON Schema files fails): emit EventCatalog MDX directly from
  `protoc-gen-asyncapi`'s model. The catalog format is just frontmatter plus a
  `schemaPath`.

## 6. Phases

Each phase can be merged on its own and leaves `go test ./...` green.

| # | Phase | Deliverables | Done when |
|---|---|---|---|
| 0 | **Spikes** (about 1 day) | (a) An Ent tx feeding a watermill-sql v4 publisher (`TxFromStdSQL` needs a `*sql.Tx`: open `*sql.DB` yourself and use `entsql.OpenDB`, or the `sql/execquery` feature). (b) `generator-asyncapi` resolving `$ref` to the local JSON Schema files. (c) The EventCatalog v5 licence check (see risks). | Three short notes appended to this doc. Each picks an option or falls back. |
| 1 | **Contracts** | `options.proto`, `metadata.proto`, `todo/event/v1` (Created/Updated/Deleted) and `profile/event/v1` protos, `buf breaking` in CI, `conf.Events` | `task api` generates them, and lint passes |
| 2 | **Core bus** | `internal/eventbus`: factory, marshaler (metadata ↔ headers), topic, router server, middleware, gochannel tests | A round-trip test with tracing and metrics asserts pass |
| 3a | **Outbox runtime** | `outbox.Transactor` (joins an outer tx), `outbox.Store` (fills metadata), `Data.DB(ctx)`, startup creation of `todo.outbox`, the migrations path fix, forwarder server with `expire_at` drop | Store and Transactor unit tests. Integration test: rollback leaves no outbox row |
| 3b | **Outbox codegen and todo** | `templates/gowrap/outbox.tmpl`, the Taskfile line, `services/todo/data/events.go`, `NewTodoRepo` wiring, todo repo switched to `DB(ctx)` | Template tests from §4 pass. Create, update and delete todo each produce exactly one event on the bus, with full metadata and a linked trace |
| 4 | **Codegen and wiring** | `protoc-gen-go-event`, Taskfile hooks per module, registrar markers, `appProviders`, reference flow: profile publishes `ProfileDeleted` and todo consumes it | End-to-end with compose Postgres |
| 5 | **Docs** | `protoc-gen-asyncapi`, protoschema plugin in `buf.gen.yaml`, `services/*/doc/`, the `eventcatalog/` project, `task docs:*`, compose service, CI build | `task docs:serve` shows both modules, their events, schemas, and producers and consumers |
| 6 | **Guidelines** | CLAUDE.md layering rows for events, an "Add an event" checklist, README TODO ticked | A new event can be added by following the checklist alone |

Phases 2 and 5 depend only on phase 1, so they can run in parallel. Phase 3b can
start once 3a's `Transactor` and `Store` interfaces are fixed, because its tests
use fakes.

## 7. Risks and open decisions

- **EventCatalog licensing.** v5 verifies a `license.jwt`. It is free for
  organisations under $10M in revenue or funding, and others need a paid licence.
  The generators are MIT. Confirm this before phase 5. If it does not fit, pin the
  last fully-OSS major or use the direct-MDX fallback.
- **watermill-sql on Postgres.** The default schema is polling-based (about 1s
  latency) and supports consumer groups. The queue schema has no consumer groups.
  This is fine as a default, but move to NATS or Kafka for high throughput.
- **Ent and the `*sql.Tx` bridge** is the one unverified integration (spike 0a).
- **Ordering:** watermill-sql keeps order within a topic. Nothing in this plan
  guarantees per-aggregate ordering on future brokers until a partition key
  (`aggregate_id` metadata) is used. The metadata key is reserved now.
- **Out of scope:** sagas and process managers (listed separately in the README
  TODO), event sourcing, a schema registry, and replay tooling.
