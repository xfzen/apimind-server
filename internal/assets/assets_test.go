package assets

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestEmbeddedAssetsMatchApprovedWebBaseline(t *testing.T) {
	avatar, contentType := Avatar()
	if contentType != "image/png" {
		t.Fatalf("avatar content type = %q", contentType)
	}
	assertSHA256(t, avatar, "0798de4149e84f168bc694493cf6d765ed79442a3843b6ade226fb1254865da5")
}

func assertSHA256(t *testing.T, data []byte, want string) {
	t.Helper()
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != want {
		t.Fatalf("sha256 = %s, want %s", got, want)
	}
}
