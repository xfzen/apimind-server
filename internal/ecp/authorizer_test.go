package ecp

import (
	"context"
	"errors"
	"testing"
)

type authorizationClientFunc func(context.Context, Request) (Decision, error)

func (f authorizationClientFunc) Authorize(ctx context.Context, request Request) (Decision, error) {
	return f(ctx, request)
}

func (f authorizationClientFunc) BatchAuthorize(ctx context.Context, requests []Request) ([]Decision, error) {
	decisions := make([]Decision, len(requests))
	for index := range requests {
		decision, err := f(ctx, requests[index])
		if err != nil {
			return nil, err
		}
		decisions[index] = decision
	}
	return decisions, nil
}

func TestCommunityAuthorizerPreservesExistingBehaviorWithoutECPCall(t *testing.T) {
	calls := 0
	remote := authorizationClientFunc(func(context.Context, Request) (Decision, error) {
		calls++
		return Decision{}, errors.New("unexpected ECP call")
	})

	authorizer := NewModeAuthorizer(false, remote)
	decision, err := authorizer.Authorize(context.Background(), Request{Action: "project.read", ResourceID: "1"})
	if err != nil {
		t.Fatal(err)
	}
	if !decision.Allow || decision.Reason != ReasonCommunityMode {
		t.Fatalf("decision = %+v", decision)
	}
	if calls != 0 {
		t.Fatalf("ECP calls = %d, want 0", calls)
	}
}

func TestEnterpriseAuthorizerFailsClosedWhenECPIsUnavailable(t *testing.T) {
	remote := authorizationClientFunc(func(context.Context, Request) (Decision, error) {
		return Decision{}, errors.New("ecp unavailable")
	})

	authorizer := NewModeAuthorizer(true, remote)
	decision, err := authorizer.Authorize(context.Background(), Request{Action: "project.read", ResourceID: "1"})
	if !errors.Is(err, ErrUnavailable) {
		t.Fatalf("error = %v, want %v", err, ErrUnavailable)
	}
	if decision.Allow || decision.Reason != ReasonUnavailable {
		t.Fatalf("decision = %+v", decision)
	}
}
