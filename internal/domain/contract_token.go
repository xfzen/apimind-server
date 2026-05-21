package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// ContractToken stores MCP access tokens for AI contract tools.
type ContractToken struct {
	ID        int64  `bson:"_id" json:"id"`
	Name      string `bson:"name" json:"name"`
	TokenHash string `bson:"token_hash" json:"-"`
	ActorUID  int64  `bson:"actor_uid" json:"actor_uid"`
	ActorName string `bson:"actor_name" json:"actor_name"`
	Source    string `bson:"source" json:"source"`
	// Deprecated: MCP tokens authenticate ApiMind access only; data targets are resolved from workspace/project names.
	ProjectIDs []int64 `bson:"project_ids" json:"project_ids"`
	// Deprecated: MCP tokens authenticate ApiMind access only; data targets are resolved from workspace/project names.
	SpaceIDs  []int64 `bson:"space_ids,omitempty" json:"space_ids,omitempty"`
	Enabled   bool    `bson:"enabled" json:"enabled"`
	CreatedAt int64   `bson:"created_at" json:"created_at"`
	UpdatedAt int64   `bson:"updated_at" json:"updated_at"`
}

// HashContractToken hashes raw bearer tokens before persistence lookup.
func HashContractToken(raw string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(raw)))
	return hex.EncodeToString(sum[:])
}
