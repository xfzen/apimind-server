package ecp

import (
	"context"
	"errors"
	"fmt"
)

const (
	ReasonCommunityMode = "community_mode"
	ReasonUnavailable   = "ecp_unavailable"
)

var (
	ErrUnavailable      = errors.New("ecp unavailable")
	ErrResourceNotFound = errors.New("resource not found")
)

type Request struct {
	EnterpriseID          string
	ApplicationInstanceID string
	PrincipalID           string
	Action                string
	ResourceType          string
	ResourceID            string
	ResourceVersion       uint64
}

type Decision struct {
	Allow                     bool
	Reason                    string
	PolicyVersion             uint64
	LifecycleVersion          uint64
	IdentitySyncVersion       uint64
	AuthorizedResourceVersion uint64
}

type Authorizer interface {
	Authorize(context.Context, Request) (Decision, error)
	BatchAuthorize(context.Context, []Request) ([]Decision, error)
}

type modeAuthorizer struct {
	enabled bool
	remote  Authorizer
}

func NewModeAuthorizer(enabled bool, remote Authorizer) Authorizer {
	return &modeAuthorizer{enabled: enabled, remote: remote}
}

func (a *modeAuthorizer) Authorize(ctx context.Context, request Request) (Decision, error) {
	if !a.enabled {
		return Decision{Allow: true, Reason: ReasonCommunityMode}, nil
	}
	if a.remote == nil {
		return unavailableDecision(nil)
	}
	decision, err := a.remote.Authorize(ctx, request)
	if err != nil {
		return unavailableDecision(err)
	}
	return decision, nil
}

func (a *modeAuthorizer) BatchAuthorize(ctx context.Context, requests []Request) ([]Decision, error) {
	if !a.enabled {
		decisions := make([]Decision, len(requests))
		for index := range decisions {
			decisions[index] = Decision{Allow: true, Reason: ReasonCommunityMode}
		}
		return decisions, nil
	}
	if a.remote == nil {
		_, err := unavailableDecision(nil)
		return nil, err
	}
	decisions, err := a.remote.BatchAuthorize(ctx, requests)
	if err != nil {
		_, unavailableErr := unavailableDecision(err)
		return nil, unavailableErr
	}
	return decisions, nil
}

func unavailableDecision(cause error) (Decision, error) {
	if cause == nil {
		return Decision{Reason: ReasonUnavailable}, ErrUnavailable
	}
	return Decision{Reason: ReasonUnavailable}, fmt.Errorf("%w: %v", ErrUnavailable, cause)
}
