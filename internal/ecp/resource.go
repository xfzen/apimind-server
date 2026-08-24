package ecp

import (
	"context"
	"fmt"
	"strconv"

	"apimind/internal/domain"

	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
)

type Resource = connectorv1.ResourceReference

type ResourceStore interface {
	Search(context.Context, string, string, int) ([]Resource, error)
	Resolve(context.Context, string, string) (Resource, error)
}

type DelegatedSearch struct {
	ActorPrincipalID string
	RequestedAction  string
	ResourceType     string
	Query            string
	Limit            int
}

type ResourceProvider struct {
	store      ResourceStore
	authorizer Authorizer
}

func NewResourceProvider(store ResourceStore, authorizer Authorizer) *ResourceProvider {
	return &ResourceProvider{store: store, authorizer: authorizer}
}

func (p *ResourceProvider) SearchResources(ctx context.Context, input DelegatedSearch) ([]Resource, error) {
	if p == nil || p.store == nil || p.authorizer == nil || input.ActorPrincipalID == "" || input.RequestedAction == "" || input.ResourceType == "" {
		return nil, fmt.Errorf("invalid delegated resource search")
	}
	resources, err := p.store.Search(ctx, input.ResourceType, input.Query, input.Limit)
	if err != nil {
		return nil, err
	}
	requests := make([]Request, 0, len(resources))
	decisionEnds := make([]int, len(resources))
	for index := range resources {
		lineage, err := p.resolveAncestry(ctx, resources[index])
		if err != nil {
			return nil, err
		}
		for _, resource := range lineage {
			requests = append(requests, Request{
				PrincipalID:     input.ActorPrincipalID,
				Action:          input.RequestedAction,
				ResourceType:    resource.Type,
				ResourceID:      resource.ID,
				ResourceVersion: resource.Version,
			})
		}
		decisionEnds[index] = len(requests)
	}
	decisions, err := p.authorizer.BatchAuthorize(ctx, requests)
	if err != nil {
		return nil, err
	}
	if len(decisions) != len(requests) {
		return nil, fmt.Errorf("authorization decision count %d does not match request count %d", len(decisions), len(requests))
	}
	visible := make([]Resource, 0, len(resources))
	decisionStart := 0
	for index := range resources {
		allowed := false
		for _, decision := range decisions[decisionStart:decisionEnds[index]] {
			if decision.Allow {
				allowed = true
				break
			}
		}
		if allowed {
			visible = append(visible, resources[index])
		}
		decisionStart = decisionEnds[index]
	}
	return visible, nil
}

func (p *ResourceProvider) ResolveResource(ctx context.Context, actorPrincipalID, requestedAction, resourceType, resourceID string) (Resource, error) {
	resource, err := p.store.Resolve(ctx, resourceType, resourceID)
	if err != nil {
		return Resource{}, err
	}
	decision, err := p.authorizer.Authorize(ctx, Request{PrincipalID: actorPrincipalID, Action: requestedAction, ResourceType: resource.Type, ResourceID: resource.ID, ResourceVersion: resource.Version})
	if err != nil {
		return Resource{}, err
	}
	if !decision.Allow {
		return Resource{}, ErrResourceNotFound
	}
	return resource, nil
}

func (p *ResourceProvider) GetResourceAncestry(ctx context.Context, actorPrincipalID, requestedAction, resourceType, resourceID string) ([]Resource, error) {
	resource, err := p.ResolveResource(ctx, actorPrincipalID, requestedAction, resourceType, resourceID)
	if err != nil {
		return nil, err
	}
	return p.resolveAncestry(ctx, resource)
}

func (p *ResourceProvider) resolveAncestry(ctx context.Context, resource Resource) ([]Resource, error) {
	values := []Resource{resource}
	seen := map[string]struct{}{resource.Type + "\x00" + resource.ID: {}}
	for parent := resource.Parent; parent != nil; parent = values[len(values)-1].Parent {
		key := parent.Type + "\x00" + parent.ID
		if _, found := seen[key]; found || len(values) >= 16 {
			return nil, fmt.Errorf("invalid resource ancestry")
		}
		seen[key] = struct{}{}
		value, err := p.store.Resolve(ctx, parent.Type, parent.ID)
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, nil
}

type ProjectReader interface {
	Search(context.Context, string, int64) ([]domain.Project, error)
	Get(context.Context, int64) (*domain.Project, error)
}

type GroupReader interface {
	Search(context.Context, string, int64) ([]domain.Group, error)
	Get(context.Context, int64) (*domain.Group, error)
}

type MongoResourceStore struct {
	projects ProjectReader
	groups   GroupReader
}

func NewMongoResourceStore(projects ProjectReader, groups GroupReader) *MongoResourceStore {
	return &MongoResourceStore{projects: projects, groups: groups}
}

func (s *MongoResourceStore) Search(ctx context.Context, resourceType, query string, limit int) ([]Resource, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	switch resourceType {
	case "workspace":
		values, err := s.groups.Search(ctx, query, int64(limit))
		if err != nil {
			return nil, err
		}
		resources := make([]Resource, len(values))
		for index := range values {
			resources[index] = workspaceResource(values[index])
		}
		return resources, nil
	case "project":
		values, err := s.projects.Search(ctx, query, int64(limit))
		if err != nil {
			return nil, err
		}
		resources := make([]Resource, len(values))
		for index := range values {
			resources[index] = projectResource(values[index])
		}
		return resources, nil
	default:
		return nil, fmt.Errorf("unsupported resource type %q", resourceType)
	}
}

func (s *MongoResourceStore) Resolve(ctx context.Context, resourceType, resourceID string) (Resource, error) {
	id, err := strconv.ParseInt(resourceID, 10, 64)
	if err != nil || id <= 0 {
		return Resource{}, ErrResourceNotFound
	}
	switch resourceType {
	case "workspace":
		value, err := s.groups.Get(ctx, id)
		if err != nil {
			return Resource{}, err
		}
		if value == nil {
			return Resource{}, ErrResourceNotFound
		}
		return workspaceResource(*value), nil
	case "project":
		value, err := s.projects.Get(ctx, id)
		if err != nil {
			return Resource{}, err
		}
		if value == nil {
			return Resource{}, ErrResourceNotFound
		}
		return projectResource(*value), nil
	default:
		return Resource{}, ErrResourceNotFound
	}
}

func workspaceResource(value domain.Group) Resource {
	return Resource{Type: "workspace", ID: strconv.FormatInt(value.ID, 10), Version: resourceVersion(value.AddTime, value.UpTime), DisplayName: value.Name}
}

func projectResource(value domain.Project) Resource {
	parent := Resource{Type: "workspace", ID: strconv.FormatInt(value.GroupID, 10)}
	return Resource{Type: "project", ID: strconv.FormatInt(value.ID, 10), Version: resourceVersion(value.AddTime, value.UpTime), DisplayName: value.Name, Parent: &parent}
}

func resourceVersion(addTime, upTime int64) uint64 {
	if upTime > addTime && upTime > 0 {
		return uint64(upTime)
	}
	if addTime > 0 {
		return uint64(addTime)
	}
	return 1
}
