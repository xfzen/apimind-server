package contract

import "strings"

func (m ChangeMeta) Validate() error {
	switch m.Source {
	case SourceManual, SourceCodex, SourceClaude:
	default:
		return InvalidArgument("source must be manual, codex, or claude")
	}
	if strings.TrimSpace(m.ChangeReason) == "" {
		return InvalidArgument("change_reason is required")
	}
	if strings.TrimSpace(m.ChangeSummary) == "" {
		return InvalidArgument("change_summary is required")
	}
	return nil
}
