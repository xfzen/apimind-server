package mongo

import (
	"testing"

	"apimind/internal/domain"
)

func TestContractTokenHash(t *testing.T) {
	got := domain.HashContractToken(" raw-token ")
	want := "34d328009b123fbbb0dc93f18b3e6de1ecf7b1a5783c33dff7ffe1926f09e943"
	if got != want {
		t.Fatalf("unexpected hash: %s", got)
	}
}

func TestContractTokenLookupFilter(t *testing.T) {
	filter := enabledContractTokenFilter(" abc ")
	if filter["token_hash"] != "abc" || filter["enabled"] != true {
		t.Fatalf("unexpected filter: %#v", filter)
	}
}
