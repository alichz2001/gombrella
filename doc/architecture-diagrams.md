# Architecture Diagrams

> Visual representation of Gombrella's modular monolith architecture.

---

## 1. Layered Architecture Flow

```
┌──────────────────────────────────────────────────────────────────────────────┐
│                                    CLIENT                                     │
│                    (HTTP / gRPC / WebSocket Clients)                          │
└──────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                                  DTO LAYER                                     │
│  ┌────────────────────────────────────────────────────────────────────────┐  │
│  │              services/<service>/api/v1/*.proto                          │  │
│  │                                                                        │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐  │  │
│  │  │  Create<Resource>Request  Get<Resources>Request                   │  │  │
│  │  │  List<Resources>Request  Update<Resources>Request                 │  │  │
│  │  │  Delete<Resources>Request                                         │  │  │
│  │  │                                                                  │  │  │
│  │  │  Response Types:                                                 │  │  │
│  │  │  - <Resource> (single)                                           │  │  │
│  │  │  - <Resources>Set (paginated list)                               │  │  │
│  │  │  - google.protobuf.Empty (for deletes)                           │  │  │
│  │  │                                                                  │  │  │
│  │  │  Streaming Types:                                                │  │  │
│  │  │  - <Resource>Event (server streaming)                            │  │  │
│  │  │  - Sync<Resources>Request (bidirectional)                        │  │  │
│  │  └─────────────────────────────────────────────────────────────────┘  │  │
│  └────────────────────────────────────────────────────────────────────────┘  │
│                                      ▲                                        │
│              Generated Go stubs (pb.go files)                                │
└──────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                               SERVICE LAYER                                    │
│  ┌────────────────────────────────────────────────────────────────────────┐  │
│  │                    services/<service>/service/*.go                      │  │
│  │                                                                        │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐  │  │
│  │  │  TodoService / ProfileService / [YourService]                    │  │  │
│  │  │                                                                  │  │  │
│  │  │  Responsibilities:                                               │  │  │
│  │  │  • Embed Unimplemented<Service>Server                            │  │  │
│  │  │  • Parse & validate incoming DTOs                                │  │  │
│  │  │  • Convert DTO → DO (convert<Resource>)                          │  │  │
│  │  │  • Call usecase (uc.Method(ctx, ...))                            │  │  │
│  │  │  • Convert DO → DTO (inline at return)                           │  │  │
│  │  │  • Parse filtering/ordering/pagination                           │  │  │
│  │  │  • Apply fieldmask for partial updates                           │  │  │
│  │  │  • Return biz errors (no storage access)                          │  │  │
│  │  └─────────────────────────────────────────────────────────────────┘  │  │
│  │                                                                        │  │
│  │  Conversion Helpers:                                                   │  │  │
│  │  • convertTodo(in *api.Todo) *model.Todo                              │  │
│  │  • convertTodoReply(in *model.Todo) *api.Todo                         │  │
│  │  • newTodoEvent(action, todo) *v2.TodoEvent                          │  │
│  └────────────────────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                               BUSINESS LAYER                                   │
│  ┌────────────────────────────────────────────────────────────────────────┐  │
│  │                    services/<service>/biz/*.go                          │  │
│  │                                                                        │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐  │  │
│  │  │  TodoUsecase / ProfileUsecase / [YourUsecase]                    │  │  │
│  │  │                                                                  │  │  │
│  │  │  Responsibilities:                                               │  │  │
│  │  │  • Own Domain Objects (DO)                                       │  │  │
│  │  │  • Implement usecases (Get, List, Create, Update, Delete)         │  │  │
│  │  │  • Declare repo interface (TodoRepo)                             │  │  │
│  │  │  • Build typed errors (ErrTodoNotFound, ErrTodoInvalidArgument)  │  │  │
│  │  │  • Provide ListOption helpers (ListFilter, ListOrderBy, etc.)    │  │  │
│  │  │                                                                  │  │  │
│  │  │  Domain Object (DO):                                             │  │  │
│  │  │  ┌─────────────────────────────────────────────────────────────┐ │  │  │
│  │  │  │  type Todo struct {                                         │ │  │  │
│  │  │  │    ID        uuid.UUID                                      │ │  │  │
│  │  │  │    Title     string                                          │ │  │  │
│  │  │  │    Content   string                                          │ │  │  │
│  │  │  │    Completed  bool                                           │ │  │  │
│  │  │  │    Status    TodoStatus                                      │ │  │  │
│  │  │  │    CreatedAt  time.Time                                      │ │  │  │
│  │  │  │    UpdatedAt  time.Time                                      │ │  │  │
│  │  │  │  }                                                           │ │  │  │
│  │  │  │  (No proto, no storage tags - pure business model)           │ │  │  │
│  │  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  │  └─────────────────────────────────────────────────────────────────┘  │  │
│  │                                                                        │  │
│  │  Repo Interface:                                                       │  │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐  │  │
│  │  │  type TodoRepo interface {                                      │  │  │
│  │  │    FindByID(ctx context.Context, id uuid.UUID) (*Todo, error)  │  │  │
│  │  │    ListTodos(ctx context.Context, opts ...ListOption) ([]*Todo,error)│ │  │
│  │  │    CreateTodo(ctx context.Context, todo *Todo) (*Todo, error)   │  │  │
│  │  │    UpdateTodo(ctx context.Context, todo *Todo) (*Todo, error)   │  │  │
│  │  │    DeleteTodo(ctx context.Context, id uuid.UUID) error          │  │  │
│  │  │  }                                                              │  │  │
│  │  └─────────────────────────────────────────────────────────────────┘  │  │
│  │                                                                        │  │
│  │  ListOption Pattern:                                                   │  │  │
│  │  type ListOption func(*ListOptions)                                    │  │
│  │  type ListOptions struct {                                              │  │
│  │    Filter  filtering.Filter                                             │  │
│  │    OrderBy ordering.OrderBy                                             │  │
│  │    Offset  int                                                          │  │
│  │    Limit   int                                                          │  │
│  │  }                                                                      │  │
│  └────────────────────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                               DATA LAYER                                       │
│  ┌────────────────────────────────────────────────────────────────────────┐  │
│  │                    services/<service>/data/*.go                         │  │
│  │                                                                        │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐  │  │
│  │  │  Data (Shared Storage Client)                                    │  │  │
│  │  │  ┌─────────────────────────────────────────────────────────────┐ │  │  │
│  │  │  │  type Data struct {                                         │ │  │  │
│  │  │  │    sql    *sql.DB  (connection pool)                        │ │  │  │
│  │  │  │    db     *ent.Client  (Ent database client)                │ │  │  │
│  │  │  │    driver string  (postgres/nats)                           │ │  │  │
│  │  │  │    debug  bool                                              │ │  │  │
│  │  │  │  }                                                           │ │  │  │
│  │  │  │                                                              │ │  │  │
│  │  │  │  Methods:                                                    │ │  │  │
│  │  │  │  • DB(ctx) - Returns Ent client bound to outbox tx          │ │  │  │
│  │  │  │  • SQL() - Returns underlying *sql.DB                       │ │  │  │
│  │  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  │  │  │                                                              │ │  │  │
│  │  │  │  Responsibilities:                                           │ │  │  │
│  │  │  │  • Owns long-lived storage clients                          │ │  │  │
│  │  │  │  • Provides DB() method for outbox-aware queries            │ │  │  │
│  │  │  │  • Manages connection pooling                               │ │  │  │
│  │  │  │  • Handles auto-migration (dev only)                        │ │  │  │
│  │  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  │  │                                                                  │  │  │
│  │  │  ┌─────────────────────────────────────────────────────────────┐ │  │  │
│  │  │  │  Repo Implementation (e.g., TodoRepo)                        │ │  │  │
│  │  │  │  ┌─────────────────────────────────────────────────────────┐ │  │  │
│  │  │  │  │  type TodoRepo struct {                                 │ │  │  │
│  │  │  │  │    data *Data                                           │ │  │  │
│  │  │  │  │  }                                                       │ │  │  │
│  │  │  │  │                                                          │ │  │  │
│  │  │  │  │  Implementation:                                         │ │  │  │
│  │  │  │  │  • Implement repo interface methods                      │ │  │  │
│  │  │  │  │  • Convert DO → PO for writes (new<Todo>)               │ │  │  │
│  │  │  │  │  • Convert PO → DO for reads (toBiz)                    │ │  │  │
│  │  │  │  │  • Translate ListOptions to Ent queries                  │ │  │  │
│  │  │  │  │  • Map driver errors to biz errors                       │ │  │  │
│  │  │  │  └─────────────────────────────────────────────────────────┘ │  │  │
│  │  │  │                                                              │ │  │  │
│  │  │  │  Constructor (returns interface, never concrete):           │ │  │  │
│  │  │  │  │  func NewTodoRepo(d *Data, ...) biz.TodoRepo             │ │  │  │
│  │  │  │  └─────────────────────────────────────────────────────────┘ │  │  │
│  │  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  │  └─────────────────────────────────────────────────────────────────┘  │  │
│  └────────────────────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                          PERSISTENCE LAYER (Ent Models)                       │
│  ┌────────────────────────────────────────────────────────────────────────┐  │
│  │                    services/<service>/data/ent/*.go                     │  │
│  │                                                                        │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐  │  │
│  │  │  Ent Schema Definitions                                          │  │  │
│  │  │  ┌─────────────────────────────────────────────────────────────┐ │  │  │
│  │  │  │  // services/<service>/data/ent/schema/base.go               │ │  │  │
│  │  │  │  ┌─────────────────────────────────────────────────────────┐ │  │  │
│  │  │  │  │  type baseModel struct {                                │ │  │  │
│  │  │  │  │    ent_schema.BaseModel  // UUID + audit timestamps     │ │  │  │
│  │  │  │  │  }                                                       │ │  │  │
│  │  │  │  │                                                          │ │  │  │
│  │  │  │  │  func (b baseModel) Mixin() []ent.Mixin {               │ │  │  │
│  │  │  │  │    return append(b.BaseModel.Mixin(), namespaceMixin{}) │ │  │  │
│  │  │  │  │  }                                                       │ │  │  │
│  │  │  │  │                                                          │ │  │  │
│  │  │  │  │  type namespaceMixin struct {                            │ │  │  │
│  │  │  │  │    mixin.Schema                                          │ │  │  │
│  │  │  │  │  }                                                       │ │  │  │
│  │  │  │  │                                                          │ │  │  │
│  │  │  │  │  func (namespaceMixin) Annotations() []schema.Annotation │ │  │  │
│  │  │  │  │    return []schema.Annotation{                          │ │  │  │
│  │  │  │  │      entsql.Schema("todo")  // PostgreSQL schema        │ │  │  │
│  │  │  │  │    }                                                     │ │  │  │
│  │  │  │  │  }                                                       │ │  │  │
│  │  │  │  └─────────────────────────────────────────────────────────┘ │  │  │
│  │  │  │                                                              │ │  │  │
│  │  │  │  ┌─────────────────────────────────────────────────────────┐ │  │  │
│  │  │  │  │  type Todo struct {                                     │ │  │  │
│  │  │  │  │    baseModel  // Embeds BaseModel + namespaceMixin      │ │  │  │
│  │  │  │  │                                                          │ │  │  │
│  │  │  │  │    // Field definitions                                  │ │  │  │
│  │  │  │  │    schema.String("title")                               │ │  │  │
│  │  │  │  │    schema.String("content")                              │ │  │  │
│  │  │  │  │    schema.Bool("completed")                              │ │  │  │
│  │  │  │  │    schema.Enum("status", "todo_status")                  │ │  │  │
│  │  │  │  │    // ...                                                │ │  │  │
│  │  │  │  │  }                                                       │ │  │  │
│  │  │  │  │  (No ID - BaseModel provides UUID automatically)        │ │  │  │
│  │  │  │  └─────────────────────────────────────────────────────────┘ │  │  │
│  │  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  │  │  │                                                              │ │  │  │
│  │  │  │  Generated Files (data/ent/*.go - never edit by hand):      │ │  │  │
│  │  │  │  • ent.Todo  - Entity definition                            │ │  │  │
│  │  │  │  • ent.Profile - Entity definition                          │ │  │  │
│  │  │  │  • ent.Client  - Database client                            │ │  │  │
│  │  │  │  • CRUD builders (create, update, delete, etc.)             │ │  │  │
│  │  │  │  • hooks/hook.go  - Ent hooks                               │ │  │  │
│  │  │  │  • predicate/predicate.go  - Query predicates               │ │  │  │
│  │  │  │  • migrate/migrate.go  - Migration definitions               │ │  │  │
│  │  │  │  • mutation.go  - Transaction mutations                     │ │  │  │
│  │  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  │  └─────────────────────────────────────────────────────────────────┘  │  │
│  └────────────────────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                          PERSISTENCE LAYER (SQL Migrations)                    │
│  ┌────────────────────────────────────────────────────────────────────────┐  │
│  │                    services/<service>/data/migrations/*.sql            │  │
│  │                                                                        │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐  │  │
│  │  │  Migration File Example (20261125000000_initial.sql):          │  │  │
│  │  │  ┌─────────────────────────────────────────────────────────────┐ │  │  │
│  │  │  │  CREATE SCHEMA IF NOT EXISTS "todo";                       │  │  │
│  │  │  │  ┌─────────────────────────────────────────────────────────┐ │  │  │
│  │  │  │  │  CREATE TYPE "todo"."todo_status" AS ENUM (             │ │  │  │
│  │  │  │  │    'TODO_STATUS_ACTIVE',                                 │  │  │  │
│  │  │  │  │    'TODO_STATUS_COMPLETED',                              │  │  │  │
│  │  │  │  │    'TODO_STATUS_DELETED'                                 │  │  │  │
│  │  │  │  │  );                                                      │  │  │  │
│  │  │  │  │                                                          │  │  │  │
│  │  │  │  │  CREATE TABLE "todo"."todo" (                           │  │  │  │
│  │  │  │  │    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),     │  │  │  │
│  │  │  │  │    "title" TEXT NOT NULL,                               │  │  │  │
│  │  │  │  │    "content" TEXT,                                      │  │  │  │
│  │  │  │  │    "completed" BOOLEAN,                                  │  │  │  │
│  │  │  │  │    "status" "todo"."todo_status" DEFAULT 'TODO_STATUS_ACTIVE',│  │  │  │
│  │  │  │  │    "created_at" TIMESTAMPTZ NOT NULL,                   │  │  │  │
│  │  │  │  │    "updated_at" TIMESTAMPTZ NOT NULL,                   │  │  │  │
│  │  │  │  │    CONSTRAINT todo_pkey PRIMARY KEY ("id")              │  │  │  │
│  │  │  │  │  );                                                      │  │  │  │
│  │  │  │  │                                                          │  │  │  │
│  │  │  │  │  CREATE INDEX IF NOT EXISTS "todo_created_at_idx" ON    │  │  │  │
│  │  │  │  │    "todo"."todo" ("created_at");                        │  │  │  │
│  │  │  │  │                                                          │  │  │  │
│  │  │  │  │  CREATE INDEX IF NOT EXISTS "todo_completed_idx" ON     │  │  │  │
│  │  │  │  │    "todo"."todo" ("completed");                         │  │  │  │
│  │  │  │  │                                                          │  │  │  │
│  │  │  │  │  CREATE INDEX IF NOT EXISTS "todo_status_idx" ON        │  │  │  │
│  │  │  │  │    "todo"."todo" ("status");                            │  │  │  │
│  │  │  │  └─────────────────────────────────────────────────────────┘ │  │  │
│  │  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  │  │  │                                                              │ │  │  │
│  │  │  │  ┌─────────────────────────────────────────────────────────┐ │  │  │
│  │  │  │  │  Outbox Tables (auto-created, no migration needed):     │  │  │
│  │  │  │  │  CREATE TABLE "todo"."outbox" (                         │  │  │  │
│  │  │  │  │    "event_id" UUID PRIMARY KEY,                        │  │  │  │
│  │  │  │  │    "event_data" BYTEA NOT NULL,                        │  │  │  │
│  │  │  │  │    "forwarded_at" TIMESTAMPTZ                          │  │  │  │
│  │  │  │  │  );                                                      │  │  │  │
│  │  │  │  │                                                          │  │  │  │
│  │  │  │  │  CREATE TABLE "todo"."outbox_offsets" (                 │  │  │  │
│  │  │  │  │    "topic" TEXT NOT NULL,                               │  │  │  │
│  │  │  │  │    "offset" BIGINT NOT NULL,                           │  │  │  │
│  │  │  │  │    PRIMARY KEY ("topic")                                │  │  │  │
│  │  │  │  │  );                                                      │  │  │  │
│  │  │  │  └─────────────────────────────────────────────────────────┘ │  │  │
│  │  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  │  │  │                                                              │ │  │  │
│  │  │  │  Key Points:                                                 │ │  │  │
│  │  │  │  • SQL migrations are reviewed and versioned                 │ │  │  │
│  │  │  │  • Commit migrations with atlas.sum                          │ │  │  │
│  │  │  │  • Native PostgreSQL enum types require SQL migration        │ │  │  │
│  │  │  │  • Ent does not create enum types automatically              │ │  │  │
│  │  │  │  • Each service's tables belong to its schema namespace       │ │  │  │
│  │  │  │  • Ent's sql/schemaconfig auto-qualifies names               │  │  │  │
│  │  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  │  └─────────────────────────────────────────────────────────────────┘  │  │
│  └────────────────────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                        EVENT BUS (NATS / PostgreSQL)                           │
│  ┌────────────────────────────────────────────────────────────────────────┐  │
│  │                    internal/eventbus/*.go                               │  │
│  │                                                                        │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐  │  │
│  │  │  Outbox Pattern Implementation                                    │  │  │
│  │  │                                                                  │  │  │
│  │  │  ┌─────────────────────────────────────────────────────────────┐ │  │  │
│  │  │  │  Write Transaction (in repo implementation):                 │ │  │  │
│  │  │  │  ┌─────────────────────────────────────────────────────────┐ │ │  │  │
│  │  │  │  │  1. Write data to database via repo                     │ │ │  │  │
│  │  │  │  │  2. Write event to outbox table (same transaction)      │ │ │  │  │
│  │  │  │  │  3. Commit transaction                                   │ │ │  │  │
│  │  │  │  └─────────────────────────────────────────────────────────┘ │ │  │  │
│  │  │  │                                                              │ │ │  │  │
│  │  │  │  ┌─────────────────────────────────────────────────────────┐ │ │  │  │
│  │  │  │  │  Forwarder (background goroutine):                       │ │ │  │  │
│  │  │  │  │  • Polls outbox table for unforwarded events             │ │ │  │  │
│  │  │  │  │  • Publishes to NATS topics or PostgreSQL bus            │ │ │  │  │
│  │  │  │  │  • Updates outbox_offsets to mark as forwarded          │ │ │  │  │
│  │  │  │  │  • Configurable poll_interval in config.yaml             │ │ │  │  │
│  │  │  │  └─────────────────────────────────────────────────────────┘ │ │  │  │
│  │  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  │  │                                                                  │  │  │
│  │  │  ┌─────────────────────────────────────────────────────────────┐ │  │  │
│  │  │  │  Event Topics (NATS):                                        │  │  │  │
│  │  │  │  • Naming: <service>.<resource>.<action>                     │  │  │  │
│  │  │  │  • Examples:                                                 │  │  │  │
│  │  │  │    - profile.profile.created                                 │  │  │  │
│  │  │  │    - todo.todo.updated                                       │  │  │  │
│  │  │  │    - todo.todo.deleted                                       │  │  │  │
│  │  │  │  • JetStream Streams: dots → underscores (todo_todo_created) │  │  │  │
│  │  │  │  • Consumer groups provide exactly-once delivery            │  │  │  │
│  │  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  │  │                                                                  │  │  │
│  │  │  ┌─────────────────────────────────────────────────────────────┐ │  │  │
│  │  │  │  PostgreSQL Bus:                                             │  │  │  │
│  │  │  │  • Tables: <module>.outbox, <module>.outbox_offsets          │  │  │  │
│  │  │  │  • Auto-created at startup                                   │  │  │  │
│  │  │  │  • Forwarder polls and publishes to watermill bus            │  │  │  │
│  │  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  │  └─────────────────────────────────────────────────────────────────┘  │  │
│  └────────────────────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────────────────────┘
```

