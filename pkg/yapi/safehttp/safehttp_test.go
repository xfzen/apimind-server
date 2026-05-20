package safehttp

import (
	"context"
	"testing"
)

func TestValidateURLRejectsUnsafeTargets(t *testing.T) {
	tests := []string{
		"http://127.0.0.1:8080/api",
		"http://localhost:8080/api",
		"http://10.0.0.1/api",
		"http://172.16.0.1/api",
		"http://192.168.1.10/api",
		"http://169.254.169.254/latest/meta-data",
		"file:///etc/passwd",
		"ftp://example.com/api.json",
	}
	for _, raw := range tests {
		t.Run(raw, func(t *testing.T) {
			if _, err := ValidateURL(raw); err == nil {
				t.Fatalf("expected %q to be rejected", raw)
			}
		})
	}
}

func TestFetchBytesRejectsLocalhostBeforeRequest(t *testing.T) {
	_, err := FetchBytes(context.Background(), "http://127.0.0.1:1/api.json", 1024)
	if err == nil {
		t.Fatal("expected localhost fetch to be rejected")
	}
}
