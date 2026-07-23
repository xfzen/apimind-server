package contract

import (
	"testing"

	"apimind/internal/domain"
)

func TestScopeRequireProjectOnlyValidatesProjectID(t *testing.T) {
	scope := Scope{}
	if err := scope.RequireProject(1001); err != nil {
		t.Fatalf("allowed project rejected: %v", err)
	}
	if err := scope.RequireProject(0); err == nil {
		t.Fatalf("expected invalid project id error")
	}
}

func TestScopeTrustedAllProjects(t *testing.T) {
	scope := Scope{TrustedAllProjects: true}
	if err := scope.RequireProject(2002); err != nil {
		t.Fatalf("trusted manual scope rejected: %v", err)
	}
}

func TestManualRequestContext(t *testing.T) {
	rc := ManualRequestContext(7, "")
	if rc.Actor.UID != 7 || rc.Actor.Username != "manual" || rc.Actor.Source != SourceManual {
		t.Fatalf("unexpected actor: %+v", rc.Actor)
	}
	if !rc.Scope.TrustedAllProjects {
		t.Fatalf("manual context must use trusted web scope")
	}
}

func TestTokenRequestContext(t *testing.T) {
	rc, err := TokenRequestContext(domain.ContractToken{
		ActorUID:   42,
		ActorName:  "codex",
		Source:     "codex",
		ProjectIDs: []int64{1001},
		SpaceIDs:   []int64{9},
	})
	if err != nil {
		t.Fatalf("token context rejected: %v", err)
	}
	if rc.Actor.UID != 42 || rc.Actor.Username != "codex" || rc.Actor.Source != SourceCodex {
		t.Fatalf("unexpected actor: %+v", rc.Actor)
	}
	if rc.Scope.TrustedAllProjects {
		t.Fatalf("token context must not use trusted all projects")
	}
	if len(rc.Scope.ProjectIDs) != 0 || len(rc.Scope.SpaceIDs) != 0 {
		t.Fatalf("token data scope should not restrict ApiMind data: %+v", rc.Scope)
	}
}

func TestTokenRequestContextAllowsTokenWithoutDataScope(t *testing.T) {
	if _, err := TokenRequestContext(domain.ContractToken{ActorName: "codex", Source: "codex"}); err != nil {
		t.Fatalf("token without project scope should be accepted: %v", err)
	}
}
