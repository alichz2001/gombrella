// Command service_nats_deligator generates, for every gRPC service in a Go
// package, a NATS request-reply client and server with one subject per RPC:
//
//	go run ./pkg/service_nats_deligator -package v1 -pkg ./services/todo/api/v1 -out services/todo/pkg/nats_rpc/v1/todo.go
//
// New<Service>NATSClient(nc, decode) returns the gRPC client interface and
// New<Service>NATSServer(nc, server, pool, decode) answers it until its cleanup
// runs; both fit Wire. Streaming RPCs return ErrStreaming.
package main

import (
	"bytes"
	_ "embed"
	"flag"
	"fmt"
	"go/constant"
	"go/format"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"golang.org/x/tools/go/packages"
)

//go:embed deligator.go.tmpl
var deligatorTemplate string

const (
	grpcPath    = "google.golang.org/grpc"
	natsPath    = "github.com/nats-io/nats.go"
	runtimePath = "github.com/alichz2001/gombrella/pkg/service_nats_deligator/natsrpc"
)

type method struct {
	Name, Request, Result, Response, Subject string
	Streaming                                bool
}

type service struct {
	Name, FullName string
	Methods        []method
}

func main() {
	pkg := flag.String("pkg", "", "Go package containing the generated gRPC interfaces")
	out := flag.String("out", "", "output .go file")
	packageName := flag.String("package", "nats_rpc", "Go package name for the generated file")
	flag.Parse()
	if *pkg == "" || *out == "" || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*pkg, *out, *packageName); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(pattern, out, packageName string) error {
	if !token.IsIdentifier(packageName) || packageName == "_" {
		return fmt.Errorf("invalid Go package name %q", packageName)
	}
	pkgs, err := packages.Load(&packages.Config{Mode: packages.NeedName | packages.NeedTypes}, pattern)
	if err != nil {
		return err
	}
	if len(pkgs) != 1 {
		return fmt.Errorf("%q must match exactly one Go package", pattern)
	}
	if packages.PrintErrors(pkgs) != 0 {
		return fmt.Errorf("could not load %q", pattern)
	}
	code, err := generate(pkgs[0].Types, packageName)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	return os.WriteFile(out, code, 0o644)
}

// imports names the packages the generated file imports.
type imports struct {
	names map[string]string // by import path
	used  map[string]bool   // names already taken
}

// add records p and returns the name the generated file calls it by.
func (im imports) add(p *types.Package) string {
	path := p.Path()
	if name, ok := im.names[path]; ok {
		return name
	}
	name := p.Name()
	if path != "context" && path != grpcPath {
		for i := 2; im.used[name] || types.Universe.Lookup(name) != nil; i++ {
			name = fmt.Sprintf("%s%d", p.Name(), i)
		}
	}
	im.names[path], im.used[name] = name, true
	return name
}

func generate(pkg *types.Package, packageName string) ([]byte, error) {
	// Names the template uses itself are taken from the start.
	im := imports{names: map[string]string{}, used: map[string]bool{
		"context": true, "grpc": true, "nats": true, "natsrpc": true,
		"wire": true, "pool": true, "decode": true, "ctx": true, "in": true, "out": true, "nc": true, "c": true, "s": true,
		"stop": true, "err": true, "cleanup": true,
	}}

	var services []service
	scope := pkg.Scope()
	for _, name := range scope.Names() {
		base, ok := strings.CutSuffix(name, "Client")
		if !ok || scope.Lookup(base+"_ServiceDesc") == nil {
			continue
		}
		clientType, ok := scope.Lookup(name).(*types.TypeName)
		serverType, hasServer := scope.Lookup(base + "Server").(*types.TypeName)
		if !ok || !hasServer {
			continue
		}
		client, ok := clientType.Type().Underlying().(*types.Interface)
		server, hasServer := serverType.Type().Underlying().(*types.Interface)
		if !ok || !hasServer {
			continue
		}
		s := service{Name: base}
		for i := 0; i < client.NumMethods(); i++ {
			rpc := client.Method(i)
			sig := rpc.Signature()
			params, results := sig.Params(), sig.Results()
			serverRPC, _, _ := types.LookupFieldOrMethod(server, false, pkg, rpc.Name())
			if serverRPC == nil || !sig.Variadic() || params.Len() < 2 || params.Len() > 3 || results.Len() != 2 ||
				types.TypeString(params.At(0).Type(), nil) != "context.Context" ||
				types.TypeString(params.At(params.Len()-1).Type(), nil) != "[]google.golang.org/grpc.CallOption" {
				return nil, fmt.Errorf("%s.%s does not have a generated gRPC signature", name, rpc.Name())
			}
			full, ok := scope.Lookup(base + "_" + rpc.Name() + "_FullMethodName").(*types.Const)
			if !ok {
				return nil, fmt.Errorf("%s_%s_FullMethodName is missing; regenerate the gRPC bindings", base, rpc.Name())
			}
			// "/pkg.Service/Method" names the subject "rpc.pkg.Service.Method".
			path := strings.TrimPrefix(constant.StringVal(full.Val()), "/")
			s.FullName, _, _ = strings.Cut(path, "/")
			m := method{
				Name:      rpc.Name(),
				Subject:   "rpc." + strings.ReplaceAll(path, "/", "."),
				Result:    types.TypeString(results.At(0).Type(), im.add),
				Streaming: serverRPC.Type().(*types.Signature).Results().Len() == 1,
			}
			if params.Len() == 3 {
				m.Request = types.TypeString(params.At(1).Type(), im.add)
			}
			if !m.Streaming {
				m.Response = strings.TrimPrefix(m.Result, "*")
			}
			im.names["context"], im.names[grpcPath] = "context", "grpc"
			s.Methods = append(s.Methods, m)
		}
		services = append(services, s)
	}
	if len(services) == 0 {
		return nil, fmt.Errorf("no gRPC client/server interfaces found in %s", pkg.Path())
	}
	source := im.add(pkg)
	im.names[natsPath], im.names[runtimePath], im.names["github.com/google/wire"] = "nats", "natsrpc", "wire"
	var code bytes.Buffer
	if err := template.Must(template.New("deligator").Parse(deligatorTemplate)).Execute(&code, struct {
		Package, Source string
		Imports         map[string]string
		Services        []service
	}{packageName, source, im.names, services}); err != nil {
		return nil, err
	}
	return format.Source(code.Bytes())
}
