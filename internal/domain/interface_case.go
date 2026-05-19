package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

// CaseKeyValue stores basic key/value elements in interface cases.
type CaseKeyValue struct {
	Name   string `bson:"name" json:"name"`
	Value  string `bson:"value,omitempty" json:"value,omitempty"`
	Enable bool   `bson:"enable,omitempty" json:"enable,omitempty"`
}

// InterfaceCase represents saved test cases for interfaces.
type InterfaceCase struct {
	ID            int64          `bson:"_id" json:"id"`
	CaseName      string         `bson:"casename" json:"casename"`
	UID           int64          `bson:"uid" json:"uid"`
	CollectionID  int64          `bson:"col_id" json:"col_id"`
	Index         int64          `bson:"index" json:"index"`
	ProjectID     int64          `bson:"project_id" json:"project_id"`
	InterfaceID   int64          `bson:"interface_id" json:"interface_id"`
	AddTime       int64          `bson:"add_time" json:"add_time"`
	UpTime        int64          `bson:"up_time" json:"up_time"`
	CaseEnv       string         `bson:"case_env,omitempty" json:"case_env,omitempty"`
	ReqParams     []CaseKeyValue `bson:"req_params,omitempty" json:"req_params,omitempty"`
	ReqHeaders    []CaseKeyValue `bson:"req_headers,omitempty" json:"req_headers,omitempty"`
	ReqQuery      []CaseKeyValue `bson:"req_query,omitempty" json:"req_query,omitempty"`
	ReqBodyForm   []CaseKeyValue `bson:"req_body_form,omitempty" json:"req_body_form,omitempty"`
	ReqBodyOther  string         `bson:"req_body_other,omitempty" json:"req_body_other,omitempty"`
	TestResBody   string         `bson:"test_res_body,omitempty" json:"test_res_body,omitempty"`
	TestStatus    string         `bson:"test_status,omitempty" json:"test_status,omitempty"`
	TestResHeader bson.M         `bson:"test_res_header,omitempty" json:"test_res_header,omitempty"`
	MockVerify    bool           `bson:"mock_verify" json:"mock_verify"`
	EnableScript  bool           `bson:"enable_script" json:"enable_script"`
	TestScript    string         `bson:"test_script,omitempty" json:"test_script,omitempty"`
	DeletedAt     *time.Time     `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}
