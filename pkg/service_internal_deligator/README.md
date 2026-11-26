# Internal gRPC client generator

After generating the gRPC bindings, run this from the repository root:

```sh
go run ./pkg/service_internal_deligator \
  -pkg ./services/profile/api/v1 \
  -out services/profile/pkg/internal_client/client.go
```

Change `-pkg` and `-out` for another service or API version. The command
overwrites the output file and generates an adapter for each gRPC service
in the package. Each constructor accepts the gRPC server implementation and
returns the matching gRPC client interface.

Unary calls invoke the server method directly and ignore gRPC call options.
Streaming calls use an in-memory gRPC connection per RPC; read until the stream
ends or cancel the context to release it. Neither path runs middleware configured
on your application's network server, so use these adapters only for trusted
in-process calls.
