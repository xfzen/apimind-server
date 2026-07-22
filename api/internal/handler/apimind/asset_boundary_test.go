package apimind

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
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

func TestDownloadCrxDoesNotDependOnWorkingDirectory(t *testing.T) {
	t.Chdir(t.TempDir())
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/plugin/download", nil)

	DownloadCrxHandler(nil).ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/zip" {
		t.Fatalf("content type = %q", got)
	}
	assertAssetHash(t, recorder.Body.Bytes(), "35a868b22a5f02ba8842132d242c22a4d9aa6bf98223c1b7bacc2292f8f2a738")
}

func assertAssetHash(t *testing.T, data []byte, want string) {
	t.Helper()
	sum := sha256.Sum256(data)
	if got := hex.EncodeToString(sum[:]); got != want {
		t.Fatalf("sha256 = %s, want %s", got, want)
	}
}
