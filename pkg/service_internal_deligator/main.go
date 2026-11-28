package main

import (
	"bytes"
	_ "embed"
	"flag"
	"fmt"
	"go/format"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"golang.org/x/tools/go/packages"
)

//go:embed client.go.tmpl
var clientTemplate string

const (
	defaultPackage = "internal_client"
	grpcPath       = "google.golang.org/grpc"
	streamPath     = "github.com/alichz2001/gombrella/pkg/service_internal_deligator/stream"
)

type method struct {
	Name, Request, Result string
	Streaming             bool
}

type service struct {
	Name    string
	Methods []method
}

func main() {
	pkg := flag.String("pkg", "", "Go package containing the generated gRPC interfaces")
	out := flag.String("out", "", "output .go file")
	packageName := flag.String("package", defaultPackage, "Go package name for generated files")
	wire := flag.Bool("wire", false, "register client constructors in the output package's wire.go")
	withTracer := flag.Bool("with-tracer", false, "generate tracer options for existing GoWrap client tracing decorators")
	flag.Parse()
	if *pkg == "" || *out == "" || flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*pkg, *out, *wire, *packageName, *withTracer); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(pattern, out string, withWire bool, packageName string, withTracer bool) error {
	if !token.IsIdentifier(packageName) || packageName == "_" {
		return fmt.Errorf("invalid Go package name %q", packageName)
	}
	dir := filepath.Dir(out)
	wirePath := filepath.Join(dir, "wire.go")
	if withWire && filepath.Clean(out) == wirePath {
		return fmt.Errorf("-out cannot be wire.go when -wire is enabled")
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
	code, providers, err := generate(pkgs[0].Types, packageName, withTracer, withWire)
	if err != nil {
		return err
	}
	var wireCode []byte
	if withWire {
		wireCode, err = updateWire(wirePath, providers, packageName)
		if err != nil {
			return fmt.Errorf("%s: %w", wirePath, err)
		}
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(out, code, 0o644); err != nil {
		return err
	}
	if wireCode != nil {
		return os.WriteFile(wirePath, wireCode, 0o644)
	}
	return nil
}

func generate(pkg *types.Package, packageName string, withTracer, withWire bool) ([]byte, []string, error) {
	imports := map[string]string{}
	used := map[string]bool{
		"context": true, "grpc": true, "localstream": true, "ctx": true, "in": true,
		"opts": true, "c": true, "cc": true, "finish": true, "s": true,
		"registrar": true, "client": true, "opt": true,
	}
	if withTracer {
		imports["go.opentelemetry.io/otel/trace"] = "trace"
		used["trace"], used["tracer"] = true, true
	}
	qualify := func(p *types.Package) string {
		path := p.Path()
		if name, ok := imports[path]; ok {
			return name
		}
		name := p.Name()
		switch path {
		case "context", grpcPath:
			// These aliases are also used directly by the template.
		default:
			for i := 2; used[name] || types.Universe.Lookup(name) != nil; i++ {
				name = fmt.Sprintf("%s%d", p.Name(), i)
			}
		}
		imports[path], used[name] = name, true
		return name
	}

	var services []service
	var providers []string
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
				return nil, nil, fmt.Errorf("%s.%s does not have a generated gRPC signature", name, rpc.Name())
			}
			imports["context"] = "context"
			imports[grpcPath] = "grpc"
			m := method{
				Name:      rpc.Name(),
				Result:    types.TypeString(results.At(0).Type(), qualify),
				Streaming: serverRPC.Type().(*types.Signature).Results().Len() == 1,
			}
			if params.Len() == 3 {
				m.Request = types.TypeString(params.At(1).Type(), qualify)
			}
			if m.Streaming {
				imports[streamPath] = "localstream"
			}
			s.Methods = append(s.Methods, m)
		}
		services = append(services, s)
		providers = append(providers, "New"+base+"ClientDefault")
		if withTracer {
			if scope.Lookup("New"+base+"ClientWithTracing") == nil {
				return nil, nil, fmt.Errorf("generate the GoWrap tracing decorator for %s before using -with-tracer", name)
			}
		}
	}
	if len(services) == 0 {
		return nil, nil, fmt.Errorf("no gRPC client/server interfaces found in %s", pkg.Path())
	}
	source := qualify(pkg)
	var code bytes.Buffer
	if err := template.Must(template.New("client").Parse(clientTemplate)).Execute(&code, struct {
		Package    string
		Source     string
		Imports    map[string]string
		Services   []service
		WithTracer bool
		WithWire   bool
	}{packageName, source, imports, services, withTracer, withWire}); err != nil {
		return nil, nil, err
	}
	formatted, err := format.Source(code.Bytes())
	return formatted, providers, err
}
