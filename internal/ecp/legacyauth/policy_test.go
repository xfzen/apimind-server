package legacyauth

import (
	"testing"
	"time"
)

func TestPolicyKeepsCommunityAuthEnabled(t *testing.T) {
	policy := NewPolicy(Config{}, fixedClock{time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)})
	if decision := policy.AllowLegacyAuthentication(); !decision.Allow || decision.Reason != ReasonCommunityMode {
		t.Fatalf("decision=%+v", decision)
	}
}

func TestPolicyDisablesLegacyAuthInEnterpriseWithoutCompatibility(t *testing.T) {
	policy := NewPolicy(Config{EnterpriseEnabled: true}, fixedClock{time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)})
	if decision := policy.AllowLegacyAuthentication(); decision.Allow || decision.Reason != ReasonLegacyAuthDisabled {
		t.Fatalf("decision=%+v", decision)
	}
}

func TestPolicyAllowsOnlyUnexpiredCompatibilityWindow(t *testing.T) {
	now := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	policy := NewPolicy(Config{EnterpriseEnabled: true, CompatibilityEnabled: true, CompatibilityDeadline: now.Add(time.Hour)}, fixedClock{now})
	if decision := policy.AllowLegacyAuthentication(); !decision.Allow || decision.Reason != ReasonCompatibilityWindow {
		t.Fatalf("decision=%+v", decision)
	}
	policy = NewPolicy(Config{EnterpriseEnabled: true, CompatibilityEnabled: true, CompatibilityDeadline: now}, fixedClock{now})
	if decision := policy.AllowLegacyAuthentication(); decision.Allow || decision.Reason != ReasonCompatibilityExpired {
		t.Fatalf("decision=%+v", decision)
	}
}

func TestIrreversibleCutoffAlwaysWins(t *testing.T) {
	now := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	policy := NewPolicy(Config{EnterpriseEnabled: true, CompatibilityEnabled: true, CompatibilityDeadline: now.Add(time.Hour), IrreversibleCutoff: true}, fixedClock{now})
	if decision := policy.AllowLegacyAuthentication(); decision.Allow || decision.Reason != ReasonIrreversibleCutoff {
		t.Fatalf("decision=%+v", decision)
	}
	if policy.CanRollback() {
		t.Fatal("rollback was allowed after cutoff")
	}
}

func TestCutoverRequiresMappedUsersNoConflictsAndFourteenQuietDays(t *testing.T) {
	now := time.Date(2026, 9, 20, 0, 0, 0, 0, time.UTC)
	ready := EvaluateCutover(CutoverMetrics{ActiveUsers: 20, MappedActiveUsers: 20, LegacyFreeSince: now.Add(-14 * 24 * time.Hour)}, now)
	if !ready.Ready || len(ready.Reasons) != 0 {
		t.Fatalf("readiness=%+v", ready)
	}
	notReady := EvaluateCutover(CutoverMetrics{ActiveUsers: 20, MappedActiveUsers: 19, IdentityConflicts: 1, LegacyFreeSince: now.Add(-13 * 24 * time.Hour)}, now)
	if notReady.Ready || len(notReady.Reasons) != 3 {
		t.Fatalf("readiness=%+v", notReady)
	}
}

type fixedClock struct{ now time.Time }

func (c fixedClock) Now() time.Time { return c.now }
