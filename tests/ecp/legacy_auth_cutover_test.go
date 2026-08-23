package ecp_test

import (
	"testing"
	"time"

	"apimind/internal/ecp/legacyauth"
)

func TestLegacyAuthCutoverModes(t *testing.T) {
	now := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		name   string
		config legacyauth.Config
		allow  bool
		reason string
	}{
		{name: "community", allow: true, reason: legacyauth.ReasonCommunityMode},
		{name: "enterprise", config: legacyauth.Config{EnterpriseEnabled: true}, reason: legacyauth.ReasonLegacyAuthDisabled},
		{name: "compatibility", config: legacyauth.Config{EnterpriseEnabled: true, CompatibilityEnabled: true, CompatibilityDeadline: now.Add(time.Hour)}, allow: true, reason: legacyauth.ReasonCompatibilityWindow},
		{name: "cutoff", config: legacyauth.Config{EnterpriseEnabled: true, CompatibilityEnabled: true, CompatibilityDeadline: now.Add(time.Hour), IrreversibleCutoff: true}, reason: legacyauth.ReasonIrreversibleCutoff},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			decision := legacyauth.NewPolicy(test.config, staticClock{now}).AllowLegacyAuthentication()
			if decision.Allow != test.allow || decision.Reason != test.reason {
				t.Fatalf("decision=%+v", decision)
			}
		})
	}
}

type staticClock struct{ now time.Time }

func (c staticClock) Now() time.Time { return c.now }
