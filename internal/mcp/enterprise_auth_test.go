package mcp

import (
	"context"
	"encoding/json"
	"testing"

	"apimind/internal/contract"
	"apimind/internal/domain"
	ecpintegration "apimind/internal/ecp"
	mcpauth "github.com/modelcontextprotocol/go-sdk/auth"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type enterpriseCredentialFixture struct {
	requests []ecpintegration.Request
	denyAt   int
}

func (f *enterpriseCredentialFixture) AuthenticateServiceCredential(_ context.Context, credential string, request ecpintegration.Request) (string, ecpintegration.Decision, error) {
	if credential != "cred-1.secret" {
		return "", ecpintegration.Decision{}, nil
	}
	f.requests = append(f.requests, request)
	if f.denyAt == len(f.requests) {
		return "cred-1", ecpintegration.Decision{Reason: "policy_denied"}, nil
	}
	return "cred-1", ecpintegration.Decision{Allow: true, Reason: "allowed", PolicyVersion: 3}, nil
}

type enterpriseGroupStoreFixture struct{ reads int }

func (s *enterpriseGroupStoreFixture) Get(context.Context, int64) (*domain.Group, error) {
	s.reads++
	return nil, nil
}
func (s *enterpriseGroupStoreFixture) ListPublic(context.Context) ([]domain.Group, error) {
	s.reads++
	return []domain.Group{{ID: 2, Name: "Workspace", UpTime: 11}}, nil
}
func (s *enterpriseGroupStoreFixture) Search(context.Context, string, int64) ([]domain.Group, error) {
	s.reads++
	return []domain.Group{{ID: 2, Name: "Workspace", UpTime: 11}}, nil
}

type enterpriseProjectStoreFixture struct{ reads int }

func (s *enterpriseProjectStoreFixture) Get(context.Context, int64) (*domain.Project, error) {
	s.reads++
	return nil, nil
}
func (s *enterpriseProjectStoreFixture) ListByGroupWithPaging(context.Context, int64, int64, int64) ([]domain.Project, error) {
	s.reads++
	return []domain.Project{{ID: 7, GroupID: 2, Name: "Project", UpTime: 13}}, nil
}
func (s *enterpriseProjectStoreFixture) Search(context.Context, string, int64) ([]domain.Project, error) {
	s.reads++
	return nil, nil
}

func enterpriseToolRequest(name string, arguments map[string]any) *mcpsdk.CallToolRequest {
	payload, _ := json.Marshal(arguments)
	return &mcpsdk.CallToolRequest{
		Params: &mcpsdk.CallToolParamsRaw{Name: name, Arguments: payload},
		Extra:  &mcpsdk.RequestExtra{TokenInfo: &mcpauth.TokenInfo{Extra: map[string]any{serviceCredentialExtraKey: "cred-1.secret"}}},
	}
}

func TestEnterpriseMCPAuthorizesInstanceBeforeResolvingProjectThenAuthorizesProject(t *testing.T) {
	groups := &enterpriseGroupStoreFixture{}
	projects := &enterpriseProjectStoreFixture{}
	credentials := &enterpriseCredentialFixture{}
	resolver := enterpriseRequestContextResolver{
		enterpriseID: "enterprise-1", instanceID: "instance-1", inventory: ecpintegration.AuthorizationInventory(), credentials: credentials,
		contracts: contract.NewService(contract.Deps{Groups: groups, Projects: projects}),
	}
	rc, err := resolver.Resolve(context.Background(), enterpriseToolRequest("get_project", map[string]any{"workspace": "Workspace", "project": "Project"}))
	if err != nil {
		t.Fatal(err)
	}
	if rc.Actor.Username != "cred-1" || rc.Actor.Source != contract.SourceAIAgent {
		t.Fatalf("request context=%+v", rc)
	}
	if len(credentials.requests) != 2 {
		t.Fatalf("authorization requests=%+v", credentials.requests)
	}
	preflight, decision := credentials.requests[0], credentials.requests[1]
	if preflight.Action != "resource.search" || preflight.ResourceType != "instance" || preflight.ResourceID != "instance-1" {
		t.Fatalf("preflight=%+v", preflight)
	}
	if decision.Action != "project.read" || decision.ResourceType != "project" || decision.ResourceID != "7" || decision.ResourceVersion != 13 {
		t.Fatalf("decision=%+v", decision)
	}
	if groups.reads == 0 || projects.reads == 0 {
		t.Fatalf("resource lookup missing groups=%d projects=%d", groups.reads, projects.reads)
	}
}

func TestEnterpriseMCPPreflightDenialPreventsProductRepositoryReads(t *testing.T) {
	groups := &enterpriseGroupStoreFixture{}
	projects := &enterpriseProjectStoreFixture{}
	credentials := &enterpriseCredentialFixture{denyAt: 1}
	resolver := enterpriseRequestContextResolver{
		enterpriseID: "enterprise-1", instanceID: "instance-1", inventory: ecpintegration.AuthorizationInventory(), credentials: credentials,
		contracts: contract.NewService(contract.Deps{Groups: groups, Projects: projects}),
	}
	_, err := resolver.Resolve(context.Background(), enterpriseToolRequest("get_project", map[string]any{"workspace": "Workspace", "project": "Project"}))
	if err == nil || !contract.IsPermissionDenied(err) {
		t.Fatalf("err=%v", err)
	}
	if groups.reads != 0 || projects.reads != 0 {
		t.Fatalf("repository read before preflight groups=%d projects=%d", groups.reads, projects.reads)
	}
}
