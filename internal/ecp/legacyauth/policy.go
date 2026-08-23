package legacyauth

import "time"

const (
	ReasonCommunityMode        = "community_mode"
	ReasonCompatibilityWindow  = "legacy_auth_compat"
	ReasonCompatibilityExpired = "legacy_auth_expired"
	ReasonLegacyAuthDisabled   = "legacy_auth_disabled"
	ReasonIrreversibleCutoff   = "legacy_auth_cutoff"
)

type Clock interface{ Now() time.Time }

type realClock struct{}

func (realClock) Now() time.Time { return time.Now().UTC() }

type Config struct {
	EnterpriseEnabled     bool
	CompatibilityEnabled  bool
	CompatibilityDeadline time.Time
	IrreversibleCutoff    bool
}

type Decision struct {
	Allow    bool
	Reason   string
	Deadline time.Time
}

type Policy struct {
	config Config
	clock  Clock
}

type CutoverMetrics struct {
	ActiveUsers, MappedActiveUsers, IdentityConflicts int64
	LegacyFreeSince                                   time.Time
}

type CutoverReadiness struct {
	Ready   bool
	Reasons []string
}

func EvaluateCutover(metrics CutoverMetrics, now time.Time) CutoverReadiness {
	reasons := make([]string, 0, 3)
	if metrics.ActiveUsers < 0 || metrics.MappedActiveUsers != metrics.ActiveUsers {
		reasons = append(reasons, "active_users_unmapped")
	}
	if metrics.IdentityConflicts != 0 {
		reasons = append(reasons, "identity_conflicts_unresolved")
	}
	quietSince := metrics.LegacyFreeSince.UTC()
	if quietSince.IsZero() || now.UTC().Before(quietSince) || now.UTC().Sub(quietSince) < 14*24*time.Hour {
		reasons = append(reasons, "legacy_usage_quiet_period_incomplete")
	}
	return CutoverReadiness{Ready: len(reasons) == 0, Reasons: reasons}
}

func NewPolicy(config Config, clock Clock) *Policy {
	if clock == nil {
		clock = realClock{}
	}
	return &Policy{config: config, clock: clock}
}

func (p *Policy) AllowLegacyAuthentication() Decision {
	if p == nil || !p.config.EnterpriseEnabled {
		return Decision{Allow: true, Reason: ReasonCommunityMode}
	}
	if p.config.IrreversibleCutoff {
		return Decision{Reason: ReasonIrreversibleCutoff}
	}
	if !p.config.CompatibilityEnabled {
		return Decision{Reason: ReasonLegacyAuthDisabled}
	}
	deadline := p.config.CompatibilityDeadline.UTC()
	if deadline.IsZero() || !p.clock.Now().UTC().Before(deadline) {
		return Decision{Reason: ReasonCompatibilityExpired, Deadline: deadline}
	}
	return Decision{Allow: true, Reason: ReasonCompatibilityWindow, Deadline: deadline}
}

func (p *Policy) CanRollback() bool {
	return p != nil && p.config.EnterpriseEnabled && !p.config.IrreversibleCutoff && p.AllowLegacyAuthentication().Allow
}
