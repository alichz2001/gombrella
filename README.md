# Kratos Project Template

A project template for creating new Kratos services with HTTP and gRPC
transports, protobuf-first APIs, Wire dependency injection, OpenAPI generation,
and a small CRUD example.

Use this repository as a starting point for a new service. The included sample
resource is only reference code for API shape, layering, code generation, and
testing. Replace it with your own domain model when creating a real project.

## Create a New Project

1. Copy or generate a repository from this template.
2. Update the Go module path:

```bash
go mod edit -module github.com/your-org/your-service
```

3. Replace existing import paths that reference this template module and update
   the `module=` options in `buf.gen.yaml` to match.
4. Rename the command, service metadata, and sample API package to match your
   service.
5. Replace the sample CRUD resource with your own resource.
6. Regenerate code and verify the project:

```bash
task all
go test ./...
```

## What Is Included

- Kratos HTTP and gRPC server setup.
- Protobuf API definitions and tooling to generate Go bindings.
- OpenAPI generation.
- Wire-based dependency injection.
- Layered `service`, `biz`, and `data` packages.
- An Ent-backed SQL repository for the sample resource.
- Unit tests for the service layer.
- Server-streaming and bidirectional-streaming examples.

## TODO

- [ ] Internationalization (i18n)
- [ ] Native support for event-driven architecture
- [ ] Saga pattern utilities
- [ ] Abstraction for external service initialization
- [ ] Native metrics for interfaces
- [ ] Native logging for interfaces
- [ ] Native tracing for interfaces
- [ ] Native rate limiting for interfaces
- [ ] Native job management with River
- [ ] Native error tracking and management
- [ ] Centralized authentication service
- [ ] Access control module utilities
- [ ] Generate client–server delegation code for internal gRPC interfaces

## Project Layout

```text
services/             Per-service APIs and generated bindings
services/todo/biz/    Domain models, usecases, and repository interfaces
services/todo/data/   Repository implementations and shared storage clients
services/todo/data/ent/ Ent-generated persistence models and database client
                       (handwritten schemas in data/ent/schema/)
services/<service>/pkg/registrar/  Module Wire sets and HTTP/gRPC registration
internal/ent_schema/  Shared BaseModel with UUID ID and audit timestamp mixins
cmd/                  Application entrypoints
configs/              Local configuration
cmd/app/server/       Shared HTTP and gRPC server construction
internal/service/     Transport-facing service methods
internal/biz/         Usecases, entities, errors, repository interfaces
internal/data/        Repository implementations
third_party/          Protobuf dependencies
doc/swagger/          Generated OpenAPI document
```

## API Template Practices

The sample CRUD API demonstrates common conventions for Kratos projects:

- Resource-oriented methods: create, get, list, update, delete.
- HTTP annotations with `google.api.http`.
- Required fields with `google.api.field_behavior`.
- List requests with `page_size`, `page_token`, `filter`, and `order_by`.
- Pagination with `go.einride.tech/aip/pagination`.
- Partial updates with `google.protobuf.FieldMask` and `fieldmask.Update`.
- Streaming RPC definitions for one-way and bidirectional streams.

The data layer translates domain models to and from the generated `data/ent`
package and applies parsed filters and ordering through Ent. Persistence models
stay behind the repository interface; `biz` and `service` do not import them.

## Module dependency injection

Each module composes its `data`, `biz`, and `service` provider sets with its
transport registrars in `services/<service>/pkg/registrar`. Each registrar
receives the shared server, registry, and tracer, wraps the service, registers
it, and returns a module-specific marker, such as `ProfileHTTP` or `TodoGRPC`.

To add a module, include its provider set in `cmd/app/wire.go` and add its
markers to `HTTPServerFinalInjector` and `GRPCServerFinalInjector` for the
transports it serves. `newApp` requires the final markers, which makes Wire
run the registrars before the app starts. Put cross-module internal client
providers in the consuming module's dependency set, like
`ProviderSet_TodoModuleDeps`. Run `task wire` after wiring changes.

The app registers the public Profile and Todo APIs. Admin APIs are not
registered by default.

## Development Commands

For a local PostgreSQL database and Jaeger trace UI, see the
[Docker Compose setup](deployment/local/README.md).

