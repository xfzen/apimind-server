package buildinfo

import "testing"

func TestCurrentUsesSafeDevelopmentDefaults(t *testing.T) {
	originalVersion, originalCommit, originalBuildTime := Version, Commit, BuildTime
	t.Cleanup(func() {
		Version, Commit, BuildTime = originalVersion, originalCommit, originalBuildTime
	})
	Version, Commit, BuildTime = "", "", ""

	got := Current()
	if got.Version != "dev" || got.Commit != "unknown" || got.BuildTime != "unknown" {
		t.Fatalf("current = %+v", got)
	}
}

func TestCurrentReturnsInjectedValues(t *testing.T) {
	originalVersion, originalCommit, originalBuildTime := Version, Commit, BuildTime
	t.Cleanup(func() {
		Version, Commit, BuildTime = originalVersion, originalCommit, originalBuildTime
	})
	Version, Commit, BuildTime = "v1.2.3", "abc123", "2026-07-22T00:00:00Z"

	got := Current()
	if got.Version != Version || got.Commit != Commit || got.BuildTime != BuildTime {
		t.Fatalf("current = %+v", got)
	}
}