---

## 2. Request Flow Diagram

```
┌──────────────────────────────────────────────────────────────────────────────┐
│                              HTTP/gRPC Request                                 │
└──────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                        cmd/app/server (HTTP/gRPC Servers)                     │
│  ┌────────────────────────────────────────────────────────────────────────┐  │
│  │  ┌─────────────────────────────────────────────────────────────────┐  │  │
│  │  │  HTTP Server (port 8000)                                        │  │  │
│  │  │  • Registered handlers from service layer                       │  │  │
│  │  │  • Metrics middleware                                            │  │  │
│  │  │  • Tracing middleware                                            │  │  │
│  │  │  • EventCatalog static files at /doc/ec/                        │  │  │
│  │  └─────────────────────────────────────────────────────────────────┘  │  │
│  │                                                                        │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐  │  │
│  │  │  gRPC Server (port 9000)                                        │  │  │
│  │  │  • Registered handlers from service layer                       │  │  │
│  │  │  • Metrics middleware                                            │  │  │
│  │  │  • Tracing middleware                                            │  │  │
│  │  └─────────────────────────────────────────────────────────────────┘  │  │
│  └────────────────────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                              Wire Injector                                    │
│  ┌────────────────────────────────────────────────────────────────────────┐  │
│  │  cmd/app/wire.go                                                       │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐  │  │
│  │  │  appProviders = wire.NewSet(                                     │  │  │
│  │  │    server.ProviderSet,                                           │  │  │
│  │  │    metrics.ProviderSet_Metrics,                                  │  │  │
│  │  │    eventcatalog.ProviderSet_EventCatalog,                        │  │  │
│  │  │    tracing.ProviderSet_Tracing,                                  │  │  │
│  │  │    eventbus.ProviderSet,                                         │  │  │
│  │  │    profileregistrar.ProviderSet_ProfileModule,                   │  │  │
│  │  │    todoregistrar.ProviderSet_TodoModule,                         │  │  │
│  │  │    ...                                                             │  │  │
│  │  │  )                                                                │  │  │
│  │  └─────────────────────────────────────────────────────────────────┘  │  │
│  └────────────────────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                               Service Layer                                   │
│  ┌────────────────────────────────────────────────────────────────────────┐  │
│  │  services/<service>/service/*.go                                       │  │
│  │                                                                        │  │
│  │  Request Flow:                                                         │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐  │  │
│  │  │  func (s *TodoService) GetTodo(ctx context.Context, req *GetTodoRequest) │  │  │
│  │  │    (*api.Todo, error) {                                           │  │  │
│  │  │                                                                  │  │  │
│  │  │    1. Parse & validate incoming DTO                               │  │  │
│  │  │       id, err := parseTodoID(req.GetId())                        │  │  │
│  │  │                                                                  │  │  │
│  │  │    2. Convert DTO → DO                                            │  │  │
│  │  │       (no conversion needed for Get, only ID)                     │  │  │
│  │  │                                                                  │  │  │
│  │  │    3. Call usecase                                                │  │  │
│  │  │       todo, err := s.uc.GetTodo(ctx, id)                         │  │  │
│  │  │                                                                  │  │  │
│  │  │    4. Convert DO → DTO (inline at return)                        │  │  │
│  │  │       return &api.Todo{...}, nil                                 │  │  │
│  │  │                                                                  │  │  │
│  │  │    }                                                             │  │  │
│  │  └─────────────────────────────────────────────────────────────────┘  │  │
│  └────────────────────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                              Business Layer                                   │
│  ┌────────────────────────────────────────────────────────────────────────┐  │
│  │  services/<service>/biz/*.go                                           │  │
│  │                                                                        │  │
│  │  Usecase Implementation:                                               │  │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐  │  │
│  │  │  type TodoUsecase struct {                                      │  │  │
│  │  │    repo          TodoRepo                                        │  │  │
│  │  │    profileClient v1.ProfileServiceClient                          │  │  │
│  │  │  }                                                               │  │  │
│  │  │                                                                  │  │  │
│  │  │  func (uc *TodoUsecase) GetTodo(ctx context.Context, id uuid.UUID) │  │  │
│  │  │    (*model.Todo, error) {                                        │  │  │
│  │  │                                                                  │  │  │
│  │  │    1. Validate input                                              │  │  │
│  │  │       if id == uuid.Nil {                                        │  │  │
│  │  │         return nil, ErrTodoInvalidArgument                       │  │  │
│  │  │       }                                                          │  │  │
│  │  │                                                                  │  │  │
│  │  │    2. Call repo (interface, not concrete)                        │  │  │
│  │  │       return uc.repo.FindByID(ctx, id)                           │  │  │
│  │  │                                                                  │  │  │
│  │  │    }                                                             │  │  │
│  │  └─────────────────────────────────────────────────────────────────┘  │  │
│  └────────────────────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                              Data Layer                                       │
│  ┌────────────────────────────────────────────────────────────────────────┐  │
│  │  services/<service>/data/*.go                                          │  │
│  │                                                                        │  │
│  │  Repository Implementation:                                            │  │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐  │  │
│  │  │  type TodoRepo struct {                                         │  │  │
│  │  │    data *Data                                                   │  │  │
│  │  │  }                                                              │  │  │
│  │  │                                                                  │  │  │
│  │  │  func (r *TodoRepo) FindByID(ctx context.Context, id uuid.UUID) │  │  │
│  │  │    (*model.Todo, error) {                                       │  │  │
│  │  │                                                                  │  │  │
│  │  │    1. Get Ent client (bound to outbox tx if present)             │  │  │
│  │  │       db := r.data.DB(ctx)                                       │  │  │
│  │  │                                                                  │  │  │
│  │  │    2. Query Ent                                                   │  │  │
│  │  │       po, err := db.Todo.Get(ctx, id)                            │  │  │
│  │  │                                                                  │  │  │
│  │  │    3. Handle not found                                            │  │  │
│  │  │       if errors.Is(err, ent.ErrNotFound) {                       │  │  │
│  │  │         return nil, ErrTodoNotFound                              │  │  │
│  │  │       }                                                          │  │  │
│  │  │                                                                  │  │  │
│  │  │    4. Convert PO → DO                                             │  │  │
│  │  │       return toBiz(po)                                           │  │  │
│  │  │                                                                  │  │  │
│  │  │    }                                                             │  │  │
│  │  └─────────────────────────────────────────────────────────────────┘  │  │
│  └────────────────────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────────────────────┘
                                      │
                                      ▼
┌──────────────────────────────────────────────────────────────────────────────┐
│                          Persistence Layer (Ent + SQL)                        │
│  ┌────────────────────────────────────────────────────────────────────────┐  │
│  │  services/<service>/data/ent/*.go                                      │  │
│  │                                                                        │  │
│  │  Ent Query:                                                             │  │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐  │  │
│  │  │  db.Todo.Get(ctx, id)                                           │  │  │
│  │  │                                                                  │  │  │
│  │  │  Ent automatically:                                              │  │  │
│  │  │  • Qualifies table name with schema namespace (todo.todo)       │  │  │
│  │  │  • Handles UUID conversion                                       │  │  │
│  │  │  • Applies mixins (ID, Time, Schema)                            │  │  │
│  │  │  • Manages transactions                                           │  │  │
│  │  └─────────────────────────────────────────────────────────────────┘  │  │
│  │                                                                        │  │
│  │  SQL Migrations:                                                        │  │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐  │  │
│  │  │  Table: todo.todo                                               │  │  │
│  │  │  • Schema: todo                                                 │  │  │
│  │  │  • Columns: id (UUID PK), title, content, completed, status,   │  │  │
│  │  │    created_at, updated_at                                       │  │  │  │
│  │  │  • Native enum type: todo.todo_status                          │  │  │  │
│  │  └─────────────────────────────────────────────────────────────────┘  │  │
│  └────────────────────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────────────────────┘
```

