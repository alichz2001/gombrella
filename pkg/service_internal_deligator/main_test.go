package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateProfile(t *testing.T) {
	out := filepath.Join(t.TempDir(), "client.go")
	if err := run("../../services/profile/api/v1", out, false, defaultPackage); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, snippet := range []string{
		"package " + defaultPackage,
		"func NewProfileServiceClient(s v1.ProfileServiceServer) v1.ProfileServiceClient",
		"return c.s.GetProfile(ctx, in)",
	} {
		if !bytes.Contains(got, []byte(snippet)) {
			t.Errorf("generated code is missing %q", snippet)
		}
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(out), "wire.go")); !os.IsNotExist(err) {
		t.Fatalf("wire.go should not exist without -wire, got %v", err)
	}
}

func TestGenerateTodoStreams(t *testing.T) {
	out := filepath.Join(t.TempDir(), "client.go")
	if err := run("../../services/todo/api/v1", out, false, "v1"); err != nil {
		t.Fatal(err)
	}
	code, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, call := range []string{
		"package v1",
		"c.s.CreateTodo(ctx, in)",
		"NewTodoServiceClient(cc).WatchTodos(ctx, in,",
		"NewTodoServiceClient(cc).SyncTodos(ctx,",
	} {
		if !bytes.Contains(code, []byte(call)) {
			t.Errorf("generated code is missing %s", call)
		}
	}
}

func TestGenerateSharedWire(t *testing.T) {
	dir := t.TempDir()
	for _, api := range []string{"profile", "todo", "profile"} {
		if err := run("../../services/"+api+"/api/v1", filepath.Join(dir, api+".go"), true, "clients"); err != nil {
			t.Fatal(err)
		}
	}
	code, err := os.ReadFile(filepath.Join(dir, "wire.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(code, []byte("package clients\n")) {
		t.Fatalf("unexpected wire.go package:\n%s", code)
	}
	for _, name := range []string{"NewProfileServiceClient", "NewTodoServiceClient"} {
		decl := "var ProviderSet_" + name + " = wire.NewSet(" + name + ")"
		if bytes.Count(code, []byte(decl)) != 1 {
			t.Fatalf("expected one %q in wire.go:\n%s", decl, code)
		}
	}
}

func TestUpdateExistingWire(t *testing.T) {
	path := filepath.Join(t.TempDir(), "wire.go")
	src := `package internal_client

import w "github.com/google/wire"

var ProviderSet_NewExistingClient = w.NewSet(
	NewExistingClient, // keep this comment
)

const version = 1
`
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	code, err := updateWire(path, []string{"NewExistingClient", "NewProfileServiceClient"}, defaultPackage)
	if err != nil {
		t.Fatal(err)
	}
	want := src + "\nvar ProviderSet_NewProfileServiceClient = w.NewSet(NewProfileServiceClient)\n"
	if string(code) != want {
		t.Fatalf("unexpected wire.go:\n%s", code)
	}
}
