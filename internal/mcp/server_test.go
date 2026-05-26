package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"apimind/internal/contract"
	"apimind/internal/domain"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/oauth2"
)

func TestHandlerExposesContractTools(t *testing.T) {
	raw := "secret"
	httpServer := httptest.NewServer(Handler(Config{AuthEnabled: true}, contract.NewService(contract.Deps{}), fakeTokenStore{tok: &domain.ContractToken{
		Name:       "codex-token",
		TokenHash:  domain.HashContractToken(raw),
		ActorUID:   7,
		ActorName:  "codex",
		Source:     "codex",
		ProjectIDs: []int64{101},
		Enabled:    true,
	}}))
	defer httpServer.Close()

	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test-client", Version: "0.1.0"}, nil)
	session, err := client.Connect(context.Background(), &mcpsdk.StreamableClientTransport{
		Endpoint:     httpServer.URL,
		OAuthHandler: staticOAuthHandler{token: raw},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	got, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]struct{}{
		"ping":              {},
		"list_workspaces":   {},
		"get_workspace":     {},
		"list_projects":     {},
		"get_project":       {},
		"list_cats":         {},
		"get_cat":           {},
		"upsert_cat":        {},
		"update_cat":        {},
		"list_interfaces":   {},
		"get_interface":     {},
		"search_interfaces": {},
		"upsert_interface":  {},
	}
	for _, tool := range got.Tools {
		delete(want, tool.Name)
	}
	if len(want) > 0 {
		t.Fatalf("missing tools: %#v", want)
	}
}

func TestHandlerAllowsNoTokenByDefault(t *testing.T) {
	httpServer := httptest.NewServer(Handler(Config{}, contract.NewService(contract.Deps{}), nil))
	defer httpServer.Close()

	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test-client", Version: "0.1.0"}, nil)
	session, err := client.Connect(context.Background(), &mcpsdk.StreamableClientTransport{
		Endpoint: httpServer.URL,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	if _, err := session.ListTools(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
}

func TestHandlerRequiresTokenWhenAuthEnabled(t *testing.T) {
	httpServer := httptest.NewServer(Handler(Config{AuthEnabled: true}, contract.NewService(contract.Deps{}), nil))
	defer httpServer.Close()

	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test-client", Version: "0.1.0"}, nil)
	_, err := client.Connect(context.Background(), &mcpsdk.StreamableClientTransport{
		Endpoint: httpServer.URL,
	}, nil)
	if err == nil {
		t.Fatal("Connect() error = nil, want missing bearer token error")
	}
}

func TestHandlerExposesNameOnlyToolSchemas(t *testing.T) {
	raw := "secret"
	httpServer := httptest.NewServer(Handler(Config{AuthEnabled: true}, contract.NewService(contract.Deps{}), fakeTokenStore{tok: &domain.ContractToken{
		Name:       "codex-token",
		TokenHash:  domain.HashContractToken(raw),
		ActorUID:   7,
		ActorName:  "codex",
		Source:     "codex",
		ProjectIDs: []int64{101},
		Enabled:    true,
	}}))
	defer httpServer.Close()

	client := mcpsdk.NewClient(&mcpsdk.Implementation{Name: "test-client", Version: "0.1.0"}, nil)
	session, err := client.Connect(context.Background(), &mcpsdk.StreamableClientTransport{
		Endpoint:     httpServer.URL,
		OAuthHandler: staticOAuthHandler{token: raw},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()

	got, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range got.Tools {
		data, err := json.Marshal(tool.InputSchema)
		if err != nil {
			t.Fatal(err)
		}
		schema := string(data)
		for _, forbidden := range []string{"space_id", "project_id", "group_id", `"id"`} {
			if strings.Contains(schema, forbidden) {
				t.Fatalf("%s schema exposes id field %s: %s", tool.Name, forbidden, schema)
			}
		}
	}
}

type staticOAuthHandler struct {
	token string
}

func (h staticOAuthHandler) TokenSource(ctx context.Context) (oauth2.TokenSource, error) {
	return oauth2.StaticTokenSource(&oauth2.Token{AccessToken: h.token}), nil
}

func (h staticOAuthHandler) Authorize(ctx context.Context, req *http.Request, resp *http.Response) error {
	return nil
}
