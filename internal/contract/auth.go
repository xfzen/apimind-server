package contract

import (
	"strings"

	"apimind/internal/domain"
)

func (s Scope) RequireProject(projectID int64) error {
	if projectID <= 0 {
		return InvalidArgument("project_id is required")
	}
	if s.TrustedAllProjects {
		return nil
	}
	if len(s.ProjectIDs) == 0 {
		return PermissionDenied("project scope is empty")
	}
	if _, ok := s.ProjectIDs[projectID]; !ok {
		return PermissionDenied("project is outside token scope")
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

	projectIDs := make(map[int64]struct{}, len(tok.ProjectIDs))
	for _, id := range tok.ProjectIDs {
		if id > 0 {
			projectIDs[id] = struct{}{}
		}
	}
	if len(projectIDs) == 0 {
		return RequestContext{}, PermissionDenied("contract token project scope is empty")
	}

	spaceIDs := make(map[int64]struct{}, len(tok.SpaceIDs))
	for _, id := range tok.SpaceIDs {
		if id > 0 {
			spaceIDs[id] = struct{}{}
		}
	}

	return RequestContext{
		Actor: Actor{UID: tok.ActorUID, Username: actorName, Source: source},
		Scope: Scope{ProjectIDs: projectIDs, SpaceIDs: spaceIDs},
	}, nil
}
