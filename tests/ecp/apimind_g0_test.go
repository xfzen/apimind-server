package ecp_test

import (
	"testing"

	"apimind/internal/ecp"
)

func TestDocumentAuthorizationIsConsistentAcrossHTTPAndMCP(t *testing.T) {
	inventory := ecp.AuthorizationInventory()
	cases := []struct {
		name         string
		surface      ecp.AuthorizationSurface
		wantAction   string
		wantActor    string
		wantResource string
	}{
		{
			name:         "web HTTP read",
			surface:      ecp.AuthorizationSurface{Kind: "http", Method: "GET", Path: "/api/docs/get"},
			wantAction:   "document.read",
			wantActor:    "product_session",
			wantResource: "project",
		},
		{
			name:         "web HTTP write",
			surface:      ecp.AuthorizationSurface{Kind: "http", Method: "POST", Path: "/api/docs/upsert"},
			wantAction:   "document.write",
			wantActor:    "product_session",
			wantResource: "project",
		},
		{
			name:         "MCP read",
			surface:      ecp.AuthorizationSurface{Kind: "mcp", Name: "get_doc", ReadOnly: true},
			wantAction:   "document.read",
			wantActor:    "service_credential",
			wantResource: "workspace",
		},
		{
			name:         "MCP write",
			surface:      ecp.AuthorizationSurface{Kind: "mcp", Name: "upsert_doc", ReadOnly: false},
			wantAction:   "document.write",
			wantActor:    "service_credential",
			wantResource: "project",
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			mapping, ok := inventory.Resolve(tt.surface)
			if !ok {
				t.Fatalf("surface has no authorization mapping: %+v", tt.surface)
			}
			if mapping.Action != tt.wantAction {
				t.Fatalf("action = %q, want %q", mapping.Action, tt.wantAction)
			}
			if mapping.ActorSource != tt.wantActor {
				t.Fatalf("actor source = %q, want %q", mapping.ActorSource, tt.wantActor)
			}
			if mapping.ResourceType != tt.wantResource {
				t.Fatalf("resource type = %q, want %q", mapping.ResourceType, tt.wantResource)
			}
		})
	}
}
