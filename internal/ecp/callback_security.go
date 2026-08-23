package ecp

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
)

var (
	ErrCallbackCredential = errors.New("ECP callback credential invalid")
	ErrDelegationInvalid  = errors.New("ECP delegation invalid")
	ErrDelegationReplay   = connectorv1.ErrDelegationReplay
)

type CallbackSecurityConfig struct {
	ClientID, ClientSecret, Audience string
	EnterpriseID, ApplicationID      string
	Issuer, KeyID                    string
	ClockSkew                        time.Duration
}

type CallbackNonceStore interface {
	Consume(context.Context, string, time.Time) (bool, error)
}

type CallbackSecurity struct {
	config    CallbackSecurityConfig
	publicKey ed25519.PublicKey
	nonces    CallbackNonceStore
	now       func() time.Time
}

func NewCallbackSecurity(config CallbackSecurityConfig, publicKey ed25519.PublicKey, nonces CallbackNonceStore) (*CallbackSecurity, error) {
	if config.ClientID == "" || config.ClientSecret == "" || config.Audience == "" || config.EnterpriseID == "" || config.ApplicationID == "" || config.Issuer == "" || config.KeyID == "" || len(publicKey) != ed25519.PublicKeySize || nonces == nil {
		return nil, ErrDelegationInvalid
	}
	if config.ClockSkew == 0 {
		config.ClockSkew = 30 * time.Second
	}
	return &CallbackSecurity{config: config, publicKey: append(ed25519.PublicKey(nil), publicKey...), nonces: nonces, now: time.Now}, nil
}

func (s *CallbackSecurity) Verify(ctx context.Context, headers http.Header, signed connectorv1.SignedDelegation) (connectorv1.Delegation, error) {
	if s == nil || !s.validMachineCredential(headers) {
		return connectorv1.Delegation{}, ErrCallbackCredential
	}
	value, err := connectorv1.VerifyDelegationFor(s.publicKey, signed, connectorv1.VerifyOptions{
		Audience: s.config.Audience, Purpose: connectorv1.DelegationPurposeProduct,
		Now: s.now().UTC(), ClockSkew: s.config.ClockSkew,
	})
	if err != nil {
		return connectorv1.Delegation{}, errors.Join(ErrDelegationInvalid, err)
	}
	if signed.KeyID != s.config.KeyID || value.KeyID != s.config.KeyID || value.Issuer != s.config.Issuer || value.EnterpriseID != s.config.EnterpriseID || value.ApplicationID != s.config.ApplicationID || value.InstanceID != s.config.Audience || value.ActorPrincipalID == "" || value.Subject != value.ActorPrincipalID || value.RequestedAction == "" || value.OperationID == "" {
		return connectorv1.Delegation{}, ErrDelegationInvalid
	}
	digest := sha256.Sum256([]byte(value.Issuer + "\x00" + value.Audience + "\x00" + value.Purpose + "\x00" + value.Nonce))
	consumed, err := s.nonces.Consume(ctx, hex.EncodeToString(digest[:]), value.ExpiresAt.Add(s.config.ClockSkew))
	if err != nil {
		return connectorv1.Delegation{}, err
	}
	if !consumed {
		return connectorv1.Delegation{}, ErrDelegationReplay
	}
	return value, nil
}

func (s *CallbackSecurity) validMachineCredential(headers http.Header) bool {
	if headers.Get("X-ECP-Outbound-Client-ID") != s.config.ClientID || headers.Get("X-ECP-Audience") != s.config.Audience {
		return false
	}
	provided := strings.TrimPrefix(headers.Get("Authorization"), "Bearer ")
	if provided == headers.Get("Authorization") || len(provided) != len(s.config.ClientSecret) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(provided), []byte(s.config.ClientSecret)) == 1
}