---

## 3. Module Composition Diagram

```
┌──────────────────────────────────────────────────────────────────────────────┐
│                              Module Composition                                │
│  ┌────────────────────────────────────────────────────────────────────────┐  │
│  │              services/<service>/pkg/registrar/*.go                      │  │
│  │                                                                        │  │
│  │  ┌─────────────────────────────────────────────────────────────────┐  │  │
│  │  │  Example: services/todo/pkg/registrar/todo.go                    │  │  │
│  │  │                                                                  │  │  │
│  │  │  package registrar                                                │  │  │
│  │  │                                                                  │  │  │
│  │  │  import (                                                        │  │  │
│  │  │    "github.com/google/wire"                                      │  │  │
│  │  │    v1 "github.com/alichz2001/gombrella/services/todo/api/v1"     │  │  │
│  │  │    service "github.com/alichz2001/gombrella/services/todo/service"│  │  │
│  │  │  )                                                               │  │  │
│  │  │                                                                  │  │  │
│  │  │  var ProviderSet_TodoModule = wire.NewSet(                       │  │  │
│  │  │    service.NewTodoService,                                       │  │  │
│  │  │    v1.NewTodoServiceServer,                                      │  │  │
│  │  │  )                                                               │  │  │
│  │  │                                                                  │  │  │
│  │  │  var ProviderSet_TodoModuleDeps = wire.NewSet(                   │  │  │
│  │  │    ProviderSet_TodoModule,                                       │  │  │
│  │  │    // Cross-module dependencies                                   │  │  │
│  │  │    // e.g., profile client for todo usecase                       │  │  │
│  │  │  )                                                               │  │  │
│  │  │                                                                  │  │  │
│  │  │  // HTTP registration (with middleware)                          │  │  │
│  │  │  func HTTPServer(registry *prometheus.Registry) server.Registrar {│  │  │
│  │  │    return server.RegistrarFunc(func(                             │  │  │
│  │  │      httpServer *http.Server,                                     │  │  │
│  │  │      registry *prometheus.Registry,                               │  │  │
│  │  │      tracer trace.Tracer,                                         │  │  │
│  │  │    ) server.Registrar {                                           │  │  │
│  │  │      var httpRegistrar server.Registrar                          │  │  │
│  │  │                                                                  │  │  │
│  │  │      todoHTTP := v1.NewTodoServiceHTTPServer(                     │  │  │
│  │  │        service.NewTodoService(todoUsecase),                       │  │  │
│  │  │        v1.WithMetrics(todo, "todo", registry),                    │  │  │
│  │  │        v1.WithTracing(todo, tracer),                              │  │  │
│  │  │      )                                                            │  │  │
│  │  │                                                                  │  │  │
│  │  │      httpRegistrar = todoHTTP                                     │  │  │
│  │  │                                                                  │  │  │
│  │  │      // Register handler                                           │  │  │
│  │  │      httpServer.Register(todoHTTP)                                │  │  │
│  │  │                                                                  │  │  │
│  │  │      return server.RegistrarMarker("TodoHTTP")                   │  │  │
│  │  │    }                                                             │  │  │
│  │  │  }                                                               │  │  │
│  │  │                                                                  │  │  │
│  │  │  // gRPC registration                                             │  │  │
│  │  │  func GRPCServer(registry *prometheus.Registry) server.Registrar {│  │  │
│  │  │    // Similar to HTTP but with gRPC server                        │  │  │
│  │  │  }                                                               │  │  │
│  │  │                                                                  │  │  │
│  │  │  // NATS registration (for event publishing/consuming)           │  │  │
│  │  │  func NATSServer(natsPool *nats.Pool) server.Registrar {         │  │  │
│  │  │    // Register NATS handlers for event bus                        │  │  │
│  │  │  }                                                               │  │  │
│  │  │                                                                  │  │  │
│  │  │  // Admin API registration                                        │  │  │
│  │  │  func AdminGRPCServer(registry *prometheus.Registry) server.Registrar {│  │  │
│  │  │    // Register admin gRPC handlers                                │  │  │
│  │  │  }                                                               │  │  │
│  │  └─────────────────────────────────────────────────────────────────┘  │  │
│  └────────────────────────────────────────────────────────────────────────┘  │
│  └────────────────────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────────────────────┘
```

