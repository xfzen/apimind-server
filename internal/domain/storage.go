package domain

import "time"

// Storage holds arbitrary stringified payloads keyed by numeric identifiers.
type Storage struct {
	ID        int64      `bson:"_id" json:"id"`
	Key       int64      `bson:"key" json:"key"`
	Data      string     `bson:"data" json:"data"`
	DeletedAt *time.Time `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}
