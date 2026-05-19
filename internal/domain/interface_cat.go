package domain

import "time"

// InterfaceCategory represents the grouping of interfaces within a project.
type InterfaceCategory struct {
	ID        int64      `bson:"_id" json:"id"`
	Name      string     `bson:"name" json:"name"`
	UID       int64      `bson:"uid" json:"uid"`
	ProjectID int64      `bson:"project_id" json:"project_id"`
	Desc      string     `bson:"desc,omitempty" json:"desc,omitempty"`
	AddTime   int64      `bson:"add_time" json:"add_time"`
	UpTime    int64      `bson:"up_time" json:"up_time"`
	Index     int64      `bson:"index" json:"index"`
	DeletedAt *time.Time `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}