---

## 4. Event Catalog Integration

```
┌──────────────────────────────────────────────────────────────────────────────┐
│                          Event Catalog Integration                             │
│  ┌────────────────────────────────────────────────────────────────────────┐  │
│  │  ┌─────────────────────────────────────────────────────────────────┐  │  │
│  │  │  services/<service>/doc/ (MDX Documentation)                     │  │  │
│  │  │                                                                  │  │  │
│  │  │  ┌─────────────────────────────────────────────────────────────┐ │  │  │
│  │  │  │  domain/<DomainName>/index.mdx                               │ │  │  │
│  │  │  │  ┌─────────────────────────────────────────────────────────┐ │ │  │  │
│  │  │  │  │  # <DomainName>                                          │ │ │  │  │
│  │  │  │  │  Summary of the domain and its responsibilities          │ │ │  │  │
│  │  │  │  │                                                          │ │ │  │  │
│  │  │  │  │  ## Services                                              │ │ │  │  │
│  │  │  │  │  - <ServiceName>                                         │ │ │  │  │
│  │  │  │  │    - Sends: [EventName1], [EventName2]                   │ │ │  │  │
│  │  │  │  │    - Receives: [EventName3]                              │ │ │  │  │
│  │  │  │  │    - Flows: [FlowName1]                                  │ │ │  │  │
│  │  │  │  │                                                          │ │ │  │  │
│  │  │  │  │  ## Events                                                │ │ │  │  │
│  │  │  │  │  - [EventName1]                                           │ │ │  │  │
│  │  │  │  │    - Type: Event                                          │ │ │  │  │
│  │  │  │  │    - Payload:                                             │ │ │  │  │
│  │  │  │  │      ┌─────────────────────────────────────────────────┐ │ │  │  │
│  │  │  │  │      │ message EventName1 {                             │ │ │  │  │
│  │  │  │  │      │   string id = 1;                                 │ │ │  │  │
│  │  │  │  │      │   string event_id = 2;                            │ │ │  │  │
│  │  │  │  │      │   string data = 3;                                │ │ │  │  │
│  │  │  │  │      │ }                                                 │ │ │  │  │
│  │  │  │  │      └─────────────────────────────────────────────────┘ │ │  │  │  │
│  │  │  │  │  └─────────────────────────────────────────────────────────────┐ │ │  │  │
│  │  │  │  └─────────────────────────────────────────────────────────────┘ │ │  │  │
│  │  │  │                                                          │ │ │  │  │
│  │  │  │  ## Flows                                                │ │ │  │  │
│  │  │  │  - [FlowName1]                                            │ │ │  │  │
│  │  │  │    ┌────────────────────────────────────────────────────┐ │ │  │  │  │
│  │  │  │    │ 1. Actor performs action                           │ │ │  │  │  │
│  │  │  │    │ 2. Service receives command                        │ │ │  │  │  │
│  │  │  │    │ 3. Business logic executed                         │ │ │  │  │  │
│  │  │  │    │ 4. Event emitted                                   │ │ │  │  │  │
│  │  │  │    └────────────────────────────────────────────────────┘ │ │  │  │  │
│  │  │  │  └─────────────────────────────────────────────────────────────┘ │ │  │  │
│  │  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  │  │  │                                                          │ │ │  │  │
│  │  │  │  ## Services                                             │ │ │  │  │
│  │  │  │  ┌─────────────────────────────────────────────────────┐ │ │  │  │  │
│  │  │  │  │  services/                                           │ │ │  │  │  │
│  │  │  │  │  - <ServiceName>                                     │ │ │  │  │  │
│  │  │  │  │    - Sends: [EventName1]                              │ │ │  │  │  │
│  │  │  │  │    - Receives: [EventName2]                           │ │ │  │  │  │
│  │  │  │  │    - Channels: <channel1>, <channel2>                 │ │ │  │  │  │
│  │  │  │  │    - Containers: <container1>                          │ │ │  │  │  │
│  │  │  │  └─────────────────────────────────────────────────────┘ │ │  │  │  │
│  │  │  │  └─────────────────────────────────────────────────────────────┘ │ │  │  │
│  │  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  │  │  │                                                          │ │ │  │  │
│  │  │  │  ## Events                                               │ │ │  │  │
│  │  │  │  ┌─────────────────────────────────────────────────────┐ │ │  │  │  │
│  │  │  │  │  events/<EventName>/index.mdx                        │ │ │  │  │  │
│  │  │  │  │  ┌─────────────────────────────────────────────────┐ │ │  │  │  │
│  │  │  │  │  │  # <EventName>                                   │ │ │  │  │  │
│  │  │  │  │  │  Event schema (from proto)                       │ │ │  │  │  │
│  │  │  │  │  │                                                  │ │ │  │  │  │
│  │  │  │  │  │  ```proto                                         │ │ │  │  │  │
│  │  │  │  │  │  syntax = "proto3";                               │ │ │  │  │  │
│  │  │  │  │  │  package <package>;                               │ │ │  │  │  │
│  │  │  │  │  │  message <EventName> {                            │ │ │  │  │  │
│  │  │  │  │  │    string id = 1;                                 │ │ │  │  │  │
│  │  │  │  │  │    string event_id = 2;                           │ │ │  │  │  │
│  │  │  │  │  │    string data = 3;                                │ │ │  │  │  │
│  │  │  │  │  │  }                                                 │ │ │  │  │  │
│  │  │  │  │  │  ```                                              │ │ │  │  │  │
│  │  │  │  │  └─────────────────────────────────────────────────┘ │ │  │  │  │
│  │  │  │  │  └─────────────────────────────────────────────────────────────┐ │ │  │  │
│  │  │  │  └─────────────────────────────────────────────────────────────┘ │ │  │  │
│  │  │  │  └─────────────────────────────────────────────────────────────┘ │ │  │  │
│  │  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  │  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  │  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  │  │  │  ┌─────────────────────────────────────────────────────┐ │  │  │  │
│  │  │  │  │  flows/<FlowName>/index.mdx                         │ │  │  │  │
│  │  │  │  │  ┌─────────────────────────────────────────────────┐ │ │  │  │  │
│  │  │  │  │  │  # <FlowName>                                    │ │  │  │  │  │
│  │  │  │  │  │  Business flow description                       │ │  │  │  │  │
│  │  │  │  │  │                                                  │ │  │  │  │  │
│  │  │  │  │  │  ## Steps                                         │ │  │  │  │  │
│  │  │  │  │  │  1. ...                                           │ │  │  │  │  │
│  │  │  │  │  │  2. ...                                           │ │  │  │  │  │
│  │  │  │  │  │  3. ...                                           │ │  │  │  │  │
│  │  │  │  │  └─────────────────────────────────────────────────┘ │ │  │  │  │
│  │  │  │  └─────────────────────────────────────────────────────────────┘ │ │  │  │
│  │  │  │  └─────────────────────────────────────────────────────────────┘ │ │  │  │
│  │  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  │  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  │  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  │  │  ┌─────────────────────────────────────────────────────────────┐ │  │  │
│  │  │  │  ┌─────────────────────────────────────────────────────────┐ │ │  │  │
│  │  │  │  │  Generated Schema Files                                 │ │ │  │  │
│  │  │  │  │  ┌─────────────────────────────────────────────────────┐ │ │  │  │  │
│  │  │  │  │  │  events/<EventName>/schema.proto                    │ │ │  │  │  │
│  │  │  │  │  │  (copied from services/<service>/event/v1/*.proto)  │ │ │  │  │  │
│  │  │  │  │  └─────────────────────────────────────────────────────┘ │ │  │  │  │
│  │  │  │  └─────────────────────────────────────────────────────────────┘ │ │  │  │
│  │  │  │  └─────────────────────────────────────────────────────────────┘ │ │  │  │
│  │  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  │  │  ┌─────────────────────────────────────────────────────────────┐ │  │  │
│  │  │  │  ┌─────────────────────────────────────────────────────────┐ │ │  │  │
│  │  │  │  │  EventCatalog Site (internal/eventcatalog/_site/dist)   │ │ │  │  │
│  │  │  │  │  ┌─────────────────────────────────────────────────────┐ │ │  │  │  │
│  │  │  │  │  │  Served at: /doc/ec/                                │ │ │  │  │  │
│  │  │  │  │  │  ┌─────────────────────────────────────────────────┐ │ │  │  │  │
│  │  │  │  │  │  │  Domains                                         │ │ │  │  │  │
│  │  │  │  │  │  │    - <Domain1>                                   │ │ │  │  │  │
│  │  │  │  │  │  │    - <Domain2>                                   │ │ │  │  │  │
│  │  │  │  │  │  └─────────────────────────────────────────────────┘ │ │  │  │  │
│  │  │  │  │  │  ┌─────────────────────────────────────────────────┐ │ │  │  │  │
│  │  │  │  │  │  │  Services                                         │ │ │  │  │  │
│  │  │  │  │  │  │    - <Service1>                                  │ │ │  │  │  │
│  │  │  │  │  │  │    - <Service2>                                  │ │ │  │  │  │
│  │  │  │  │  │  └─────────────────────────────────────────────────┘ │ │  │  │  │
│  │  │  │  │  │  ┌─────────────────────────────────────────────────┐ │ │  │  │  │
│  │  │  │  │  │  │  Events                                           │ │ │  │  │  │
│  │  │  │  │  │  │    - <Event1>                                     │ │ │  │  │  │
│  │  │  │  │  │  │    - <Event2>                                     │ │ │  │  │  │
│  │  │  │  │  │  └─────────────────────────────────────────────────┘ │ │  │  │  │
│  │  │  │  │  │  ┌─────────────────────────────────────────────────┐ │ │  │  │  │
│  │  │  │  │  │  │  Flows                                            │ │ │  │  │  │
│  │  │  │  │  │  │    - <Flow1>                                      │ │ │  │  │  │
│  │  │  │  │  │  │    - <Flow2>                                      │ │ │  │  │  │
│  │  │  │  │  │  └─────────────────────────────────────────────────┘ │ │  │  │  │
│  │  │  │  │  └─────────────────────────────────────────────────────────────┐ │ │  │  │
│  │  │  │  └─────────────────────────────────────────────────────────────┘ │ │  │  │
│  │  │  │  └─────────────────────────────────────────────────────────────┘ │ │  │  │
│  │  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  │  └─────────────────────────────────────────────────────────────┘ │  │  │
│  └────────────────────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────────────────────┘
```

---

## Quick Reference: Key Files by Purpose

| Purpose | File Location | Example |
|---------|---------------|---------|
| **API Contract** | `services/<service>/api/v1/*.proto` | `todo/api/v1/todo.proto` |
| **Generated DTO** | `services/<service>/api/v1/*.pb.go` | `todo/api/v1/todo.pb.go` |
| **Domain Model** | `services/<service>/biz/*.go` | `todo/biz/todo.go` |
| **Service Impl** | `services/<service>/service/*.go` | `todo/service/todo.go` |
| **Repository Impl** | `services/<service>/data/*.go` | `todo/data/todo.go` |
| **Ent Schema** | `services/<service>/data/ent/schema/*.go` | `todo/data/ent/schema/todo.go` |
| **SQL Migration** | `services/<service>/data/migrations/*.sql` | `todo/data/migrations/20261125000000_initial.sql` |
| **Module Registrar** | `services/<service>/pkg/registrar/*.go` | `todo/pkg/registrar/todo.go` |
| **Domain Docs** | `services/<service>/doc/domain/*.mdx` | `todo/doc/todo/index.mdx` |

---

*Last updated: December 2026*
