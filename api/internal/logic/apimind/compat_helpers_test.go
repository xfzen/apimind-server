package apimind

import (
	"reflect"
	"testing"

	"apimind/internal/domain"
)

func TestProjectDetailDefaultsEmptyEnvToLocal(t *testing.T) {
	detail := projectDetail(&domain.Project{ID: 11, Name: "demo"})

	if len(detail.Env) != 1 {
		t.Fatalf("expected one default env, got %d", len(detail.Env))
	}
	if detail.Env[0].Name != "local" {
		t.Fatalf("expected default env name local, got %q", detail.Env[0].Name)
	}
	if detail.Env[0].Domain != "http://127.0.0.1" {
		t.Fatalf("expected default env domain http://127.0.0.1, got %q", detail.Env[0].Domain)
	}
	if detail.Env[0].Header == nil {
		t.Fatal("expected default env header to be an empty array, got nil")
	}
}

func TestParseFlexibleInt64ListAcceptsYapiMemberUids(t *testing.T) {
	got := parseFlexibleInt64List([]string{"11", "", "bad", "13"})
	want := []int64{11, 13}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("expected %#v, got %#v", want, got)
	}
}
