package domain

import "time"

// GroupMember captures membership details within a group.
type GroupMember struct {
	UID      int64  `bson:"uid" json:"uid"`
	Role     string `bson:"role" json:"role"`
	Username string `bson:"username" json:"username"`
	Email    string `bson:"email" json:"email"`
}

// GroupCustomField represents optional custom metadata definition.
type GroupCustomField struct {
	Name   string `bson:"name" json:"name"`
	Enable bool   `bson:"enable" json:"enable"`
}

// Group represents a YApi group document.
type Group struct {
	ID          int64            `bson:"_id" json:"id"`
	UID         int64            `bson:"uid" json:"uid"`
	Name        string           `bson:"group_name" json:"group_name"`
	Description string           `bson:"group_desc,omitempty" json:"group_desc,omitempty"`
	AddTime     int64            `bson:"add_time" json:"add_time"`
	UpTime      int64            `bson:"up_time" json:"up_time"`
	Type        string           `bson:"type" json:"type"`
	Members     []GroupMember    `bson:"members" json:"members"`
	CustomField GroupCustomField `bson:"custom_field1" json:"custom_field1"`
	DeletedAt   *time.Time       `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}
