package ecp

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"reflect"
	"testing"
	"time"

	connectorv1 "github.com/xfzen/ecp/sdk/go/connector/v1"
)

type keySetSourceFixture struct {
	signed connectorv1.SignedKeySet
	getErr error
	ackErr error
	acks   []connectorv1.KeySetAck
	events *[]string
}

func (s *keySetSourceFixture) GetDelegationKeySet(context.Context) (connectorv1.SignedKeySet, error) {
	return s.signed, s.getErr
}

func (s *keySetSourceFixture) AckDelegationKeySet(_ context.Context, ack connectorv1.KeySetAck) error {
	if s.events != nil {
		*s.events = append(*s.events, "ack")
	}
	s.acks = append(s.acks, ack)
	return s.ackErr
}

type keySetStoreFixture struct {
	records []StoredKeySet
	events  *[]string
}

func (s *keySetStoreFixture) Load(context.Context) ([]StoredKeySet, error) {
	return append([]StoredKeySet(nil), s.records...), nil
}

func (s *keySetStoreFixture) Save(_ context.Context, record StoredKeySet) error {
	if s.events != nil {
		*s.events = append(*s.events, "save")
	}
	s.records = append(s.records, record)
	return nil
}

func (s *keySetStoreFixture) MarkAcknowledged(_ context.Context, version uint64, accepted []string, at time.Time) error {
	if s.events != nil {
		*s.events = append(*s.events, "mark")
	}
	for index := range s.records {
		if s.records[index].Version == version {
			s.records[index].Acknowledged = true
			s.records[index].AcceptedKeyIDs = append([]string(nil), accepted...)
			s.records[index].AcknowledgedAt = at
			return nil
		}
	}
	return errors.New("missing key set")
}

func signedDelegationKeySet(t *testing.T, root ed25519.PrivateKey, version uint64, previous *connectorv1.KeySet, keyID, status string, now time.Time) connectorv1.SignedKeySet {
	t.Helper()
	publicKey, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	value := connectorv1.KeySet{
		Version: version, Purpose: connectorv1.KeySetPurposeDelegation, SigningKeyID: "root-1",
		Keys: []connectorv1.VerificationKey{{KeyID: keyID, Algorithm: connectorv1.AlgorithmEdDSA, PublicKey: base64.RawURLEncoding.EncodeToString(publicKey), NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour), Status: status}},
	}
	if previous != nil {
		value.PreviousVersion = previous.Version
		value.PreviousFingerprint = previous.Fingerprint
	}
	signed, err := connectorv1.SignKeySet(root, value)
	if err != nil {
		t.Fatal(err)
	}
	return signed
}

func TestKeySetManagerPersistsAndAcknowledgesBeforeAcceptingKeys(t *testing.T) {
	rootPublic, rootPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 24, 9, 0, 0, 0, time.UTC)
	events := []string{}
	source := &keySetSourceFixture{signed: signedDelegationKeySet(t, rootPrivate, 1, nil, "online-1", connectorv1.KeyStatusActive, now), events: &events}
	store := &keySetStoreFixture{events: &events}
	manager, err := NewKeySetManager(rootPublic, connectorv1.FingerprintKey(rootPublic), source, store)
	if err != nil {
		t.Fatal(err)
	}
	manager.now = func() time.Time { return now }
	if err := manager.Initialize(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(events, []string{"save", "ack", "mark"}) {
		t.Fatalf("events=%v", events)
	}
	if len(source.acks) != 1 || source.acks[0].Version != 1 || !reflect.DeepEqual(source.acks[0].AcceptedKeyIDs, []string{"online-1"}) {
		t.Fatalf("acks=%+v", source.acks)
	}
	if _, err := manager.ResolveDelegationKey(context.Background(), "online-1", now); err != nil {
		t.Fatalf("acknowledged key rejected: %v", err)
	}
}

