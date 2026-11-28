# Internal gRPC client generator

After generating the gRPC bindings, run this from the repository root:

```sh
go run ./pkg/service_internal_deligator \
  -wire -package v1 \
  -pkg ./services/profile/api/v1 \
  -out services/profile/pkg/internal_client/api/v1/profile.go
```

Change `-pkg` and `-out` for another service or API version. The command
overwrites the output file and generates an adapter for each gRPC service
in the package. Each constructor accepts the gRPC server implementation and
returns the matching gRPC client interface.

Generated files default to `package internal_client`. Pass `-package` to
match a different package name already used by the output directory.

Pass `-wire` to add one `ProviderSet_<Constructor>` per generated constructor
to a sibling `wire.go`. For example, include
`v1.ProviderSet_NewProfileServiceClient` in your injector and
supply the corresponding gRPC server interface. Multiple clients in the same
directory share `wire.go`; existing declarations are left in place and
rerunning the generator does not duplicate sets.

`New<Service>Client` accepts optional functional options. With `-with-tracer`,
the generator adds `With<Service>Tracer`, backed by the source package's
GoWrap tracing decorator:

```go
client := v1.NewProfileServiceClient(server, v1.WithProfileServiceTracer(tracer))
```

For Wire, the generated provider sets use non-variadic constructors.
To configure tracing through Wire, register a provider that calls the
constructor with the tracer option instead of using the plain provider set.

Unary calls invoke the server method directly and ignore gRPC call options.
Streaming calls use an in-memory gRPC connection per RPC; read until the stream
ends or cancel the context to release it. Neither path runs middleware configured
on your application's network server, so use these adapters only for trusted
in-process calls.