Install [Task](https://taskfile.dev/installation/) and ensure `$(go env GOPATH)/bin`
is on your `PATH`:

```bash
go install github.com/go-task/task/v3/cmd/task@latest
```

List available commands with `task` or `task help`.

Install generators:

```bash
task init
```

Generated outputs are not tracked. Run `task all` after a fresh checkout
before building or testing.

Regenerate API bindings and OpenAPI:

```bash
task api
```

Buf generates service APIs and shared protos from the workspace, excluding
`internal/conf/` (generated by `task config`). Go bindings are written to the
directories declared by each proto's `go_package`, relative to the Go module.
The combined OpenAPI document is generated at
`doc/swagger/openapi.yaml`. New service API directories are discovered automatically.

Proto imports are relative to the Buf module roots (`services/` and `internal/`),
not the importing file. For example, `services/todo/api/v1/admin/todo.proto` uses:

```proto
import "todo/api/share.proto";
import "share_proto/share.proto";
```

The shared files declare distinct protobuf packages (`todo.share` and `share`).
Refer to their types as `.todo.share.TODO` and `.share.Empty`; every shared proto
also needs a `syntax`, `package`, and `go_package` declaration.

Regenerate config protobufs:

```bash
task config
```

Regenerate one service from the repository root:

```bash
task profile:all
task todo:all
```

You can also run `task all` from `services/profile` or `services/todo`.
Each service exposes `api`, `ent`, `internal-client`, `metrics`, and `tracing` tasks. For example,
`task profile:internal-client` regenerates only Profile's internal gRPC clients
from the existing bindings. Service-level API generation leaves the combined
OpenAPI document alone; run root `task api` to refresh it.

Run `task profile:metrics` or `task todo:metrics` to regenerate just the
HTTP and gRPC Prometheus wrappers (including admin APIs). The app uses them
for the public Profile and Todo registrations. The wrappers record handler
duration and outcome in the supplied `prometheus.Registerer`, with an
`interface` label matching the wrapped Go interface (for example, `interface="TodoServiceHTTPServer"`).
`v1.NewTodoServiceServerWithMetrics(todo, "todo", registry)` accepts
a registry created with `prometheus.NewRegistry()`. The app shares one
registry across HTTP and gRPC. Streaming calls are measured until the
handler returns, and requests rejected before the handler are not counted.
Prometheus can scrape the shared registry at `GET /metrics` on the HTTP
server (port `8000` by default). The endpoint has no authentication, so
restrict access to your monitoring network in production.

Run `task profile:tracing` or `task todo:tracing` to regenerate OpenTelemetry
wrappers for HTTP, gRPC (including admin APIs), and repository interfaces.
Wire injects one tracer provider from `internal/tracing` into the app's
server registrars and repositories. The wrappers pass span context to the
handler, including through gRPC streams, and record returned errors.

Tracing is off unless an OTLP/HTTP endpoint is configured in `configs/config.yaml`.
To send traces to a local OpenTelemetry Collector:

```yaml
tracing:
  endpoint: http://localhost:4318/v1/traces
  service_name: gombrella
```

An endpoint without a path uses `/v1/traces`. Use HTTPS for remote collectors.
The provider batches spans and
flushes them during app shutdown. Incoming trace header extraction is not
configured.

Regenerate both services' Ent models, internal clients, metrics and tracing
wrappers, regenerate the app's Wire injector, and tidy the Go module:

```bash
task generate
```

Ent schema definitions live in `services/todo/data/ent/schema/` and embed the
service-local base schema instead of repeating the namespace and ID/time mixins:

```go
type Todo struct {
    baseModel
}
```

`schema/base.go` sets the PostgreSQL namespace to `todo` once for the service.
It embeds the shared `ent_schema.BaseModel` for UUIDs and audit timestamps, then
adds an `entsql.Schema("todo")` mixin. Every new model should embed `baseModel`.
The Todo model overrides only its table name to `todo`, producing `todo.todo`;
its native enum type is `todo.todo_status`.

Ent's `sql/schemaconfig` generation feature makes the client qualify SQL names
automatically, so repositories need no prefixes and do not depend on a session
`search_path`. Runtime overrides, if needed, belong at client construction in
`data` via `ent.AlternateSchema`; the schema definitions remain the defaults.

The generator writes `ent.Todo`, CRUD builders, and the database client to
`services/todo/data/ent/`. To regenerate only Ent:

```bash
go generate ./services/todo/data/ent
```

Run all generation steps, Wire, and module cleanup:

```bash
task all
```

Build:

```bash
task build
```

Test:

```bash
go test ./...
```

## Run Locally

Apply the PostgreSQL migrations before starting the app (requires the
[Atlas CLI](https://atlasgo.io/getting-started#installation)):

```bash
export DATABASE_SOURCE='postgres://postgres:postgres@127.0.0.1:5432/test?sslmode=disable'
task migrate:apply
```

`services/todo/migrations/` starts with a fresh-database migration that creates
the `todo` schema, the `todo.todo_status` native enum, and the `todo.todo` table.
It is not an upgrade migration for an existing deployment. Commit SQL migrations
and `atlas.sum` together. Startup `auto_migrate` is disabled by default: Ent does
not create native PostgreSQL enum types, so SQL migrations must run first.

### Events

`configs/config.yaml` has an `events:` block: `driver` (`gochannel` for tests,
`postgres` or `nats` for the bus), `postgres.poll_interval` (how often each
module's outbox forwarder polls; applies to every driver), `nats.url`, and
`disabled_forwarders` (module names whose outbox forwarder does not run).
Every driver keeps the transactional outbox in PostgreSQL; the driver only
decides where the forwarder publishes and where consumers read.

With `nats`, each topic is a JetStream stream named after it with dots turned
into underscores (`todo.todo.created` → `todo_todo_created`), created on first
publish or subscribe. Each consumer group gets one durable consumer per topic
(`<group>__<stream>`), so a restarted group resumes after its last ack and
replicas of a module share its messages. Streams keep messages until you set
limits on them. Start the local server (JetStream on, host port 4223) with:

```bash
docker compose -f deployment/local/compose.yaml up -d nats
```

Switching an existing setup from `postgres` to `nats` doesn't move old events:
the forwarders publish only events not yet forwarded, and anything already on
the PostgreSQL bus tables stays there.
Each module's outbox tables (`<module>.outbox` and `<module>.outbox_offsets`)
are created at startup if missing, so they need no SQL migration; the module's
schema itself still comes from its migrations. With `postgres`, bus topic tables are auto-created in the `public` schema (dev
shortcut). A bus table created before the BYTEA payload fix (JSON payload) must
be dropped: `public."watermill_todo.todo.created"` and
`public."watermill_offsets_todo.todo.created"`.
`task todo:generate` also generates the outbox repo wrapper
(`services/todo/data/outbox_repo.gen.go`).

Domain and persistence enum values are strings matching protobuf enum names.
Protobuf keeps numeric wire values (for compatibility) and uses the names in
JSON. Service conversions use generated name lookup maps, not switches.
Empty/unspecified values are not valid database statuses. When adding an enum
value, add its SQL migration as well as its domain/proto declarations; do not
rewrite an already-applied migration. Automatic native-enum diff generation
requires additional Atlas composite-schema setup (a Pro feature); the checked-in
SQL migrations can be applied without that feature.

```bash
go run ./cmd/app -conf ./configs
```

Optional PostgreSQL integration tests create isolated temporary databases and
verify native enum storage and schema-qualified queries, including isolation
from a same-named `public.todo` table. The test user needs `CREATEDB` permission:

```bash
TEST_DATABASE_SOURCE="$DATABASE_SOURCE" go test ./services/todo/data -run Postgres
```

The NATS driver test runs against a JetStream server and cleans up its own
stream:

```bash
TEST_NATS_URL=nats://127.0.0.1:4223 go test ./internal/eventbus -run NATS
```

`cmd/eventbench` measures bus throughput for either driver. With `-driver nats`
it deletes and recreates the `todo_todo_created` stream, so point it at a NATS
server whose data you don't need:

```bash
go run ./cmd/eventbench -db "$DATABASE_SOURCE" -n 20000
go run ./cmd/eventbench -db "$DATABASE_SOURCE" -driver nats -nats nats://127.0.0.1:14222
```

Default local ports are configured in `configs/config.yaml`:

- HTTP: `0.0.0.0:8000`
- gRPC: `0.0.0.0:9000`

### Event catalog

Each module documents its events in `services/<module>/doc/`, which follows
EventCatalog's domain layout: `index.mdx` (the domain), `services/`,
`events/<EventName>/index.mdx` and `flows/<Flow>/index.mdx`. Every module is
one domain. You don't write schema files by hand: `task docs:sync` copies the
`.proto` file that defines each event from `services/<module>/event/v1/`.

```bash
task docs:build   # needs Node 22+; writes internal/eventcatalog/_site/dist
task docs:dev     # live preview on http://localhost:3000/doc/ec
```

The app serves the built site at `/doc/ec/` from `server.http.event_catalog_dir`
and logs a warning if the site hasn't been built. EventCatalog
(`@eventcatalog/core`) is BUSL-1.1 licensed: production use is free only for
qualifying organizations (see its LICENSE).

## Docker

```bash
docker build -t <your-image-name> .
docker run --rm -p 8000:8000 -p 9000:9000 \
  -v </path/to/your/configs>:/data/conf \
  <your-image-name>
```
