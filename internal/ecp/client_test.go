package ecp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
)

func TestConnectorClientUsesSDKAndMachineCredential(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/api/v1/access/authorize" {
			t.Fatalf("path = %s", request.URL.Path)
		}
		if request.Header.Get("X-ECP-Connector-ID") != "connector-1" || request.Header.Get("Authorization") != "Bearer secret" {
			t.Fatal("machine credential missing")
		}
		writer.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(writer).Encode(connectorv1.AuthorizationDecision{Allow: true, Reason: "allowed", PolicyVersion: 3})
	}))
	defer server.Close()

	client, err := NewConnectorClient(ClientConfig{
		BaseURL:         server.URL,
		ConnectorID:     "connector-1",
		ConnectorSecret: "secret",
		EnterpriseID:    "enterprise-1",
		InstanceID:      "apimind-1",
	}, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	decision, err := client.Authorize(context.Background(), Request{PrincipalID: "principal-1", Action: "project.read", ResourceID: "1", ResourceVersion: 2})
	if err != nil {
		t.Fatal(err)
	}
	if !decision.Allow || decision.PolicyVersion != 3 {
		t.Fatalf("decision = %+v", decision)
	}
}
