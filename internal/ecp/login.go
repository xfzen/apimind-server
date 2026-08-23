package ecp

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net/url"
	"time"

	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
)

var ErrLoginTransactionInvalid = errors.New("enterprise login transaction invalid")

type ProductLoginClient interface {
	BeginProductLogin(context.Context, string) (connectorv1.ProductLoginStart, error)
	CompleteProductLogin(context.Context, connectorv1.ProductLoginCompleteRequest) (connectorv1.ProductLoginComplete, error)
	ExchangeProductLogin(context.Context, string) (connectorv1.ProductLoginExchange, error)
	RevokeProductSession(context.Context, string) error
}

type LoginTransaction struct {
	Handle           string
	TransactionID    string
	State            string
	PKCEVerifier     string
	Nonce            string
	AuthorizationURL string
	ExpiresAt        time.Time
}

type LoginTransactionStore interface {
	Create(context.Context, LoginTransaction) error
	Consume(context.Context, string, time.Time) (LoginTransaction, bool, error)
}

type LoginFlow struct {
	client ProductLoginClient
	store  LoginTransactionStore
	now    func() time.Time
}

func NewLoginFlow(client ProductLoginClient, store LoginTransactionStore) *LoginFlow {
	return &LoginFlow{client: client, store: store, now: time.Now}
}

func (f *LoginFlow) Begin(ctx context.Context, redirectURI string) (LoginTransaction, error) {
	if f == nil || f.client == nil || f.store == nil || redirectURI == "" {
		return LoginTransaction{}, ErrUnavailable
	}
	value, err := f.client.BeginProductLogin(ctx, redirectURI)
	if err != nil {
		return LoginTransaction{}, err
	}
	parsed, parseErr := url.Parse(value.AuthorizationURL)
	if parseErr != nil || parsed.Host == "" || (parsed.Scheme != "https" && !(parsed.Scheme == "http" && (parsed.Hostname() == "127.0.0.1" || parsed.Hostname() == "localhost"))) {
		return LoginTransaction{}, ErrLoginTransactionInvalid
	}
	if value.TransactionID == "" || value.State == "" || value.PKCEVerifier == "" || value.Nonce == "" || !f.now().UTC().Before(value.ExpiresAt.UTC()) {
		return LoginTransaction{}, ErrLoginTransactionInvalid
	}
	transaction := LoginTransaction{
		Handle: newOpaqueHandle(), TransactionID: value.TransactionID, State: value.State, PKCEVerifier: value.PKCEVerifier,
		Nonce: value.Nonce, AuthorizationURL: value.AuthorizationURL, ExpiresAt: value.ExpiresAt.UTC(),
	}
	if err := f.store.Create(ctx, transaction); err != nil {
		return LoginTransaction{}, err
	}
	return transaction, nil
}

func (f *LoginFlow) Complete(ctx context.Context, handle, state, code string) (connectorv1.ProductLoginExchange, error) {
	if f == nil || f.client == nil || f.store == nil || handle == "" || state == "" || code == "" {
		return connectorv1.ProductLoginExchange{}, ErrLoginTransactionInvalid
	}
	transaction, found, err := f.store.Consume(ctx, handle, f.now().UTC())
	if err != nil {
		return connectorv1.ProductLoginExchange{}, err
	}
	if !found || subtle.ConstantTimeCompare([]byte(transaction.State), []byte(state)) != 1 {
		return connectorv1.ProductLoginExchange{}, ErrLoginTransactionInvalid
	}
	completed, err := f.client.CompleteProductLogin(ctx, connectorv1.ProductLoginCompleteRequest{
		TransactionID: transaction.TransactionID, State: state, PKCEVerifier: transaction.PKCEVerifier, Nonce: transaction.Nonce, Code: code,
	})
	if err != nil {
		return connectorv1.ProductLoginExchange{}, err
	}
	if completed.ExchangeCode == "" || !f.now().UTC().Before(completed.ExpiresAt.UTC()) {
		return connectorv1.ProductLoginExchange{}, ErrLoginTransactionInvalid
	}
	return f.client.ExchangeProductLogin(ctx, completed.ExchangeCode)
}

func (f *LoginFlow) Logout(ctx context.Context, token string) error {
	if f == nil || f.client == nil || token == "" {
		return ErrUnauthenticated
	}
	return f.client.RevokeProductSession(ctx, token)
}

func newOpaqueHandle() string {
	value := make([]byte, 32)
	if _, err := rand.Read(value); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(value)
}
