package ecp

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"
	"sync"
	"time"

	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
)

var ErrDelegationKeyUnavailable = errors.New("ECP delegation verification key unavailable")

type StoredKeySet struct {
	Version        uint64
	Signed         connectorv1.SignedKeySet
	Acknowledged   bool
	AcceptedKeyIDs []string
	StoredAt       time.Time
	AcknowledgedAt time.Time
}

type KeySetSource interface {
	GetDelegationKeySet(context.Context) (connectorv1.SignedKeySet, error)
	AckDelegationKeySet(context.Context, connectorv1.KeySetAck) error
}

type KeySetStore interface {
	Load(context.Context) ([]StoredKeySet, error)
	Save(context.Context, StoredKeySet) error
	MarkAcknowledged(context.Context, uint64, []string, time.Time) error
}

type DelegationKeyResolver interface {
	ResolveDelegationKey(context.Context, string, time.Time) (ed25519.PublicKey, error)
}

type verifiedKeySet struct {
	value    connectorv1.KeySet
	accepted map[string]struct{}
}

type KeySetManager struct {
	root   ed25519.PublicKey
	source KeySetSource
	store  KeySetStore
	now    func() time.Time

	mu        sync.RWMutex
	refreshMu sync.Mutex
	current   *verifiedKeySet
}

func NewKeySetManager(root ed25519.PublicKey, pinnedFingerprint string, source KeySetSource, store KeySetStore) (*KeySetManager, error) {
	if len(root) != ed25519.PublicKeySize || pinnedFingerprint == "" || connectorv1.FingerprintKey(root) != pinnedFingerprint || source == nil || store == nil {
		return nil, ErrDelegationKeyUnavailable
	}
	return &KeySetManager{root: append(ed25519.PublicKey(nil), root...), source: source, store: store, now: time.Now}, nil
}

func (m *KeySetManager) Initialize(ctx context.Context) error {
	m.refreshMu.Lock()
	defer m.refreshMu.Unlock()

	records, err := m.store.Load(ctx)
	if err != nil {
		return fmt.Errorf("load delegation key sets: %w", err)
	}
	var previous *connectorv1.KeySet
	var latest *StoredKeySet
	for index := range records {
		verified, verifyErr := connectorv1.VerifyKeySet(m.root, records[index].Signed, previous, m.now().UTC())
		if verifyErr != nil || records[index].Version != verified.Version {
			return errors.Join(ErrDelegationKeyUnavailable, verifyErr)
		}
		previous = &verified
		latest = &records[index]
		if records[index].Acknowledged {
			m.install(verified, records[index].AcceptedKeyIDs)
		}
	}
	if err := m.refresh(ctx, previous, latest); err != nil {
		m.mu.RLock()
		hasCurrent := m.current != nil
		m.mu.RUnlock()
		if hasCurrent {
			return nil
		}
		return err
	}
	return nil
}

func (m *KeySetManager) refresh(ctx context.Context, previous *connectorv1.KeySet, latest *StoredKeySet) error {
	signed, err := m.source.GetDelegationKeySet(ctx)
	if err != nil {
		return fmt.Errorf("fetch delegation key set: %w", err)
	}
	if latest != nil && sameSignedKeySet(latest.Signed, signed) {
		if latest.Acknowledged {
			if previous != nil {
				m.install(*previous, latest.AcceptedKeyIDs)
			}
			return nil
		}
		if previous == nil {
			return ErrDelegationKeyUnavailable
		}
		return m.acknowledgeAndInstall(ctx, *previous)
	}
	verified, err := connectorv1.VerifyKeySet(m.root, signed, previous, m.now().UTC())
	if err != nil {
		return errors.Join(ErrDelegationKeyUnavailable, err)
	}
	record := StoredKeySet{Version: verified.Version, Signed: signed, StoredAt: m.now().UTC()}
	if err := m.store.Save(ctx, record); err != nil {
		return fmt.Errorf("persist delegation key set: %w", err)
	}
	return m.acknowledgeAndInstall(ctx, verified)
}

func (m *KeySetManager) acknowledgeAndInstall(ctx context.Context, value connectorv1.KeySet) error {
	accepted := acceptedVerificationKeyIDs(value)
	if len(accepted) == 0 {
		return ErrDelegationKeyUnavailable
	}
	ack := connectorv1.KeySetAck{Version: value.Version, AcceptedKeyIDs: accepted}
	if err := m.source.AckDelegationKeySet(ctx, ack); err != nil {
		return fmt.Errorf("acknowledge delegation key set: %w", err)
	}
	now := m.now().UTC()
	if err := m.store.MarkAcknowledged(ctx, value.Version, accepted, now); err != nil {
		return fmt.Errorf("persist delegation key set acknowledgement: %w", err)
	}
	m.install(value, accepted)
	return nil
}

func (m *KeySetManager) install(value connectorv1.KeySet, accepted []string) {
	acceptedSet := make(map[string]struct{}, len(accepted))
	for _, keyID := range accepted {
		acceptedSet[keyID] = struct{}{}
	}
	m.mu.Lock()
	m.current = &verifiedKeySet{value: value, accepted: acceptedSet}
	m.mu.Unlock()
}

func (m *KeySetManager) ResolveDelegationKey(ctx context.Context, keyID string, now time.Time) (ed25519.PublicKey, error) {
	if m == nil || keyID == "" {
		return nil, ErrDelegationKeyUnavailable
	}
	if now.IsZero() {
		now = m.now().UTC()
	}
	publicKey, err := m.resolveCached(keyID, now)
	if err == nil {
		return publicKey, nil
	}
	if refreshErr := m.Initialize(ctx); refreshErr != nil {
		return nil, errors.Join(ErrDelegationKeyUnavailable, refreshErr)
	}
	return m.resolveCached(keyID, now)
}

func (m *KeySetManager) resolveCached(keyID string, now time.Time) (ed25519.PublicKey, error) {
	m.mu.RLock()
	current := m.current
	if current == nil {
		m.mu.RUnlock()
		return nil, ErrDelegationKeyUnavailable
	}
	value := current.value
	_, accepted := current.accepted[keyID]
	m.mu.RUnlock()
	if !accepted {
		return nil, ErrDelegationKeyUnavailable
	}
	for _, key := range value.Keys {
		if key.KeyID != keyID || key.Algorithm != connectorv1.AlgorithmEdDSA || (key.Status != connectorv1.KeyStatusActive && key.Status != connectorv1.KeyStatusRetiring) || now.Before(key.NotBefore) || !now.Before(key.NotAfter) {
			continue
		}
		decoded, err := base64.RawURLEncoding.DecodeString(key.PublicKey)
		if err != nil || len(decoded) != ed25519.PublicKeySize {
			return nil, ErrDelegationKeyUnavailable
		}
		return ed25519.PublicKey(decoded), nil
	}
	return nil, ErrDelegationKeyUnavailable
}

func acceptedVerificationKeyIDs(value connectorv1.KeySet) []string {
	accepted := make([]string, 0, len(value.Keys))
	for _, key := range value.Keys {
		if key.Status != connectorv1.KeyStatusRevoked {
			accepted = append(accepted, key.KeyID)
		}
	}
	return accepted
}

func sameSignedKeySet(left, right connectorv1.SignedKeySet) bool {
	return left.Algorithm == right.Algorithm && left.SigningKeyID == right.SigningKeyID && left.Signature == right.Signature && bytes.Equal(left.Payload, right.Payload)
}
