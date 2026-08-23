package apimind

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"apimind/api/internal/svc"
	ecpintegration "apimind/internal/ecp"

	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
)

type handlerProjectionStore struct {
	value ecpintegration.CompatibilityProjection
}

func (s *handlerProjectionStore) Apply(_ context.Context, value ecpintegration.CompatibilityProjection) (bool, error) {
	s.value = value
	return true, nil
}

func TestEnterpriseCompatibilityProjectionBindsOperationResourceAndAction(t *testing.T) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	security, err := ecpintegration.NewCallbackSecurity(ecpintegration.CallbackSecurityConfig{
		ClientID: "ecp-callback", ClientSecret: "secret", Audience: "instance-1", EnterpriseID: "enterprise-1",
		ApplicationID: "apimind", Issuer: "ecp",
	}, callbackKeyResolver{keyID: "key-1", publicKey: publicKey}, &callbackNonceStore{})
	if err != nil {
		t.Fatal(err)
	}
	store := &handlerProjectionStore{}
	serviceContext := &svc.ServiceContext{ECPCallbacks: security, ECPProjection: ecpintegration.NewProjectionService(store)}
	payload := []byte(`{"schema_version":"apimind.compatibility.members/v1","members":[{"uid":7,"username":"Ada","email":"ada@example.com","role":"editor"}]}`)
	digest := sha256.Sum256(payload)

	request := signedProjectionRequest(t, privateKey, payload, hex.EncodeToString(digest[:]), "operation-1", "operation-1", "nonce-1")
	response := httptest.NewRecorder()
	EnterpriseCompatibilityProjectionHandler(serviceContext).ServeHTTP(response, request)
	if response.Code != http.StatusOK || store.value.OperationID != "operation-1" || len(store.value.Members) != 1 || store.value.Members[0].Role != "dev" {
		t.Fatalf("status=%d body=%s projection=%+v", response.Code, response.Body.String(), store.value)
	}

	mismatch := signedProjectionRequest(t, privateKey, payload, hex.EncodeToString(digest[:]), "signed-operation", "request-operation", "nonce-2")
	mismatchResponse := httptest.NewRecorder()
	EnterpriseCompatibilityProjectionHandler(serviceContext).ServeHTTP(mismatchResponse, mismatch)
	if mismatchResponse.Code != http.StatusForbidden || !bytes.Contains(mismatchResponse.Body.Bytes(), []byte("projection_rejected")) {
		t.Fatalf("status=%d body=%s", mismatchResponse.Code, mismatchResponse.Body.String())
	}
}

func signedProjectionRequest(t *testing.T, privateKey ed25519.PrivateKey, payload []byte, payloadHash, signedOperationID, requestOperationID, nonce string) *http.Request {
	t.Helper()
	now := time.Now().UTC()
	signed, err := connectorv1.SignDelegation(privateKey, connectorv1.Delegation{
		Issuer: "ecp", Audience: "instance-1", Subject: "principal-1", EnterpriseID: "enterprise-1", ApplicationID: "apimind",
		InstanceID: "instance-1", ResourceType: "project", ResourceID: "20", ActorPrincipalID: "principal-1",
		RequestedAction: "project.member.manage", Actions: []string{"project.member.manage"}, Purpose: connectorv1.DelegationPurposeProduct,
		OperationID: signedOperationID, Nonce: nonce, IssuedAt: now, ExpiresAt: now.Add(30 * time.Second),
		IdentityFreshnessDeadline: now.Add(time.Minute), KeyID: "key-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]any{
		"delegation": signed, "operation_id": requestOperationID, "resource_type": "project", "resource_id": "20",
		"payload_hash": payloadHash, "payload": base64.StdEncoding.EncodeToString(payload),
	})
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/enterprise/connector/v1/projections/members", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-ECP-Outbound-Client-ID", "ecp-callback")
	request.Header.Set("X-ECP-Audience", "instance-1")
	request.Header.Set("Authorization", "Bearer secret")
	return request
}
