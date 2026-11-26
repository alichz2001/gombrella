package stream

import (
	"context"
	"io"
	"testing"
	"time"

	v1 "github.com/alichz2001/gombrella/services/todo/api/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type todoServer struct {
	v1.UnimplementedTodoServiceServer
}

func (todoServer) SyncTodos(s v1.TodoService_SyncTodosServer) error {
	if _, err := s.Recv(); err != nil {
		return err
	}
	if err := s.Send(&v1.TodoEvent{}); err != nil {
		return err
	}
	if _, err := s.Recv(); err != io.EOF {
		return status.Error(codes.InvalidArgument, "expected end of requests")
	}
	return status.Error(codes.FailedPrecondition, "test status")
}

func TestOpen(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	s, err := Open(ctx, func(registrar grpc.ServiceRegistrar) {
		v1.RegisterTodoServiceServer(registrar, todoServer{})
	}, func(cc grpc.ClientConnInterface, finish grpc.CallOption) (v1.TodoService_SyncTodosClient, error) {
		return v1.NewTodoServiceClient(cc).SyncTodos(ctx, finish)
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Send(&v1.SyncTodoRequest{}); err != nil {
		t.Fatal(err)
	}
	if err := s.CloseSend(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Recv(); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Recv(); status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("final Recv error = %v, want FailedPrecondition", err)
	}
}
