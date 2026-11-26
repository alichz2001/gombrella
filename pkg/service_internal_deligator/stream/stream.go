// Package stream backs internal streaming RPCs with an in-memory gRPC transport.
package stream

import (
	"context"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

// Open starts a stream with the normal gRPC lifecycle: callers must read to
// completion or cancel their context to release the underlying resources.
func Open[T any](ctx context.Context, register func(grpc.ServiceRegistrar), open func(grpc.ClientConnInterface, grpc.CallOption) (T, error)) (T, error) {
	// shortcut: each streaming RPC gets its own transport; share one if setup becomes a hot path.
	listener := bufconn.Listen(64 * 1024)
	server := grpc.NewServer()
	register(server)
	conn, err := grpc.NewClient("passthrough:///internal",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}),
	)
	if err != nil {
		_ = listener.Close()
		var zero T
		return zero, err
	}
	go func() { _ = server.Serve(listener) }()

	lifetime, finish := context.WithCancel(ctx)
	context.AfterFunc(lifetime, func() {
		_ = conn.Close()
		server.Stop()
	})
	stream, err := open(conn, grpc.OnFinish(func(error) { finish() }))
	if err != nil {
		finish()
	}
	return stream, err
}
