package contractgen

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestCompatibilityContractIsValid(t *testing.T) {
	contract, err := LoadCompatibility(filepath.Join(repositoryRoot(t), "api/compatibility/v1/routes.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(contract.Routes) != 4 {
		t.Fatalf("routes = %d", len(contract.Routes))
	}
	if len(contract.MockFamily.Methods) != 7 || len(contract.MockFamily.Paths) != 9 {
		t.Fatalf("mock family = %d methods x %d paths", len(contract.MockFamily.Methods), len(contract.MockFamily.Paths))
	}
}

func TestGeneratedCompatibilityRoutesAreCurrent(t *testing.T) {
	root := repositoryRoot(t)
	contract, err := LoadCompatibility(filepath.Join(root, "api/compatibility/v1/routes.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	want, err := GenerateCompatibility(contract)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(root, "api/internal/handler/compat_routes_gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("generated compatibility routes are stale; run contractgen compat")
	}
}

func TestCompatibilityValidationRejectsInvalidContracts(t *testing.T) {
	valid, err := LoadCompatibility(filepath.Join(repositoryRoot(t), "api/compatibility/v1/routes.yaml"))
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		mutate  func(*Compatibility)
		message string
	}{
		{
			name: "duplicate method and path",
			mutate: func(contract *Compatibility) {
				contract.Routes[1].Methods = []string{"GET"}
				contract.Routes[1].Path = contract.Routes[0].Path
			},
			message: "duplicate route",
		},
		{
			name: "unknown handler",
			mutate: func(contract *Compatibility) {
				contract.Routes[0].HandlerKey = "unknown"
			},
			message: "unknown handler_key",
		},
		{
			name: "missing OpenAPI disposition",
			mutate: func(contract *Compatibility) {
				contract.Routes[0].OpenAPI = ""
			},
			message: "openapi",
		},
		{
			name: "wrong mock template count",
			mutate: func(contract *Compatibility) {
				contract.MockFamily.Paths = contract.MockFamily.Paths[:8]
			},
			message: "9 paths",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			candidate := valid.Clone()
			test.mutate(&candidate)
			err := candidate.Validate()
			if err == nil || !strings.Contains(err.Error(), test.message) {
				t.Fatalf("error = %v", err)
			}
		})
	}
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve test file")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(filename), "../.."))
}
