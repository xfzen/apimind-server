package ecp

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strconv"
	"strings"
	"testing"
)

func TestConnectorImportsOnlyPublicECPSDK(t *testing.T) {
	packages, err := parser.ParseDir(token.NewFileSet(), ".", nil, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	for _, pkg := range packages {
		for filename, file := range pkg.Files {
			ast.Inspect(file, func(node ast.Node) bool {
				importSpec, ok := node.(*ast.ImportSpec)
				if !ok {
					return true
				}
				path, unquoteErr := strconv.Unquote(importSpec.Path.Value)
				if unquoteErr != nil {
					t.Fatalf("%s: %v", filename, unquoteErr)
				}
				if strings.HasPrefix(path, "github.com/xfzen/ecp/") && path != "github.com/xfzen/ecp/sdk/go/connector/v1" {
					t.Errorf("%s imports non-SDK ECP package %q", filename, path)
				}
				return true
			})
		}
	}
}
