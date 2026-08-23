package ecp

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

var ErrProjectionConflict = errors.New("projection operation conflicts with prior payload")

const (
	compatibilityMembersSchema = "apimind.compatibility.members/v1"
	maxCompatibilityMembers    = 5000
)

type CompatibilityMember struct {
	UID      int64  `json:"uid"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
}

type compatibilityMembersPayload struct {
	SchemaVersion string                `json:"schema_version"`
	Members       []CompatibilityMember `json:"members"`
}

type CompatibilityProjection struct {
	OperationID  string
	ResourceType string
	ResourceID   string
	PayloadHash  string
	Payload      []byte
	Members      []CompatibilityMember
}

type ProjectionStore interface {
	Apply(context.Context, CompatibilityProjection) (bool, error)
}

type ProjectionService struct{ store ProjectionStore }

func NewProjectionService(store ProjectionStore) *ProjectionService {
	return &ProjectionService{store: store}
}

func (s *ProjectionService) Apply(ctx context.Context, value CompatibilityProjection) (bool, error) {
	if s == nil || s.store == nil || strings.TrimSpace(value.OperationID) == "" || strings.TrimSpace(value.ResourceID) == "" || strings.TrimSpace(value.PayloadHash) == "" {
		return false, errors.New("invalid compatibility projection")
	}
	resourceType := strings.TrimSpace(value.ResourceType)
	if resourceType != "workspace" && resourceType != "project" {
		return false, errors.New("unsupported compatibility projection resource")
	}
	digest := sha256.Sum256(value.Payload)
	if !strings.EqualFold(hex.EncodeToString(digest[:]), strings.TrimSpace(value.PayloadHash)) {
		return false, errors.New("compatibility projection payload hash mismatch")
	}
	var payload compatibilityMembersPayload
	decoder := json.NewDecoder(bytes.NewReader(value.Payload))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&payload); err != nil {
		return false, fmt.Errorf("decode compatibility projection: %w", err)
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF || payload.SchemaVersion != compatibilityMembersSchema || len(payload.Members) > maxCompatibilityMembers {
		return false, errors.New("invalid compatibility projection payload")
	}
	members := make([]CompatibilityMember, len(payload.Members))
	seen := make(map[int64]struct{}, len(payload.Members))
	for index, member := range payload.Members {
		member.Username = strings.TrimSpace(member.Username)
		member.Email = strings.TrimSpace(member.Email)
		if member.UID <= 0 || member.Username == "" {
			return false, errors.New("invalid compatibility projection member")
		}
		if _, exists := seen[member.UID]; exists {
			return false, errors.New("duplicate compatibility projection member")
		}
		seen[member.UID] = struct{}{}
		legacyRole, ok := compatibilityRole(resourceType, strings.TrimSpace(member.Role))
		if !ok {
			return false, errors.New("unsupported compatibility projection role")
		}
		member.Role = legacyRole
		members[index] = member
	}
	value.ResourceType = resourceType
	value.Members = members
	return s.store.Apply(ctx, value)
}

func compatibilityRole(resourceType, role string) (string, bool) {
	roles := map[string]map[string]string{
		"workspace": {"owner": "owner", "admin": "owner", "member": "dev", "guest": "guest"},
		"project":   {"admin": "owner", "editor": "dev", "viewer": "guest"},
	}
	mapped, ok := roles[resourceType][role]
	return mapped, ok
}
