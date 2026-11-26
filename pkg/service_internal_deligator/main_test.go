package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateProfile(t *testing.T) {
	out := filepath.Join(t.TempDir(), "client.go")
	if err := run("../../services/profile/api/v1", out); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("../../services/profile/pkg/internal_client/client.go")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("generated output differs from the checked-in Profile client")
	}
}

func TestGenerateTodoStreams(t *testing.T) {
	out := filepath.Join(t.TempDir(), "client.go")
	if err := run("../../services/todo/api/v1", out); err != nil {
		t.Fatal(err)
	}
	code, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range []string{
		"c.s.CreateTodo(ctx, in)",
		"NewTodoServiceClient(cc).WatchTodos(ctx, in,",
		"NewTodoServiceClient(cc).SyncTodos(ctx,",
	} {
		if !bytes.Contains(code, []byte(call)) {
			t.Errorf("generated code is missing %s", call)
		}
	}
}
