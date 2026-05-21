package contract

import (
	"strings"

	"apimind/internal/domain"
)

func (s Scope) RequireProject(projectID int64) error {
	if projectID <= 0 {
		return InvalidArgument("project_id is required")
	}
	return nil
}

func ManualRequestContext(uid int64, username string) RequestContext {
	if strings.TrimSpace(username) == "" {
		username = "manual"
	}
	return RequestContext{
		Actor: Actor{UID: uid, Username: username, Source: SourceManual},
		Scope: Scope{TrustedAllProjects: true},
	}
}

func TokenRequestContext(tok domain.ContractToken) (RequestContext, error) {
	source := Source(tok.Source)
	if source == "" {
		source = SourceCodex
	}
	switch source {
	case SourceCodex, SourceClaude:
	default:
		return RequestContext{}, InvalidArgument("contract token source must be codex or claude")
	}

	actorName := strings.TrimSpace(tok.ActorName)
	if actorName == "" {
		actorName = "codex"
	}

	return RequestContext{
		Actor: Actor{UID: tok.ActorUID, Username: actorName, Source: source},
		Scope: Scope{},
	}, nil
}
