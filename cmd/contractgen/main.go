package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"apimind/internal/contractgen"
	contractmcp "apimind/internal/mcp"
)

func main() {
	if len(os.Args) < 2 {
		fatalf("usage: contractgen compat | contractgen openapi SWAGGER_JSON | contractgen mcp")
	}
	switch os.Args[1] {
	case "compat":
		if len(os.Args) != 2 {
			fatalf("usage: contractgen compat")
		}
		generateCompatibility()
	case "openapi":
		if len(os.Args) != 3 {
			fatalf("usage: contractgen openapi SWAGGER_JSON")
		}
		generateOpenAPI(os.Args[2])
	case "mcp":
		if len(os.Args) != 2 {
			fatalf("usage: contractgen mcp")
		}
		generateMCPManifest()
	default:
		fatalf("unknown generation target %q", os.Args[1])
	}
}

func generateMCPManifest() {
	content, err := contractmcp.GenerateManifest(context.Background())
	if err != nil {
		fatalf("generate MCP manifest: %v", err)
	}
	if err := writeAtomic("api/mcp/v1/tools.json", content); err != nil {
		fatalf("write MCP manifest: %v", err)
	}
}

func generateOpenAPI(swaggerPath string) {
	contract, err := contractgen.LoadCompatibility("api/compatibility/v1/routes.yaml")
	if err != nil {
		fatalf("%v", err)
	}
	content, err := contractgen.GenerateOpenAPI(swaggerPath, contract)
	if err != nil {
		fatalf("%v", err)
	}
	if err := writeAtomic("api/openapi/v1/openapi.yaml", content); err != nil {
		fatalf("write OpenAPI: %v", err)
	}
}

func generateCompatibility() {
	contract, err := contractgen.LoadCompatibility("api/compatibility/v1/routes.yaml")
	if err != nil {
		fatalf("%v", err)
	}
	content, err := contractgen.GenerateCompatibility(contract)
	if err != nil {
		fatalf("%v", err)
	}
	if err := writeAtomic("api/internal/handler/compat_routes_gen.go", content); err != nil {
		fatalf("write compatibility routes: %v", err)
	}
}

func writeAtomic(path string, content []byte) error {
	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(directory, ".contractgen-*")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if _, err := temporary.Write(content); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Chmod(0o644); err != nil {
		_ = temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	return os.Rename(temporaryPath, path)
}

func fatalf(format string, values ...any) {
	_, _ = fmt.Fprintf(os.Stderr, format+"\n", values...)
	os.Exit(1)
}