func TestKeySetManagerDoesNotAcceptUnacknowledgedReplacement(t *testing.T) {
	rootPublic, rootPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 24, 9, 0, 0, 0, time.UTC)
	signed := signedDelegationKeySet(t, rootPrivate, 1, nil, "online-1", connectorv1.KeyStatusActive, now)
	source := &keySetSourceFixture{signed: signed, ackErr: errors.New("ack unavailable")}
	store := &keySetStoreFixture{}
	manager, err := NewKeySetManager(rootPublic, connectorv1.FingerprintKey(rootPublic), source, store)
	if err != nil {
		t.Fatal(err)
	}
	manager.now = func() time.Time { return now }
	if err := manager.Initialize(context.Background()); err == nil {
		t.Fatal("expected acknowledgement failure")
	}
	if _, err := manager.ResolveDelegationKey(context.Background(), "online-1", now); !errors.Is(err, ErrDelegationKeyUnavailable) {
		t.Fatalf("unacknowledged key error=%v", err)
	}
	if len(store.records) != 1 || store.records[0].Acknowledged {
		t.Fatalf("records=%+v", store.records)
	}
}

func TestKeySetManagerUsesVerifiedAcknowledgedCacheDuringECPOutage(t *testing.T) {
	rootPublic, rootPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 24, 9, 0, 0, 0, time.UTC)
	signed := signedDelegationKeySet(t, rootPrivate, 1, nil, "online-1", connectorv1.KeyStatusActive, now)
	store := &keySetStoreFixture{records: []StoredKeySet{{Version: 1, Signed: signed, Acknowledged: true, AcceptedKeyIDs: []string{"online-1"}}}}
	manager, err := NewKeySetManager(rootPublic, connectorv1.FingerprintKey(rootPublic), &keySetSourceFixture{getErr: errors.New("ecp unavailable")}, store)
	if err != nil {
		t.Fatal(err)
	}
	manager.now = func() time.Time { return now }
	if err := manager.Initialize(context.Background()); err != nil {
		t.Fatalf("verified cache should tolerate ECP outage: %v", err)
	}
	if _, err := manager.ResolveDelegationKey(context.Background(), "online-1", now); err != nil {
		t.Fatalf("cached key rejected: %v", err)
	}
	if _, err := manager.ResolveDelegationKey(context.Background(), "unknown", now); !errors.Is(err, ErrDelegationKeyUnavailable) {
		t.Fatalf("unknown kid error=%v", err)
	}
}

func TestKeySetManagerRefreshesAnUnknownKeyIDForOnlineRotation(t *testing.T) {
	rootPublic, rootPrivate, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 24, 9, 0, 0, 0, time.UTC)
	firstSigned := signedDelegationKeySet(t, rootPrivate, 1, nil, "online-1", connectorv1.KeyStatusActive, now)
	first, err := connectorv1.VerifyKeySet(rootPublic, firstSigned, nil, now)
	if err != nil {
		t.Fatal(err)
	}
	source := &keySetSourceFixture{signed: firstSigned}
	store := &keySetStoreFixture{records: []StoredKeySet{{Version: 1, Signed: firstSigned, Acknowledged: true, AcceptedKeyIDs: []string{"online-1"}}}}
	manager, err := NewKeySetManager(rootPublic, connectorv1.FingerprintKey(rootPublic), source, store)
	if err != nil {
		t.Fatal(err)
	}
	manager.now = func() time.Time { return now }
	if err := manager.Initialize(context.Background()); err != nil {
		t.Fatal(err)
	}
	source.signed = signedDelegationKeySet(t, rootPrivate, 2, &first, "online-2", connectorv1.KeyStatusActive, now)
	if _, err := manager.ResolveDelegationKey(context.Background(), "online-2", now); err != nil {
		t.Fatalf("rotated key was not refreshed: %v", err)
	}
	if len(source.acks) != 1 || source.acks[0].Version != 2 {
		t.Fatalf("acks=%+v", source.acks)
	}
}
