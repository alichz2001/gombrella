# Local development

Run from the repository root:

```sh
docker compose -f deployment/local/compose.yaml up -d --wait
task all
go run ./cmd/app -conf deployment/local/config.yaml
```

Compose runs PostgreSQL, NATS and Jaeger. The app serves the profile services over
NATS and todo calls profile there, so it needs NATS to start. To make todo call
profile in process instead, use `ProviderSet_ProfileInProcess` in
`ProviderSet_TodoModuleDeps` (`services/todo/pkg/registrar/todo.go`) and run
`task wire`; the app still serves profile over NATS. The Go app runs on the host and
exports traces directly to Jaeger via OTLP/HTTP; no separate collector is needed.

In another terminal, make a request:

```sh
curl http://127.0.0.1:8000/v1/todos/list
```

Open [Jaeger](http://127.0.0.1:16686), select **gombrella**, and click
**Find Traces**. Allow a few seconds for the exporter to send the batch.

Stop the containers with `docker compose -f deployment/local/compose.yaml down`.
PostgreSQL keeps its data in a named volume and runs the checked-in initial
Todo and Profile migrations only when that volume is empty. Jaeger stores
traces in memory, so they are lost on restart. The ports bind to loopback and
the database credentials are for local development only.
