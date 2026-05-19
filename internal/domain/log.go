package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

// Log stores audit entries captured by YApi.
type Log struct {
	ID        int64      `bson:"_id" json:"id"`
	UID       int64      `bson:"uid" json:"uid"`
	TypeID    int64      `bson:"typeid" json:"typeid"`
	Type      string     `bson:"type" json:"type"`
	Content   string     `bson:"content" json:"content"`
	Username  string     `bson:"username" json:"username"`
	AddTime   int64      `bson:"add_time" json:"add_time"`
	Data      bson.M     `bson:"data,omitempty" json:"data,omitempty"`
	DeletedAt *time.Time `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}
