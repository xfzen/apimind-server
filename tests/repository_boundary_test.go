package tests

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestServerRuntimeHasNoSiblingRepositoryFallbacks(t *testing.T) {
	root := repositoryRoot(t)
	for _, relative := range []string{
		"api/internal/handler/apimind/downloadcrxhandler.go",
		"api/internal/handler/apimind/user_compat.go",
	} {
		content := readFile(t, filepath.Join(root, relative))
		for _, forbidden := range []string{"../yapi", "../web", "os.ReadFile", "http.ServeFile"} {
			if strings.Contains(content, forbidden) {
				t.Fatalf("%s contains forbidden runtime fallback %q", relative, forbidden)
			}
		}
	}
}

func TestDockerPackagesPrebuiltBinaryWithoutCompiling(t *testing.T) {
	root := repositoryRoot(t)
	dockerfile := readFile(t, filepath.Join(root, "Dockerfile"))
	if strings.Count(dockerfile, "FROM ") != 1 {
		t.Fatalf("Dockerfile must have exactly one runtime stage")
	}
	if !strings.Contains(dockerfile, "COPY dist/apimind-server /app/apimind-server") {
		t.Fatal("Dockerfile must copy the prebuilt Server binary")
	}
	for _, forbidden := range []string{"FROM golang", "go build", "go test", "../"} {
		if strings.Contains(dockerfile, forbidden) {
			t.Fatalf("Dockerfile contains forbidden build behavior %q", forbidden)
		}
	}
}

func TestRepositoryConfigsDoNotContainDefaultCredentials(t *testing.T) {
	root := repositoryRoot(t)
	for _, relative := range []string{"etc/apimind.yaml", "etc/apimind.docker.yaml"} {
		content := readFile(t, filepath.Join(root, relative))
		for _, forbidden := range []string{"DefaultUsername: admin", "DefaultPassword: admin"} {
			if strings.Contains(content, forbidden) {
				t.Fatalf("%s contains default credential %q", relative, forbidden)
			}
		}
	}
}

func repositoryRoot(t *testing.T) string {
	t.Helper()
	_, filename, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("resolve test file path")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(filename), ".."))
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}
