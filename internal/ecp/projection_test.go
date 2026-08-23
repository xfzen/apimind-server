package ecp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

type projectionStoreFixture struct{ value CompatibilityProjection }

func (s *projectionStoreFixture) Apply(_ context.Context, value CompatibilityProjection) (bool, error) {
	s.value = value
	return true, nil
}

func TestCompatibilityProjectionAcceptsOnlyCanonicalMemberSnapshot(t *testing.T) {
	store := &projectionStoreFixture{}
	service := NewProjectionService(store)
	payload := []byte(`{"schema_version":"apimind.compatibility.members/v1","members":[{"uid":7,"username":"Ada","email":"ada@example.com","role":"editor"}]}`)
	digest := sha256.Sum256(payload)
	applied, err := service.Apply(context.Background(), CompatibilityProjection{
		OperationID: "operation-1", ResourceType: "project", ResourceID: "20", PayloadHash: hex.EncodeToString(digest[:]), Payload: payload,
	})
	if err != nil || !applied {
		t.Fatalf("applied=%v err=%v", applied, err)
	}
	if len(store.value.Members) != 1 || store.value.Members[0].UID != 7 || store.value.Members[0].Role != "dev" {
		t.Fatalf("projection=%+v", store.value)
	}
}

func TestCompatibilityProjectionRejectsUnknownRoleAndPayloadHashMismatch(t *testing.T) {
	service := NewProjectionService(&projectionStoreFixture{})
	invalidRole := []byte(`{"schema_version":"apimind.compatibility.members/v1","members":[{"uid":7,"username":"Ada","role":"superadmin"}]}`)
	invalidRoleDigest := sha256.Sum256(invalidRole)
	for _, value := range []CompatibilityProjection{
		{OperationID: "operation-1", ResourceType: "project", ResourceID: "20", PayloadHash: "wrong", Payload: []byte(`{"schema_version":"apimind.compatibility.members/v1","members":[]}`)},
		{OperationID: "operation-2", ResourceType: "workspace", ResourceID: "10", PayloadHash: hex.EncodeToString(invalidRoleDigest[:]), Payload: invalidRole},
	} {
		if _, err := service.Apply(context.Background(), value); err == nil {
			t.Fatalf("expected rejection for %+v", value)
		}
	}
}

func TestCompatibilityProjectionMapsEveryManifestRoleToLegacyDisplayRole(t *testing.T) {
	for _, test := range []struct {
		resourceType string
		role         string
		legacyRole   string
	}{
		{resourceType: "workspace", role: "owner", legacyRole: "owner"},
		{resourceType: "workspace", role: "admin", legacyRole: "owner"},
		{resourceType: "workspace", role: "member", legacyRole: "dev"},
		{resourceType: "workspace", role: "guest", legacyRole: "guest"},
		{resourceType: "project", role: "admin", legacyRole: "owner"},
		{resourceType: "project", role: "editor", legacyRole: "dev"},
		{resourceType: "project", role: "viewer", legacyRole: "guest"},
	} {
		got, ok := compatibilityRole(test.resourceType, test.role)
		if !ok || got != test.legacyRole {
			t.Fatalf("%s %s mapped to %q, %v", test.resourceType, test.role, got, ok)
		}
	}
}
