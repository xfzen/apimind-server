package contract

import "testing"

func TestValidateChangeMeta(t *testing.T) {
	valid := ChangeMeta{Source: SourceCodex, ChangeReason: "implement order api", ChangeSummary: "add POST /orders contract"}
	if err := valid.Validate(); err != nil {
		t.Fatalf("valid meta rejected: %v", err)
	}

	cases := []ChangeMeta{
		{Source: "", ChangeReason: "reason", ChangeSummary: "summary"},
		{Source: SourceCodex, ChangeReason: "", ChangeSummary: "summary"},
		{Source: SourceCodex, ChangeReason: "reason", ChangeSummary: ""},
		{Source: Source("bot"), ChangeReason: "reason", ChangeSummary: "summary"},
	}
	for _, tc := range cases {
		if err := tc.Validate(); err == nil {
			t.Fatalf("invalid meta accepted: %+v", tc)
		}
	}
}
