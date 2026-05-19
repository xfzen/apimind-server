package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

// ProjectMember describes membership within a project scope.
type ProjectMember struct {
	UID         int64  `bson:"uid" json:"uid"`
	Role        string `bson:"role" json:"role"`
	Username    string `bson:"username" json:"username"`
	Email       string `bson:"email" json:"email"`
	EmailNotice bool   `bson:"email_notice" json:"email_notice"`
}

// ProjectEnvGlobal stores project-level global variables.
type ProjectEnvGlobal struct {
	Name  string `bson:"name" json:"name"`
	Value string `bson:"value" json:"value"`
}

// ProjectEnv represents an environment configuration for a project.
type ProjectEnv struct {
	Name   string             `bson:"name" json:"name"`
	Domain string             `bson:"domain" json:"domain"`
	Header []bson.M           `bson:"header" json:"header"`
	Global []ProjectEnvGlobal `bson:"global" json:"global"`
}

// ProjectTag represents descriptive metadata for a project.
type ProjectTag struct {
	Name string `bson:"name" json:"name"`
	Desc string `bson:"desc" json:"desc"`
}

// Project stores core project settings in YApi.
type Project struct {
	ID                int64           `bson:"_id" json:"id"`
	UID               int64           `bson:"uid" json:"uid"`
	Name              string          `bson:"name" json:"name"`
	BasePath          string          `bson:"basepath" json:"basepath"`
	SwitchNotice      bool            `bson:"switch_notice" json:"switch_notice"`
	Desc              string          `bson:"desc,omitempty" json:"desc,omitempty"`
	GroupID           int64           `bson:"group_id" json:"group_id"`
	ProjectType       string          `bson:"project_type" json:"project_type"`
	Members           []ProjectMember `bson:"members" json:"members"`
	Env               []ProjectEnv    `bson:"env" json:"env"`
	Icon              string          `bson:"icon,omitempty" json:"icon,omitempty"`
	Color             string          `bson:"color,omitempty" json:"color,omitempty"`
	AddTime           int64           `bson:"add_time" json:"add_time"`
	UpTime            int64           `bson:"up_time" json:"up_time"`
	PreScript         string          `bson:"pre_script,omitempty" json:"pre_script,omitempty"`
	AfterScript       string          `bson:"after_script,omitempty" json:"after_script,omitempty"`
	ProjectMockScript string          `bson:"project_mock_script,omitempty" json:"project_mock_script,omitempty"`
	IsMockOpen        bool            `bson:"is_mock_open" json:"is_mock_open"`
	Strict            bool            `bson:"strice" json:"strict"`
	IsJSON5           bool            `bson:"is_json5" json:"is_json5"`
	Tag               []ProjectTag    `bson:"tag" json:"tag"`
	DeletedAt         *time.Time      `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}
