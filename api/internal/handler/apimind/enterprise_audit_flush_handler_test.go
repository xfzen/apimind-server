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
	"apimind/config"
	ecpintegration "apimind/internal/ecp"

	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
)

type handlerAuditDeliveryStore struct {
	values []ecpintegration.AuditRecord
	sent   []string
}

func (s *handlerAuditDeliveryStore) Pending(context.Context, int, time.Time) ([]ecpintegration.AuditRecord, error) {
	values := s.values
	s.values = nil
	return values, nil
}

func (s *handlerAuditDeliveryStore) MarkSent(_ context.Context, values []string, _ time.Time) error {
	s.sent = append(s.sent, values...)
	return nil
}

func (*handlerAuditDeliveryStore) MarkRetry(context.Context, string, int, time.Time) error {
	return nil
}

type handlerAuditClient struct{ events []connectorv1.AuditEvent }

func (c *handlerAuditClient) IngestAuditEvents(_ context.Context, values []connectorv1.AuditEvent) error {
	c.events = append(c.events, values...)
	return nil
}

func TestEnterpriseAuditFlushRequiresBoundDelegationAndDrainsOutbox(t *testing.T) {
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
	store := &handlerAuditDeliveryStore{values: []ecpintegration.AuditRecord{{OperationID: "audit-1", Action: "legacy_auth.use", ResourceType: "principal", ResourceID: "principal-1", Outcome: "allowed"}}}
	client := &handlerAuditClient{}
	serviceContext := &svc.ServiceContext{
		Config:             config.Config{Enterprise: config.EnterpriseConf{InstanceID: "instance-1"}},
		ECPCallbacks:       security,
		ECPAuditDispatcher: ecpintegration.NewAuditDispatcher(store, client),
	}

	request := signedAuditFlushRequest(t, privateKey, "audit.flush", "nonce-1")
	response := httptest.NewRecorder()
	EnterpriseAuditFlushHandler(serviceContext).ServeHTTP(response, request)
	if response.Code != http.StatusOK || len(client.events) != 1 || len(store.sent) != 1 || store.sent[0] != "audit-1" {
		t.Fatalf("status=%d body=%s events=%+v sent=%v", response.Code, response.Body.String(), client.events, store.sent)
	}

	denied := httptest.NewRecorder()
	EnterpriseAuditFlushHandler(serviceContext).ServeHTTP(denied, signedAuditFlushRequest(t, privateKey, "resource.search", "nonce-2"))
	if denied.Code != http.StatusForbidden {
		t.Fatalf("wrong action accepted: status=%d body=%s", denied.Code, denied.Body.String())
	}
}

func signedAuditFlushRequest(t *testing.T, privateKey ed25519.PrivateKey, action, nonce string) *http.Request {
	t.Helper()
	now := time.Now().UTC()
	signed, err := connectorv1.SignDelegation(privateKey, connectorv1.Delegation{
		Issuer: "ecp", Audience: "instance-1", Subject: "ecp-offboard", EnterpriseID: "enterprise-1", ApplicationID: "apimind",
		InstanceID: "instance-1", ResourceType: "instance", ResourceID: "instance-1", ActorPrincipalID: "ecp-offboard",
		RequestedAction: action, Actions: []string{action}, Purpose: connectorv1.DelegationPurposeProduct,
		OperationID: "offboard-1", Nonce: nonce, IssuedAt: now, ExpiresAt: now.Add(30 * time.Second),
		IdentityFreshnessDeadline: now.Add(time.Minute), KeyID: "key-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(map[string]any{"delegation": signed})
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/enterprise/connector/v1/audit/flush", bytes.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-ECP-Outbound-Client-ID", "ecp-callback")
	request.Header.Set("X-ECP-Audience", "instance-1")
	request.Header.Set("Authorization", "Bearer secret")
	return request
}
