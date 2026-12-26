# Gombrella: Onboarding & Architecture Guide

> **Welcome!** This guide will help you understand the Gombrella monorepo architecture, development patterns, and how to contribute effectively.

---

## Table of Contents

1. [Project Overview](#project-overview)
2. [Architecture at a Glance](#architecture-at-a-glance)
3. [Layering & Dependencies](#layering--dependencies)
4. [Project Structure](#project-structure)
5. [Development Workflow](#development-workflow)
6. [Adding a New Resource](#adding-a-new-resource)
7. [Testing Strategy](#testing-strategy)
8. [Common Tasks](#common-tasks)
9. [Event-Driven Architecture](#event-driven-architecture)
10. [Troubleshooting](#troubleshooting)

---

## Project Overview

**Gombrella** is a **modular monolith** built with Go, using:
- **Kratos** for HTTP/gRPC servers
- **Protobuf** for API contracts
- **Ent** for data persistence
- **Wire** for dependency injection
- **NATS** for event-driven communication (optional)

### Key Characteristics

- **Protobuf-first**: APIs are defined in `.proto` files before implementation
- **Layered architecture**: Clear separation between DTO, DO, and PO
- **Event-driven ready**: Built-in support for NATS and PostgreSQL outbox patterns
- **OpenAPI generation**: Automatic OpenAPI spec from protobuf definitions
- **Tracing & metrics**: Built-in OpenTelemetry and Prometheus instrumentation

---

## Architecture at a Glance

```
┌─────────────────────────────────────────────────────────────────┐
│                        GOMBRELLA MONOREPO                         │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │                    APPLICATION LAYER                        │ │
│  │  ┌──────────────────────────────────────────────────────┐  │ │
│  │  │              cmd/app/main.go                          │  │ │
│  │  │  ┌─────────────────────────────────────────────────┐ │  │ │
│  │  │  │              Wire Dependency Injection           │ │  │ │
│  │  │  │  (cmd/app/wire.go)                              │  │  │ │
│  │  │  │  ┌───────────────────────────────────────────┐  │  │ │
│  │  │  │  │      Shared Infrastructure                  │  │  │ │
│  │  │  │  │  ┌─────────────┐  ┌─────────────────────┐  │  │ │
│  │  │  │  │  │   metrics   │  │    tracing          │  │  │ │
│  │  │  │  │  └─────────────┘  └─────────────────────┘  │  │ │
│  │  │  │  └───────────────────────────────────────────┘  │  │ │
│  │  │  └─────────────────────────────────────────────────┘  │  │
│  │  └──────────────────────────────────────────────────────┘  │
│  └────────────────────────────────────────────────────────────┘ │
│                                                                  │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │                   SERVICE LAYER (DTO ↔ DO)                  │ │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │ │
│  │  │  Profile     │  │   Todo       │  │   [Other]    │     │ │
│  │  │  Service     │  │   Service    │  │   Services   │     │ │
│  │  └──────────────┘  └──────────────┘  └──────────────┘     │ │
│  │         │              │              │                    │ │
│  │         └──────────────┴──────────────┘                    │ │
│  └────────────────────────────────────────────────────────────┘ │
│                                                                  │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │                   BUSINESS LAYER (DO Only)                  │ │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │ │
│  │  │  Profile     │  │   Todo       │  │   [Other]    │     │ │
│  │  │  Usecase     │  │   Usecase    │  │   Usecases   │     │ │
│  │  └──────────────┘  └──────────────┘  └──────────────┘     │ │
│  │         │              │              │                    │ │
│  │         └──────────────┴──────────────┘                    │ │
│  └────────────────────────────────────────────────────────────┘ │
│                                                                  │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │                   DATA LAYER (DO ↔ PO)                      │ │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │ │
│  │  │  Profile     │  │   Todo       │  │   [Other]    │     │ │
│  │  │  Repo        │  │   Repo       │  │   Repos      │     │ │
│  │  └──────────────┘  └──────────────┘  └──────────────┘     │ │
│  └────────────────────────────────────────────────────────────┘ │
│                                                                  │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │                   PERSISTENCE LAYER (PO)                    │ │
│  │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │ │
│  │  │  Ent Profile │  │ Ent Todo     │  │ [Other]      │     │ │
│  │  │  Models      │  │ Models       │  │ Models       │     │ │
│  │  └──────────────┘  └──────────────┘  └──────────────┘     │ │
│  │         │              │              │                    │ │
│  │         └──────────────┴──────────────┘                    │ │
│  └────────────────────────────────────────────────────────────┘ │
│                                                                  │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │                   EVENT BUS (NATS / PostgreSQL)             │ │
│  │  ┌──────────────────────────────────────────────────────┐  │ │
│  │  │              Outbox Pattern + Forwarders              │  │ │
│  │  └──────────────────────────────────────────────────────┘  │ │
│  └────────────────────────────────────────────────────────────┘ │
│                                                                  │
│  ┌────────────────────────────────────────────────────────────┐ │
│  │                   EVENT CATALOG (Documentation)             │ │
│  │  ┌──────────────────────────────────────────────────────┐  │ │
│  │  │              EventCatalog Site (MDX + Proto Schemas) │  │ │
│  │  └──────────────────────────────────────────────────────┘  │ │
│  └────────────────────────────────────────────────────────────┘ │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

---

## Layering & Dependencies

### Three Model Shapes Flow Through Three Layers

```
   client ──► DTO ──► service ──► DO ──► biz ──► DO ──► data ──► PO ──► storage
                                  ▲                ▲
                                  │ declares       │ implements
                                  └─── repo IF ────┘

   DTO  Data Transfer Object    — Proto request/response (public contract)
   DO   Domain Object           — Pure business model, no storage concerns
   PO   Persistent Object       — Storage shape, owned by data layer
```

### Layer Responsibilities

| Layer   | Owns              | Speaks at Boundary | Never Speaks                |
|---------|-------------------|--------------------|-----------------------------|
| `service` | DTO, Service logic | DTO ↔ DO          | PO, storage client          |
| `biz`     | DO, Usecases      | DO                 | DTO, PO, storage client     |
| `data`    | PO, Storage client| DO ↔ PO           | DTO                         |

### Dependency Rules

- **`service`** imports:
  - `services/<service>/api/...` (DTO)
  - `biz` (DO)
  - **Never** imports `data`

- **`biz`** imports:
  - `services/<service>/api/...` only for error reason enums
  - **Never** imports `service`, never `data`
  - The repo interface declared here is the inversion seam

- **`data`** imports:
  - `biz` to implement the repo interface
  - **Never** imports `service`, never DTOs

### Add-a-Resource Checklist

1. **DTO**: Define CRUD RPCs in `services/<service>/api/v1/`, run `task api`
2. **DO + repo interface**: Declare in `biz`, build usecase on interface
3. **Repo impl**: Implement in `data`, add PO + conversions if needed
4. **Wiring**: Register providers in module sets, update `wire.go`
5. **Regenerate**: Run `task all` to refresh Ent, Wire, and `go.mod`

---

## Project Structure

```
gombrella/
├── cmd/
│   └── app/                    # Application entrypoint
│       ├── main.go             # Kratos app initialization
│       ├── wire.go             # Wire dependency injection
│       └── server/             # Shared HTTP/gRPC server construction
├── configs/                    # Runtime configuration (config.yaml)
├── doc/
│   ├── swagger/                # Generated OpenAPI spec
│   ├── onboarding.md           # This file
│   └── plans/                  # Architecture planning docs
├── internal/
│   ├── conf/                   # Config protobufs (generated)
│   ├── ent_schema/             # Shared Ent BaseModel + mixins
│   ├── eventbus/               # NATS/PostgreSQL event bus
│   ├── eventcatalog/           # EventCatalog documentation site
│   ├── metrics/                # Prometheus metrics
│   ├── outbound_wrapper/       # Event classification & wrapping
│   └── tracing/                # OpenTelemetry instrumentation
├── services/
│   ├── profile/                # Profile service example
│   │   ├── api/                # Proto definitions + generated stubs
│   │   ├── biz/                # Domain models, usecases, repo interfaces
│   │   ├── data/               # Repo implementations, Ent models
│   │   ├── pkg/                # Module-specific packages
│   │   │   ├── registrar/      # Wire sets and registration
│   │   │   └── nats_rpc/       # NATS RPC clients
│   │   └── doc/                # EventCatalog domain docs
│   └── todo/                   # Todo service example
│       └── (same structure as profile)
├── pkg/
│   ├── telegram_api_wrapper/   # Telegram bot integration
│   └── service_internal_deligator/
└── deployment/
    └── local/                  # Docker Compose for local development
```

---

## Development Workflow

### Prerequisites

```bash
# Install Task (build tool)
go install github.com/go-task/task/v3/cmd/task@latest

# Install Wire (dependency injection)
go install github.com/google/wire/cmd/wire@latest

# Install Buf (proto tooling)
go install github.com/bufbuild/buf/cmd/buf@latest

# Install Atlas (database migrations)
go install ariga.io/atlas/cmd/atlas@latest
```

### Initial Setup

```bash
# Clone the repository
git clone <repo-url>
cdombrella

# Run all generation steps
task all

# Apply database migrations (local PostgreSQL)
export DATABASE_SOURCE='postgres://postgres:postgres@localhost:5432/test?sslmode=disable'
task migrate:apply

# Start local services
docker compose -f deployment/local/compose.yaml up -d
```

### Daily Development

```bash
# Run all tests
go test ./...

# Run a specific service
go run ./cmd/app -conf ./configs

# Regenerate code after changes
task generate

# Build binary
task build

# Run integration tests
TEST_DATABASE_SOURCE="$DATABASE_SOURCE" go test ./services/todo/data -run Postgres
```

---

## Adding a New Resource

### Step-by-Step Guide

#### 1. Define the API Contract

Create `services/<service>/api/v1/<resource>.proto`:

```protobuf
syntax = "proto3";

package <service>.v1;

import "google/api/annotations.proto";
import "google/protobuf/empty.proto";
import "share_proto/share.proto";

service <Resource>Service {
  rpc Create<Resources> (Create<Resources>Request) returns (<service>.share.<Resource>) {
    option (google.api.http) = { post: "/v1/<resources>/create" body: "*"};
  }
  
  rpc Get<Resources> (Get<Resources>Request) returns (<service>.share.<Resource>) {
    option (google.api.http) = { get: "/v1/<resources>/{id}"};
  }
  
  rpc List<Resources> (List<Resources>Request) returns (List<Resources>Response) {
    option (google.api.http) = { get: "/v1/<resources>/list"};
  }
  
  rpc Update<Resources> (Update<Resources>Request) returns (<service>.share.<Resource>) {
    option (google.api.http) = { put: "/v1/<resources>/update" body: "*"};
  }
  
  rpc Delete<Resources> (Delete<Resources>Request) returns (google.protobuf.Empty) {
    option (google.api.http) = { delete: "/v1/<resources>/{id}"};
  }
}

message Create<Resources>Request {
  <service>.share.<Resource> resource = 1;
}

message Get<Resources>Request {
  string id = 1;
}

message List<Resources>Request {
  int32 page_size = 1;
  string page_token = 2;
  string filter = 3;
  string order_by = 4;
}

message Update<Resources>Request {
  <service>.share.<Resource> resource = 1;
  google.protobuf.FieldMask update_mask = 2;
}

message Delete<Resources>Request {
  string id = 1;
}

message List<Resources>Response {
  repeated <service>.share.<Resource> resources = 1;
  string next_page_token = 2;
}
```

**Generate:**
```bash
task api
```

#### 2. Define Domain Model & Repo Interface

Create `services/<service>/biz/<resource>.go`:

```go
package biz

import (
    "context"
    "github.com/google/uuid"
)

type <Resource>Repo interface {
    FindByID(context.Context, uuid.UUID) (*model.<Resource>, error)
    ListResources(context.Context, ...ListOption) ([]*model.<Resource>, error)
    CreateResource(context.Context, *model.<Resource>) (*model.<Resource>, error)
    UpdateResource(context.Context, *model.<Resource>) (*model.<Resource>, error)
    DeleteResource(context.Context, uuid.UUID) error
}

type ListOption func(*ListOptions)

type ListOptions struct {
    Filter  filtering.Filter
    OrderBy ordering.OrderBy
    Offset  int
    Limit   int
}

// Define your domain object here
type <Resource> struct {
    ID        uuid.UUID
    Name      string
    // ... domain fields
}
```

**Generate:**
```bash
task profile:generate  # or your service name
```

#### 3. Implement Repository

Create `services/<service>/data/<resource>.go` with PO conversions:

```go
package data

import (
    "context"
    "github.com/google/uuid"
    "github.com/alichz2001/gombrella/services/<service>/model"
)

type <Resource>Repo struct {
    data *Data
}

func New<Resource>Repo(d *Data, provider trace.TracerProvider) biz.<Resource>Repo {
    // implementation
}

// PO type for storage
type <Resource>PO struct {
    ID        string
    Name      string
    // ... storage fields
}

// Convert DO → PO
func new<Resource>(do *model.<Resource>) *<Resource>PO {
    return &<Resource>PO{
        ID:        do.ID.String(),
        Name:      do.Name,
        // ...
    }
}

// Convert PO → DO
func toBiz(po *<Resource>PO) *model.<Resource> {
    return &model.<Resource>{
        ID:        uuid.MustParse(po.ID),
        Name:      po.Name,
        // ...
    }
}
```

**Generate:**
```bash
task <service>:generate
```

#### 4. Implement Service Layer

Create `services/<service>/service/<resource>.go`:

```go
package service

import (
    "context"
    v1 "github.com/alichz2001/gombrella/services/<service>/api/v1"
    biz "github.com/alichz2001/gombrella/services/<service>/biz"
    "github.com/google/uuid"
)

type <Resource>Service struct {
    v1.Unimplemented<Resource>ServiceServer
    uc *biz.<Resource>Usecase
}

func New<Resource>Service(uc *biz.<Resource>Usecase) *<Resource>Service {
    return &<Resource>Service{uc: uc}
}

func (s *<Resource>Service) Create<Resource>(ctx context.Context, req *v1.Create<Resource>Request) (*v1.<Resource>, error) {
    resource, err := s.uc.CreateResource(ctx, convertResource(req.GetResource()))
    if err != nil {
        return nil, err
    }
    return convertResourceReply(resource), nil
}

// ... implement other methods
```

#### 5. Register in Wire

Update `services/<service>/pkg/registrar/<resource>.go`:

```go
package registrar

import (
    "github.com/google/wire"
    "github.com/alichz2001/gombrella/services/<service>/service"
)

var ProviderSet = wire.NewSet(
    service.New<Resource>Service,
)
```

#### 6. Regenerate Everything

```bash
task generate
```

---

## Testing Strategy

### Test Pyramid

```
┌─────────────────────────────────────────────────────────────────┐
│                      Service Layer Tests                         │
│  - Fake repo implementations                                     │
│  - Test validation, error handling, business logic               │
│  - Fast, isolated                                                │
├─────────────────────────────────────────────────────────────────┤
│                      Business Layer Tests                        │
│  - Fake storage clients                                          │
│  - Test usecases against repo interfaces                         │
│  - Medium speed                                                  │
├─────────────────────────────────────────────────────────────────┤
│                      Data Layer Tests                            │
│  - Real Ent operations                                            │
│  - Test repo implementations against storage                     │
│  - Include PostgreSQL integration tests                          │
└─────────────────────────────────────────────────────────────────┘
```

### Example Service Test

```go
// services/<service>/service/<resource>_test.go
package service

import (
    "context"
    "testing"
    
    "github.com/stretchr/testify/require"
    v1 "github.com/alichz2001/gombrella/services/<service>/api/v1"
    biz "github.com/alichz2001/gombrella/services/<service>/biz"
)

func TestCreate<Resource>(t *testing.T) {
    repo := newFakeRepo()
    uc := biz.New<Resource>Usecase(repo, nil)
    svc := service.New<Resource>Service(uc)
    
    ctx := context.Background()
    
    _, err := svc.CreateResource(ctx, &v1.Create<Resource>Request{
        Resource: &api.<Resource>{Name: "test"},
    })
    
    require.NoError(t, err)
}

func newFakeRepo() biz.<Resource>Repo {
    return &fakeRepo{}
}

type fakeRepo struct{}

func (f *fakeRepo) FindByID(context.Context, uuid.UUID) (*model.<Resource>, error) {
    return nil, biz.Err<Resource>NotFound
}

// ... implement other methods
```

---

## Common Tasks

### Generate Code

```bash
# All generation steps
task generate

# API bindings and OpenAPI
task api

# Config protobufs
task config

# Service-specific
task profile:all
task todo:all

# Ent models only
go generate ./services/<service>/data/ent

# Wire injector only
task wire
```

### Run Tests

```bash
# All tests
go test ./...

# Service tests only
go test ./services/<service>/...

# Data layer tests
go test ./services/<service>/data -run Postgres

# NATS event bus tests
TEST_NATS_URL=nats://localhost:4223 go test ./internal/eventbus -run NATS
```

### Build & Run

```bash
# Build all binaries
task build

# Run app locally
go run ./cmd/app -conf ./configs

# Run with specific config path
go run ./cmd/app -conf ./configs/config.yaml
```

### Migrate Database

```bash
# Apply migrations
export DATABASE_SOURCE='postgres://...'
task migrate:apply

# Check migration status
task migrate:status
```

---

## Event-Driven Architecture

### Outbox Pattern

Each service uses the outbox pattern to ensure event delivery is atomic with data writes:

```
┌─────────────────────────────────────────────────────────────┐
│                    Write Transaction                          │
├─────────────────────────────────────────────────────────────┤
│  1. Write data to database (via repo)                        │
│  2. Write event to outbox table (same transaction)           │
│  3. Commit transaction                                        │
└─────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────┐
│                  Outbox Forwarder (Background)                │
├─────────────────────────────────────────────────────────────┤
│  Polls outbox table for unforwarded events                   │
│  Publishes to NATS topics or PostgreSQL bus                  │
│  Updates outbox_offsets table to mark as forwarded           │
└─────────────────────────────────────────────────────────────┘
```

### Configuration

In `configs/config.yaml`:

```yaml
events:
  driver: nats  # or postgres
  nats:
    url: nats://localhost:4223
  poll_interval: 1s
  disabled_forwarders: []
```

### Event Topics

Topic naming convention: `<service>.<resource>.<action>`

Examples:
- `profile.profile.created`
- `todo.todo.updated`

### NATS JetStream

When using NATS:
- Each topic is a JetStream stream (dots → underscores)
- Consumer groups provide exactly-once semantics
- Streams persist messages until limits are reached

---

## Troubleshooting

### Common Issues

#### Wire generation fails

```bash
# Ensure you're in repo root
cd /Users/bitcaps/p/gombrella

# Regenerate Wire
task wire

# Or manually
go run github.com/google/wire/cmd/wire gen ./cmd/app
```

#### Proto generation fails

```bash
# Check Buf is installed
buf --version

# Clean and regenerate
rm -rf services/*/api/v1/*.pb.go
task api
```

#### Database migration errors

```bash
# Ensure migrations are applied
export DATABASE_SOURCE='postgres://...'
atlas migrate status --dir "file://services/<service>/data/migrations" --url "$DATABASE_SOURCE"

# Apply if needed
atlas migrate apply --dir "file://services/<service>/data/migrations" --url "$DATABASE_SOURCE"
```

#### NATS connection issues

```bash
# Ensure NATS is running
docker compose -f deployment/local/compose.yaml ps

# Check NATS is accessible
nc -zv localhost 4223
```

---

## Quick Reference

### File Locations

| Layer | Location | Purpose |
|-------|----------|---------|
| API Contract | `services/<service>/api/v1/*.proto` | Protobuf definitions |
| DTO | `services/<service>/api/v1/*.pb.go` | Generated Go bindings |
| Domain Model | `services/<service>/biz/*.go` | Business logic, DO, repo interfaces |
| Service | `services/<service>/service/*.go` | DTO ↔ DO conversion |
| Repository Interface | `services/<service>/biz/*.go` | Declared here |
| Repository Impl | `services/<service>/data/*.go` | PO, storage logic |
| Ent Schema | `services/<service>/data/ent/schema/*.go` | Database models |
| Migrations | `services/<service>/data/migrations/*.sql` | SQL migrations |

### Key Interfaces

#### Repo Interface (biz layer)

```go
type <Resource>Repo interface {
    FindByID(context.Context, uuid.UUID) (*model.<Resource>, error)
    ListResources(context.Context, ...ListOption) ([]*model.<Resource>, error)
    CreateResource(context.Context, *model.<Resource>) (*model.<Resource>, error)
    UpdateResource(context.Context, *model.<Resource>) (*model.<Resource>, error)
    DeleteResource(context.Context, uuid.UUID) error
}
```

#### Service Interface (service layer)

```go
type <Resource>Service struct {
    v1.Unimplemented<Resource>ServiceServer
    uc *biz.<Resource>Usecase
}
```

### Build & Test Targets

```bash
# Quick smoke test
go test ./services/<service>/service -v

# Full test suite
go test ./...

# Regenerate everything
task all

# Build release binary
task build
```

---

## Next Steps

1. **Read the AGENTS.md** - Understand layering contract
2. **Explore existing services** - Profile and Todo are examples
3. **Run the tests** - Ensure your environment is set up
4. **Make a small change** - Add a field, update a comment, etc.
5. **Read EventCatalog** - Understand event-driven patterns

---

## Contact & Support

- **Architecture questions**: Check `doc/plans/` for architecture decisions
- **EventCatalog docs**: `internal/eventcatalog/_site/dist`
- **OpenAPI spec**: `doc/swagger/openapi.yaml`

---

*Last updated: December 2026*
