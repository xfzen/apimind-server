package ecp

import (
	"context"
	"testing"
)

type resourceStoreFixture struct {
	resources []Resource
}

func (f resourceStoreFixture) Search(_ context.Context, resourceType, _ string, _ int) ([]Resource, error) {
	result := make([]Resource, 0, len(f.resources))
	for _, resource := range f.resources {
		if resource.Type == resourceType {
			result = append(result, resource)
		}
	}
	return result, nil
}

func (f resourceStoreFixture) Resolve(_ context.Context, resourceType, resourceID string) (Resource, error) {
	for _, resource := range f.resources {
		if resource.Type == resourceType && resource.ID == resourceID {
			return resource, nil
		}
	}
	return Resource{}, ErrResourceNotFound
}

func TestInstanceAdminCannotDiscoverUnauthorizedProject(t *testing.T) {
	store := resourceStoreFixture{resources: []Resource{{Type: "project", ID: "2", DisplayName: "secret", Version: 1}}}
	authorizer := authorizationClientFunc(func(_ context.Context, request Request) (Decision, error) {
		return Decision{Allow: request.ResourceID == "1", Reason: "fixture"}, nil
	})
	provider := NewResourceProvider(store, authorizer)

	results, err := provider.SearchResources(context.Background(), DelegatedSearch{
		ActorPrincipalID: "instance-admin",
		RequestedAction:  "project.member.manage",
		ResourceType:     "project",
		Query:            "secret",
		Limit:            10,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(results) != 0 {
		t.Fatalf("unauthorized resources leaked = %+v", results)
	}
}

func TestResourceProviderRejectsMismatchedDecisionCount(t *testing.T) {
	store := resourceStoreFixture{resources: []Resource{{Type: "project", ID: "1"}}}
	authorizer := &shortBatchAuthorizer{}
	provider := NewResourceProvider(store, authorizer)
	if _, err := provider.SearchResources(context.Background(), DelegatedSearch{ActorPrincipalID: "principal", RequestedAction: "project.read", ResourceType: "project"}); err == nil {
		t.Fatal("expected decision count error")
	}
}

type shortBatchAuthorizer struct{}

func (*shortBatchAuthorizer) Authorize(context.Context, Request) (Decision, error) {
	return Decision{}, nil
}

func (*shortBatchAuthorizer) BatchAuthorize(context.Context, []Request) ([]Decision, error) {
	return nil, nil
}
