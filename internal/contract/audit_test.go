package contract

import "testing"

func TestValidateChangeMeta(t *testing.T) {
	valid := ChangeMeta{Source: SourceAIAgent, AgentProvider: "codex", ChangeReason: "implement order api", ChangeSummary: "add POST /orders contract"}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid meta rejected: %v", err)
	}

	cases := []ChangeMeta{
		{Source: "", AgentProvider: "codex", ChangeReason: "reason", ChangeSummary: "summary"},
		{Source: SourceAIAgent, ChangeReason: "reason", ChangeSummary: "summary"},
		{Source: SourceAIAgent, AgentProvider: "codex", ChangeReason: "", ChangeSummary: "summary"},
		{Source: SourceAIAgent, AgentProvider: "codex", ChangeReason: "reason", ChangeSummary: ""},
		{Source: Source("bot"), AgentProvider: "codex", ChangeReason: "reason", ChangeSummary: "summary"},
	}
	for _, tc := range cases {
		if err := tc.Validate(); err == nil {
			t.Fatalf("invalid meta accepted: %+v", tc)
		}
	}
}
