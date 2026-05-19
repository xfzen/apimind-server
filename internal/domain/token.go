package domain

import "time"

// Token stores project level access tokens.
type Token struct {
	ID        int64      `bson:"_id" json:"id"`
	ProjectID int64      `bson:"project_id" json:"project_id"`
	Token     string     `bson:"token,omitempty" json:"token,omitempty"`
	DeletedAt *time.Time `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}
