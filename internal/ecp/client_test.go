package ecp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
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
		var body connectorv1.AuthorizationRequest
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.ResourceType != "project" || body.ResourceID != "1" {
			t.Fatalf("body=%+v", body)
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
	decision, err := client.Authorize(context.Background(), Request{PrincipalID: "principal-1", Action: "project.read", ResourceType: "project", ResourceID: "1", ResourceVersion: 2})
	if err != nil {
		t.Fatal(err)
	}
	if !decision.Allow || decision.PolicyVersion != 3 {
		t.Fatalf("decision = %+v", decision)
	}
}

func TestConnectorClientRewritesOnlyPublicIssuerRequestsToBackchannel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/internal/api/v1/access/authorize" {
			t.Fatalf("path = %s", request.URL.Path)
		}
		_ = json.NewEncoder(writer).Encode(connectorv1.AuthorizationDecision{Allow: true})
	}))
	defer server.Close()

	backchannelHost := strings.TrimPrefix(server.URL, "http://")
	client, err := NewConnectorClient(ClientConfig{
		BaseURL:              "http://127.0.0.1:18890",
		BackchannelBaseURL:   server.URL + "/internal",
		AllowedInsecureHosts: []string{strings.Split(backchannelHost, ":")[0]},
		LocalMode:            true,
		ConnectorID:          "connector-1",
		ConnectorSecret:      "secret",
		EnterpriseID:         "enterprise-1",
		ApplicationID:        "apimind",
		InstanceID:           "instance-a",
	}, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Authorize(context.Background(), Request{PrincipalID: "principal-1", Action: "project.read", ResourceType: "project", ResourceID: "1"}); err != nil {
		t.Fatal(err)
	}
}

func TestConnectorClientRejectsUnallowlistedHTTPBackchannel(t *testing.T) {
	_, err := NewConnectorClient(ClientConfig{
		BaseURL: "http://127.0.0.1:18890", BackchannelBaseURL: "http://ecp-api:18890", LocalMode: true,
		ConnectorID: "connector-1", ConnectorSecret: "secret", EnterpriseID: "enterprise-1", InstanceID: "instance-a",
	}, http.DefaultClient)
	if err == nil {
		t.Fatal("expected insecure backchannel rejection")
	}
}

func TestConnectorClientAuthenticatesServiceCredentialThroughECP(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/api/v1/connector/service-credentials/authenticate" {
			t.Fatalf("path=%s", request.URL.Path)
		}
		if request.Header.Get("X-ECP-Connector-ID") != "connector-1" || request.Header.Get("Authorization") != "Bearer secret" {
			t.Fatal("connector credential missing")
		}
		var body connectorv1.ServiceCredentialAuthorizationRequest
		if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.Credential != "cred-1.secret" || body.ResourceType != "project" || body.ResourceID != "1" || body.Action != "project.read" || body.ResourceVersion != 2 {
			t.Fatalf("body=%+v", body)
		}
		_ = json.NewEncoder(writer).Encode(connectorv1.ServiceCredentialAuthorization{PrincipalID: "cred-1", Decision: connectorv1.AuthorizationDecision{Allow: true, Reason: "allowed", PolicyVersion: 3, AuthorizedResourceVersion: 2}})
	}))
	defer server.Close()
	client, err := NewConnectorClient(ClientConfig{BaseURL: server.URL, ConnectorID: "connector-1", ConnectorSecret: "secret", EnterpriseID: "enterprise-1", ApplicationID: "apimind", InstanceID: "instance-a"}, server.Client())
	if err != nil {
		t.Fatal(err)
	}
	principalID, decision, err := client.AuthenticateServiceCredential(context.Background(), "cred-1.secret", Request{ResourceType: "project", ResourceID: "1", ResourceVersion: 2, Action: "project.read"})
	if err != nil {
		t.Fatal(err)
	}
	if principalID != "cred-1" || !decision.Allow || decision.PolicyVersion != 3 || decision.AuthorizedResourceVersion != 2 {
		t.Fatalf("principal=%q decision=%+v", principalID, decision)
	}
}
