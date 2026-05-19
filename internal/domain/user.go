package domain

import "time"

// User represents a YApi user document.
type User struct {
	ID        int64      `bson:"_id" json:"id"`
	Username  string     `bson:"username" json:"username"`
	Password  string     `bson:"password" json:"-"`
	Email     string     `bson:"email" json:"email"`
	Passsalt  string     `bson:"passsalt,omitempty" json:"passsalt,omitempty"`
	Study     bool       `bson:"study" json:"study"`
	Role      string     `bson:"role,omitempty" json:"role,omitempty"`
	AddTime   int64      `bson:"add_time" json:"add_time"`
	UpTime    int64      `bson:"up_time" json:"up_time"`
	Type      string     `bson:"type" json:"type"`
	DeletedAt *time.Time `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}
