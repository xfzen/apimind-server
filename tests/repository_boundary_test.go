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

func TestLegacyBrowserExtensionDistributionIsAbsent(t *testing.T) {
	root := repositoryRoot(t)

	for _, relative := range []string{
		"api/internal/handler/apimind/downloadcrxhandler.go",
		"api/internal/logic/apimind/downloadcrxlogic.go",
		"internal/assets/files/cross-request.zip",
	} {
		if _, err := os.Stat(filepath.Join(root, relative)); !os.IsNotExist(err) {
			t.Fatalf("%s must be removed", relative)
		}
	}

	for _, relative := range []string{
		"docs/apimind.api",
		"api/internal/handler/routes.go",
		"api/openapi/v1/openapi.yaml",
		"internal/assets/assets.go",
		"scripts/container-smoke.sh",
	} {
		content := readFile(t, filepath.Join(root, relative))
		for _, forbidden := range []string{"download_crx", "cross-request", "CrossRequestZip"} {
			if strings.Contains(content, forbidden) {
				t.Fatalf("%s contains removed browser extension integration %q", relative, forbidden)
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

func TestLocalQuickStartConfigIsLoopbackOnly(t *testing.T) {
	root := repositoryRoot(t)
	content := readFile(t, filepath.Join(root, "etc/apimind.local.yaml"))

	for _, required := range []string{
		"Host: 127.0.0.1",
		"Port: 8888",
		"URI: mongodb://127.0.0.1:27017",
		"RegisterEnabled: true",
		"Enabled: false",
	} {
		if !strings.Contains(content, required) {
			t.Fatalf("etc/apimind.local.yaml must contain %q", required)
		}
	}

	for _, forbidden := range []string{
		"Host: 0.0.0.0",
		"DefaultUsername:",
		"DefaultPassword:",
	} {
		if strings.Contains(content, forbidden) {
			t.Fatalf("etc/apimind.local.yaml contains forbidden value %q", forbidden)
		}
	}
}

func TestContainerSmokeBuildsForDockerArchitecture(t *testing.T) {
	root := repositoryRoot(t)
	content := readFile(t, filepath.Join(root, "scripts/container-smoke.sh"))

	for _, required := range []string{
		"docker info --format '{{.Architecture}}'",
		"x86_64|amd64",
		"aarch64|arm64",
		"GOARCH=$docker_goarch",
	} {
		if !strings.Contains(content, required) {
			t.Fatalf("scripts/container-smoke.sh must contain %q", required)
		}
	}

	if strings.Contains(content, "GOARCH=$(go env GOARCH)") {
		t.Fatal("container smoke must not assume Docker uses the host Go architecture")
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
