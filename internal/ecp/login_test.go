package ecp

import (
	"context"
	"testing"
	"time"

	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
)

type loginClientFixture struct {
	now           time.Time
	completeCalls int
	revokedToken  string
}

func (c *loginClientFixture) BeginProductLogin(context.Context, string) (connectorv1.ProductLoginStart, error) {
	return connectorv1.ProductLoginStart{TransactionID: "tx-1", State: "state", PKCEVerifier: "verifier", Nonce: "nonce", AuthorizationURL: "https://id.example.com/auth", ExpiresAt: c.now.Add(time.Minute)}, nil
}
func (c *loginClientFixture) CompleteProductLogin(_ context.Context, input connectorv1.ProductLoginCompleteRequest) (connectorv1.ProductLoginComplete, error) {
	c.completeCalls++
	if input.TransactionID != "tx-1" || input.State != "state" || input.PKCEVerifier != "verifier" || input.Nonce != "nonce" || input.Code != "code" {
		return connectorv1.ProductLoginComplete{}, ErrLoginTransactionInvalid
	}
	return connectorv1.ProductLoginComplete{ExchangeCode: "exchange", ExpiresAt: c.now.Add(time.Minute)}, nil
}
func (c *loginClientFixture) ExchangeProductLogin(context.Context, string) (connectorv1.ProductLoginExchange, error) {
	return connectorv1.ProductLoginExchange{SessionToken: "session", CSRFToken: "csrf", ExpiresAt: c.now.Add(time.Hour)}, nil
}
func (c *loginClientFixture) RevokeProductSession(_ context.Context, token string) error {
	c.revokedToken = token
	return nil
}

type loginStoreFixture struct{ values map[string]LoginTransaction }

func (s *loginStoreFixture) Create(_ context.Context, value LoginTransaction) error {
	if s.values == nil {
		s.values = make(map[string]LoginTransaction)
	}
	s.values[value.Handle] = value
	return nil
}
func (s *loginStoreFixture) Consume(_ context.Context, handle string, now time.Time) (LoginTransaction, bool, error) {
	value, found := s.values[handle]
	if !found || !now.Before(value.ExpiresAt) {
		return LoginTransaction{}, false, nil
	}
	delete(s.values, handle)
	return value, true, nil
}

func TestLoginFlowConsumesStateBeforeProductSessionExchange(t *testing.T) {
	now := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	client, store := &loginClientFixture{now: now}, &loginStoreFixture{}
	flow := NewLoginFlow(client, store)
	flow.now = func() time.Time { return now }
	transaction, err := flow.Begin(context.Background(), "https://product.example.com/api/enterprise/auth/callback")
	if err != nil {
		t.Fatal(err)
	}
	session, err := flow.Complete(context.Background(), transaction.Handle, "state", "code")
	if err != nil || session.SessionToken != "session" {
		t.Fatalf("session=%+v err=%v", session, err)
	}
	if _, err := flow.Complete(context.Background(), transaction.Handle, "state", "code"); err != ErrLoginTransactionInvalid {
		t.Fatalf("replay error = %v", err)
	}
}

func TestLoginFlowRejectsStateMismatchWithoutCallingECPComplete(t *testing.T) {
	now := time.Date(2026, 8, 24, 0, 0, 0, 0, time.UTC)
	client, store := &loginClientFixture{now: now}, &loginStoreFixture{}
	flow := NewLoginFlow(client, store)
	flow.now = func() time.Time { return now }
	transaction, err := flow.Begin(context.Background(), "https://product.example.com/api/enterprise/auth/callback")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := flow.Complete(context.Background(), transaction.Handle, "wrong", "code"); err != ErrLoginTransactionInvalid {
		t.Fatalf("error = %v", err)
	}
	if client.completeCalls != 0 {
		t.Fatalf("ECP complete calls = %d", client.completeCalls)
	}
}
