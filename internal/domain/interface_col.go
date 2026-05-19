package domain

import "time"

// InterfaceCheckResponseField stores optional validation rules for collection runs.
type InterfaceCheckResponseField struct {
	Name   string `bson:"name" json:"name"`
	Value  string `bson:"value" json:"value"`
	Enable bool   `bson:"enable" json:"enable"`
}

// InterfaceCheckScript stores hook scripts for collection tests.
type InterfaceCheckScript struct {
	Content string `bson:"content,omitempty" json:"content,omitempty"`
	Enable  bool   `bson:"enable" json:"enable"`
}

// InterfaceCollection represents a saved collection of interface test cases.
type InterfaceCollection struct {
	ID                  int64                       `bson:"_id" json:"id"`
	Name                string                      `bson:"name" json:"name"`
	UID                 int64                       `bson:"uid" json:"uid"`
	ProjectID           int64                       `bson:"project_id" json:"project_id"`
	Desc                string                      `bson:"desc,omitempty" json:"desc,omitempty"`
	AddTime             int64                       `bson:"add_time" json:"add_time"`
	UpTime              int64                       `bson:"up_time" json:"up_time"`
	Index               int64                       `bson:"index" json:"index"`
	TestReport          string                      `bson:"test_report" json:"test_report"`
	CheckHTTPCodeIs200  bool                        `bson:"checkHttpCodeIs200" json:"check_http_code_is_200"`
	CheckResponseSchema bool                        `bson:"checkResponseSchema" json:"check_response_schema"`
	CheckResponseField  InterfaceCheckResponseField `bson:"checkResponseField" json:"check_response_field"`
	CheckScript         InterfaceCheckScript        `bson:"checkScript" json:"check_script"`
	DeletedAt           *time.Time                  `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}
