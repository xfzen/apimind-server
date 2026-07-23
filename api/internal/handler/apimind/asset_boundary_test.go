package apimind

import (
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestDefaultAvatarDoesNotDependOnWorkingDirectory(t *testing.T) {
	t.Chdir(t.TempDir())

	data, contentType := defaultAvatarImage()
	if contentType != "image/png" {
		t.Fatalf("content type = %q", contentType)
	}
	assertAssetHash(t, data, "0798de4149e84f168bc694493cf6d765ed79442a3843b6ade226fb1254865da5")
}

func assertAssetHash(t *testing.T, data []byte, want string) {
	t.Helper()
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != want {
		t.Fatalf("sha256 = %s, want %s", got, want)
	}
}
