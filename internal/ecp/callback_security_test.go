package ecp

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"net/http"
	"testing"
	"time"

	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
)

type callbackNonceStoreFixture struct{ consumed map[string]struct{} }

type callbackKeyResolverFixture struct {
	keyID     string
	publicKey ed25519.PublicKey
}

func (r callbackKeyResolverFixture) ResolveDelegationKey(_ context.Context, keyID string, _ time.Time) (ed25519.PublicKey, error) {
	if keyID != r.keyID {
		return nil, ErrDelegationKeyUnavailable
	}
	return r.publicKey, nil
}

func (s *callbackNonceStoreFixture) Consume(_ context.Context, key string, _ time.Time) (bool, error) {
	if s.consumed == nil {
		s.consumed = make(map[string]struct{})
	}
	if _, found := s.consumed[key]; found {
		return false, nil
	}
	s.consumed[key] = struct{}{}
	return true, nil
}

func TestCallbackSecurityRequiresSeparateMachineCredentialAndRejectsReplay(t *testing.T) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 24, 4, 0, 0, 0, time.UTC)
	security, err := NewCallbackSecurity(CallbackSecurityConfig{
		ClientID: "ecp-callback", ClientSecret: "callback-secret", Audience: "instance-1",
		EnterpriseID: "enterprise-1", ApplicationID: "apimind", Issuer: "ecp",
	}, callbackKeyResolverFixture{keyID: "key-1", publicKey: publicKey}, &callbackNonceStoreFixture{})
	if err != nil {
		t.Fatal(err)
	}
	security.now = func() time.Time { return now }
	signed, err := connectorv1.SignDelegation(privateKey, connectorv1.Delegation{
		Issuer: "ecp", Audience: "instance-1", Subject: "principal-1", EnterpriseID: "enterprise-1",
		ApplicationID: "apimind", InstanceID: "instance-1", ActorPrincipalID: "principal-1",
		RequestedAction: "project.member.manage", Actions: []string{"project.member.manage"},
		Purpose: connectorv1.DelegationPurposeProduct, OperationID: "operation-1", Nonce: "nonce-1",
		IssuedAt: now, ExpiresAt: now.Add(30 * time.Second), IdentityFreshnessDeadline: now.Add(time.Minute), KeyID: "key-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	headers := make(http.Header)
	headers.Set("X-ECP-Outbound-Client-ID", "ecp-callback")
	headers.Set("X-ECP-Audience", "instance-1")
	headers.Set("Authorization", "Bearer callback-secret")

	delegation, err := security.Verify(context.Background(), headers, signed)
	if err != nil || delegation.ActorPrincipalID != "principal-1" {
		t.Fatalf("delegation=%+v err=%v", delegation, err)
	}
	if _, err := security.Verify(context.Background(), headers, signed); err != ErrDelegationReplay {
		t.Fatalf("replay error = %v", err)
	}
	headers.Set("Authorization", "Bearer product-to-ecp-secret")
	if _, err := security.Verify(context.Background(), headers, signed); err != ErrCallbackCredential {
		t.Fatalf("credential error = %v", err)
	}
}

func TestCallbackSecurityRejectsCrossInstanceDelegation(t *testing.T) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	security, err := NewCallbackSecurity(CallbackSecurityConfig{
		ClientID: "callback", ClientSecret: "secret", Audience: "instance-1", EnterpriseID: "enterprise-1",
		ApplicationID: "apimind", Issuer: "ecp",
	}, callbackKeyResolverFixture{keyID: "key-1", publicKey: publicKey}, &callbackNonceStoreFixture{})
	if err != nil {
		t.Fatal(err)
	}
	security.now = func() time.Time { return now }
	signed, err := connectorv1.SignDelegation(privateKey, connectorv1.Delegation{
		Issuer: "ecp", Audience: "instance-2", Subject: "principal-1", EnterpriseID: "enterprise-1",
		ApplicationID: "apimind", InstanceID: "instance-2", ActorPrincipalID: "principal-1",
		RequestedAction: "project.read", Actions: []string{"project.read"}, Purpose: connectorv1.DelegationPurposeProduct,
		OperationID: "operation-2", Nonce: "nonce-2", IssuedAt: now, ExpiresAt: now.Add(30 * time.Second),
		IdentityFreshnessDeadline: now.Add(time.Minute), KeyID: "key-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	headers := http.Header{"X-Ecp-Outbound-Client-Id": []string{"callback"}, "X-Ecp-Audience": []string{"instance-1"}, "Authorization": []string{"Bearer secret"}}
	if _, err := security.Verify(context.Background(), headers, signed); err == nil {
		t.Fatal("expected cross-instance delegation rejection")
	}
}
