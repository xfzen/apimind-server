package apimind

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"apimind/api/internal/svc"
	ecpintegration "apimind/internal/ecp"

	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
)

type callbackResourceStore struct{ resources []ecpintegration.Resource }

func (s callbackResourceStore) Search(_ context.Context, resourceType, _ string, _ int) ([]ecpintegration.Resource, error) {
	var values []ecpintegration.Resource
	for _, value := range s.resources {
		if value.Type == resourceType {
			values = append(values, value)
		}
	}
	return values, nil
}
func (s callbackResourceStore) Resolve(_ context.Context, resourceType, resourceID string) (ecpintegration.Resource, error) {
	for _, value := range s.resources {
		if value.Type == resourceType && value.ID == resourceID {
			return value, nil
		}
	}
	return ecpintegration.Resource{}, ecpintegration.ErrResourceNotFound
}

type callbackAuthorizer struct{}

func (callbackAuthorizer) Authorize(_ context.Context, request ecpintegration.Request) (ecpintegration.Decision, error) {
	return ecpintegration.Decision{Allow: request.ResourceID == "visible"}, nil
}
func (callbackAuthorizer) BatchAuthorize(_ context.Context, requests []ecpintegration.Request) ([]ecpintegration.Decision, error) {
	values := make([]ecpintegration.Decision, len(requests))
	for index := range requests {
		values[index].Allow = requests[index].ResourceID == "visible"
	}
	return values, nil
}

type callbackNonceStore struct{ values map[string]struct{} }

type callbackKeyResolver struct {
	keyID     string
	publicKey ed25519.PublicKey
}

func (r callbackKeyResolver) ResolveDelegationKey(_ context.Context, keyID string, _ time.Time) (ed25519.PublicKey, error) {
	if keyID != r.keyID {
		return nil, ecpintegration.ErrDelegationKeyUnavailable
	}
	return r.publicKey, nil
}

func (s *callbackNonceStore) Consume(_ context.Context, key string, _ time.Time) (bool, error) {
	if s.values == nil {
		s.values = make(map[string]struct{})
	}
	if _, found := s.values[key]; found {
		return false, nil
	}
	s.values[key] = struct{}{}
	return true, nil
}

func TestEnterpriseResourceSearchDoesNotLeakUnauthorizedResources(t *testing.T) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	security, err := ecpintegration.NewCallbackSecurity(ecpintegration.CallbackSecurityConfig{
		ClientID: "ecp-callback", ClientSecret: "secret", Audience: "instance-1", EnterpriseID: "enterprise-1",
		ApplicationID: "apimind", Issuer: "ecp",
	}, callbackKeyResolver{keyID: "key-1", publicKey: publicKey}, &callbackNonceStore{})
	if err != nil {
		t.Fatal(err)
	}
	provider := ecpintegration.NewResourceProvider(callbackResourceStore{resources: []ecpintegration.Resource{
		{Type: "project", ID: "visible", DisplayName: "Visible", Version: 2},
		{Type: "project", ID: "secret", DisplayName: "Secret", Version: 3},
	}}, callbackAuthorizer{})
	signed, err := connectorv1.SignDelegation(privateKey, connectorv1.Delegation{
		Issuer: "ecp", Audience: "instance-1", Subject: "principal-1", EnterpriseID: "enterprise-1", ApplicationID: "apimind",
		InstanceID: "instance-1", ActorPrincipalID: "principal-1", RequestedAction: "project.member.manage",
		Actions: []string{"project.member.manage"}, Purpose: connectorv1.DelegationPurposeProduct, OperationID: "operation-1",
		Nonce: "nonce-1", IssuedAt: now, ExpiresAt: now.Add(30 * time.Second), IdentityFreshnessDeadline: now.Add(time.Minute), KeyID: "key-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	body, _ := json.Marshal(map[string]any{"delegation": signed, "resource_type": "project", "query": "", "limit": 20})
	request := httptest.NewRequest(http.MethodPost, "/api/enterprise/connector/v1/resources/search", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-ECP-Outbound-Client-ID", "ecp-callback")
	request.Header.Set("X-ECP-Audience", "instance-1")
	request.Header.Set("Authorization", "Bearer secret")
	response := httptest.NewRecorder()

	EnterpriseResourceSearchHandler(&svc.ServiceContext{ECPCallbacks: security, ECPResources: provider}).ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	var result struct {
		Resources []struct{ ID, DisplayName string } `json:"resources"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Resources) != 1 || result.Resources[0].ID != "visible" || bytes.Contains(response.Body.Bytes(), []byte("Secret")) {
		t.Fatalf("response leaked unauthorized resource: %s", response.Body.String())
	}
}
