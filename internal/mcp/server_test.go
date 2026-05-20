package mcp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"apimind/internal/contract"
	"apimind/internal/domain"
	mcpsdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/oauth2"
)

func TestHandlerExposesContractTools(t *testing.T) {
	raw := "secret"
	httpServer := httptest.NewServer(Handler(Config{}, contract.NewService(contract.Deps{}), fakeTokenStore{tok: &domain.ContractToken{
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
		"list_spaces":       {},
		"get_space":         {},
		"search_spaces":     {},
		"list_projects":     {},
		"get_project":       {},
		"search_projects":   {},
		"list_groups":       {},
		"get_group":         {},
		"create_group":      {},
		"update_group":      {},
		"upsert_group":      {},
		"list_interfaces":   {},
		"get_interface":     {},
		"search_interfaces": {},
		"create_interface":  {},
		"update_interface":  {},
		"upsert_interface":  {},
	}
	for _, tool := range got.Tools {
		delete(want, tool.Name)
	}
	if len(want) > 0 {
		t.Fatalf("missing tools: %#v", want)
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
