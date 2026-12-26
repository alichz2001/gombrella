package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateTodo(t *testing.T) {
	out := filepath.Join(t.TempDir(), "todo.go")
	if err := run("../../services/todo/api/v1", out, "v1"); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	code := strings.Join(strings.Fields(string(raw)), " ") // ignore gofmt alignment
	for _, want := range []string{
		`TodoService_GetTodo_NATSSubject = "rpc.todo.v1.TodoService.GetTodo"`,
		"func NewTodoServiceNATSClient(nc *nats.Conn, decode natsrpc.Decoder) v1.TodoServiceClient",
		"var ProviderSet_NewTodoServiceNATSClient = wire.NewSet(NewTodoServiceNATSClient)",
		"natsrpc.Request(ctx, c.nc, TodoService_GetTodo_NATSSubject, in, out, c.decode)",
		"func NewTodoServiceNATSServer(nc *nats.Conn, s v1.TodoServiceServer, pool natsrpc.Pool, decode natsrpc.Decoder) (*TodoServiceNATSServer, func(), error)",
		"var ProviderSet_NewTodoServiceNATSServer = wire.NewSet(NewTodoServiceNATSServer)",
		"func ServeTodoServiceNATS(nc *nats.Conn, s v1.TodoServiceServer, pool natsrpc.Pool, decode natsrpc.Decoder) (stop func(), err error)",
		"natsrpc.Unary(TodoService_GetTodo_NATSSubject, s.GetTodo)",
		"return nil, natsrpc.ErrStreaming",
	} {
		if !strings.Contains(code, want) {
			t.Errorf("generated code is missing %s", want)
		}
	}
	if strings.Contains(code, "TodoService_WatchTodos_NATSSubject") {
		t.Error("streaming RPC must not get a subject")
	}
}
