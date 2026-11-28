package main

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"strconv"
	"strings"

	"golang.org/x/tools/go/ast/astutil"
)

const wireImport = "github.com/google/wire"

// A nil result means the existing file does not need to be written.
func updateWire(path string, providers []string, packageName string) ([]byte, error) {
	src, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		src = []byte("package " + packageName + "\n")
	} else if err != nil {
		return nil, err
	}

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}
	if file.Name.Name != packageName {
		return nil, fmt.Errorf("expected package %s, got %s", packageName, file.Name.Name)
	}
	var missing []string
	changed := false
	for _, name := range providers {
		constructor, _ := strings.CutSuffix(name, "Default")
		obj := file.Scope.Lookup("ProviderSet_" + constructor)
		if obj == nil {
			missing = append(missing, name)
		} else if constructor != name {
			// Upgrade the previously generated provider without renaming its set.
			value, ok := obj.Decl.(*ast.ValueSpec)
			if ok && len(value.Values) == 1 {
				if call, ok := value.Values[0].(*ast.CallExpr); ok && len(call.Args) == 1 {
					if arg, ok := call.Args[0].(*ast.Ident); ok && arg.Name == constructor {
						arg.Name = name
						changed = true
					}
				}
			}
		}
	}
	if len(missing) == 0 && !changed {
		return nil, nil
	}

	newSet := "wire.NewSet"
	hasWire := false
	for _, spec := range file.Imports {
		path, _ := strconv.Unquote(spec.Path.Value)
		if path != wireImport {
			continue
		}
		hasWire = true
		if spec.Name != nil {
			switch spec.Name.Name {
			case "_":
				return nil, errors.New("cannot use a blank Wire import")
			case ".":
				newSet = "NewSet"
			default:
				newSet = spec.Name.Name + ".NewSet"
			}
		}
	}
	var code bytes.Buffer
	if !hasWire {
		astutil.AddImport(fset, file, wireImport)
	}
	if !hasWire || changed {
		if err := format.Node(&code, fset, file); err != nil {
			return nil, err
		}
	} else {
		code.Write(src)
	}
	code.WriteByte('\n')
	for _, name := range missing {
		constructor, _ := strings.CutSuffix(name, "Default")
		fmt.Fprintf(&code, "var ProviderSet_%s = %s(%s)\n", constructor, newSet, name)
	}
	return format.Source(code.Bytes())
}
