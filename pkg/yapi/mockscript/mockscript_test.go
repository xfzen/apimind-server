package mockscript

import (
	"context"
	"testing"
	"time"
)

func TestDisabledRunnerReturnsInput(t *testing.T) {
	got, err := Run(context.Background(), SandboxConfig{Enabled: false, Timeout: time.Second}, map[string]any{"httpCode": 200}, `context.httpCode = 500`)
	if err != nil {
		t.Fatal(err)
	}
	if got["httpCode"] != 200 {
		t.Fatalf("unexpected context: %+v", got)
	}
}

func TestRunMutatesContext(t *testing.T) {
	got, err := NewRunner(SandboxConfig{Enabled: true, Timeout: time.Second}).Run(context.Background(), map[string]any{"httpCode": 200}, `
		context.httpCode = 201;
		context.resHeader = {"x-mock":"yes"};
		context.mockJson = {"ok": true};
		context.delay = 1;
	`)
	if err != nil {
		t.Fatal(err)
	}
	if got["httpCode"] != int64(201) || got["delay"] != int64(1) {
		t.Fatalf("unexpected context: %+v", got)
	}
	if got["mockJson"].(map[string]any)["ok"] != true {
		t.Fatalf("unexpected mock json: %+v", got["mockJson"])
	}
}

func TestPromiseSetTimeoutAndTimeout(t *testing.T) {
	start := time.Now()
	got, err := NewRunner(SandboxConfig{Enabled: true, Timeout: time.Second}).Run(context.Background(), map[string]any{}, `
		context.promise = new Promise(function(resolve){ setTimeout(resolve, 10); });
		context.done = true;
	`)
	if err != nil {
		t.Fatal(err)
	}
	if got["done"] != true || time.Since(start) < 10*time.Millisecond {
		t.Fatalf("setTimeout did not run: %+v", got)
	}

	_, err = NewRunner(SandboxConfig{Enabled: true, Timeout: 20 * time.Millisecond}).Run(context.Background(), map[string]any{}, `while(true) {}`)
	if err == nil {
		t.Fatal("expected timeout")
	}
}

func TestSandboxBlocksNetworkAndFilePrimitives(t *testing.T) {
	_, err := NewRunner(SandboxConfig{Enabled: true, Timeout: time.Second}).Run(context.Background(), map[string]any{}, `require("fs")`)
	if err == nil {
		t.Fatal("expected blocked require")
	}
	_, err = NewRunner(SandboxConfig{Enabled: true, Timeout: time.Second}).Run(context.Background(), map[string]any{}, `fetch("https://example.com")`)
	if err == nil {
		t.Fatal("expected blocked fetch")
	}
	_, err = NewRunner(SandboxConfig{Enabled: true, Timeout: time.Second}).Run(context.Background(), map[string]any{}, `Function("return this")().fetch("https://example.com")`)
	if err == nil {
		t.Fatal("expected blocked global fetch")
	}
	_, err = NewRunner(SandboxConfig{Enabled: true, Timeout: time.Second}).Run(context.Background(), map[string]any{}, `eval("context.ok = true")`)
	if err == nil {
		t.Fatal("expected blocked eval")
	}
	_, err = NewRunner(SandboxConfig{Enabled: true, Timeout: time.Second}).Run(context.Background(), map[string]any{}, `Function("context.ok = true")()`)
	if err == nil {
		t.Fatal("expected blocked Function")
	}
}
