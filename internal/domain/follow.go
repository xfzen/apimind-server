package domain

import "time"

// Follow represents a project subscription for a user.
type Follow struct {
	ID          int64      `bson:"_id" json:"id"`
	UID         int64      `bson:"uid" json:"uid"`
	ProjectID   int64      `bson:"projectid" json:"project_id"`
	ProjectName string     `bson:"projectname" json:"project_name"`
	Icon        string     `bson:"icon,omitempty" json:"icon,omitempty"`
	Color       string     `bson:"color,omitempty" json:"color,omitempty"`
	DeletedAt   *time.Time `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}
