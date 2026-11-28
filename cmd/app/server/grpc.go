package server

import (
	"github.com/alichz2001/gombrella/internal/conf"
	profileregistrar "github.com/alichz2001/gombrella/services/profile/pkg/registrar"
	todoregistrar "github.com/alichz2001/gombrella/services/todo/pkg/registrar"

	"github.com/go-kratos/kratos/v3/middleware/recovery"
	"github.com/go-kratos/kratos/v3/transport/grpc"
)

// GRPCServer marks that the gRPC services have been registered.
type GRPCServer struct{}

// NewGRPCServer new a gRPC app.
func NewGRPCServer(c *conf.Server) *grpc.Server {
	var opts = []grpc.ServerOption{
		grpc.Middleware(
			recovery.Recovery(),
		),
	}
	if c.Grpc.Network != "" {
		opts = append(opts, grpc.Network(c.Grpc.Network))
	}
	if c.Grpc.Addr != "" {
		opts = append(opts, grpc.Address(c.Grpc.Addr))
	}
	if c.Grpc.Timeout != nil {
		opts = append(opts, grpc.Timeout(c.Grpc.Timeout.AsDuration()))
	}
	return grpc.NewServer(opts...)
}

func GRPCServerFinalInjector(_ todoregistrar.TodoGRPC, _ profileregistrar.ProfileGRPC) GRPCServer {
	return GRPCServer{}
}
