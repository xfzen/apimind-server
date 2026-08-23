package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"apimind/internal/contract"
	ecpintegration "apimind/internal/ecp"
	mcpauth "github.com/modelcontextprotocol/go-sdk/auth"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const serviceCredentialExtraKey = "apimind_ecp_service_credential"

func enterpriseTokenVerifier() mcpauth.TokenVerifier {
	return func(_ context.Context, raw string, _ *http.Request) (*mcpauth.TokenInfo, error) {
		raw = strings.TrimSpace(raw)
		if raw == "" {
			return nil, mcpauth.ErrInvalidToken
		}
		return &mcpauth.TokenInfo{
			Scopes: []string{"apimind.enterprise"}, Expiration: time.Date(5000, 1, 1, 0, 0, 0, 0, time.UTC),
			Extra: map[string]any{serviceCredentialExtraKey: raw},
		}, nil
	}
}

type enterpriseRequestContextResolver struct {
	enterpriseID, instanceID string
	inventory                ecpintegration.Inventory
	credentials              ecpintegration.ServiceCredentialAuthorizer
	contracts                *contract.Service
}

func (r enterpriseRequestContextResolver) Resolve(ctx context.Context, req *mcpsdk.CallToolRequest) (contract.RequestContext, error) {
	if req == nil || req.Params == nil || req.Extra == nil || req.Extra.TokenInfo == nil || r.credentials == nil || r.contracts == nil || r.enterpriseID == "" || r.instanceID == "" {
		return contract.RequestContext{}, contract.PermissionDenied("enterprise authorization unavailable")
	}
	raw, ok := req.Extra.TokenInfo.Extra[serviceCredentialExtraKey].(string)
	if !ok || strings.TrimSpace(raw) == "" {
		return contract.RequestContext{}, contract.PermissionDenied("missing service credential")
	}
	mapping, ok := r.inventory.Resolve(ecpintegration.AuthorizationSurface{Kind: "mcp", Name: req.Params.Name, ReadOnly: isReadOnlyMCPTool(req.Params.Name)})
	if !ok || mapping.PublicReason != "" || mapping.ActorSource != "service_credential" {
		return contract.RequestContext{}, contract.PermissionDenied("mcp authorization surface unavailable")
	}
	principalID, preflight, err := r.credentials.AuthenticateServiceCredential(ctx, raw, ecpintegration.Request{
		EnterpriseID: r.enterpriseID, ApplicationInstanceID: r.instanceID, Action: "resource.search",
		ResourceType: "instance", ResourceID: r.instanceID, ResourceVersion: 1,
	})
	if err != nil || principalID == "" || !preflight.Allow {
		return contract.RequestContext{}, contract.PermissionDenied("service credential denied")
	}
	rc := contract.RequestContext{Actor: contract.Actor{UID: 0, Username: principalID, Source: contract.SourceAIAgent}}
	resource, err := r.resolveResource(ctx, rc, mapping, req.Params.Arguments)
	if err != nil {
		return contract.RequestContext{}, contract.PermissionDenied("resource not visible")
	}
	if mapping.Action == "resource.search" && resource.Type == "instance" && resource.ID == r.instanceID {
		return rc, nil
	}
	finalPrincipalID, decision, err := r.credentials.AuthenticateServiceCredential(ctx, raw, ecpintegration.Request{
		EnterpriseID: r.enterpriseID, ApplicationInstanceID: r.instanceID, Action: mapping.Action,
		ResourceType: resource.Type, ResourceID: resource.ID, ResourceVersion: resource.Version,
	})
	if err != nil || finalPrincipalID != principalID || !decision.Allow {
		return contract.RequestContext{}, contract.PermissionDenied("service credential denied")
	}
	return rc, nil
}

func (r enterpriseRequestContextResolver) resolveResource(ctx context.Context, rc contract.RequestContext, mapping ecpintegration.AuthorizationMapping, raw json.RawMessage) (ecpintegration.Resource, error) {
	var arguments map[string]any
	if len(raw) != 0 {
		if err := json.Unmarshal(raw, &arguments); err != nil {
			return ecpintegration.Resource{}, err
		}
	}
	value := func(key string) string {
		text, _ := arguments[key].(string)
		return strings.TrimSpace(text)
	}
	switch mapping.ResourceResolver {
	case "application_instance":
		return ecpintegration.Resource{Type: "instance", ID: r.instanceID, Version: 1}, nil
	case "mcp_workspace":
		workspace, err := resolveWorkspace(ctx, r.contracts, rc, value("workspace"))
		if err != nil {
			return ecpintegration.Resource{}, err
		}
		return ecpintegration.Resource{Type: "workspace", ID: strconv.FormatInt(workspace.ID, 10), Version: positiveVersion(workspace.UpdatedAt)}, nil
	case "mcp_workspace_project":
		projectName := value("project")
		if projectName == "" {
			workspace, err := resolveWorkspace(ctx, r.contracts, rc, value("workspace"))
			if err != nil {
				return ecpintegration.Resource{}, err
			}
			return ecpintegration.Resource{Type: "workspace", ID: strconv.FormatInt(workspace.ID, 10), Version: positiveVersion(workspace.UpdatedAt)}, nil
		}
		project, err := resolveProject(ctx, r.contracts, rc, value("workspace"), projectName)
		if err != nil {
			return ecpintegration.Resource{}, err
		}
		return ecpintegration.Resource{Type: "project", ID: strconv.FormatInt(project.Project.ID, 10), Version: positiveVersion(project.Project.UpdatedAt)}, nil
	case "mcp_bound_project":
		project, err := resolveProject(ctx, r.contracts, rc, value("workspace"), value("bound_project"))
		if err != nil {
			return ecpintegration.Resource{}, err
		}
		return ecpintegration.Resource{Type: "project", ID: strconv.FormatInt(project.Project.ID, 10), Version: positiveVersion(project.Project.UpdatedAt)}, nil
	default:
		return ecpintegration.Resource{}, errors.New("unsupported mcp resource resolver")
	}
}

func isReadOnlyMCPTool(name string) bool {
	return name != "get_doc_center" && (strings.HasPrefix(name, "list_") || strings.HasPrefix(name, "get_") || strings.HasPrefix(name, "search_"))
}

func positiveVersion(value int64) uint64 {
	if value <= 0 {
		return 1
	}
	return uint64(value)
}
