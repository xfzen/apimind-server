package domain

import "go.mongodb.org/mongo-driver/bson"

// AdvancedMock stores the per-interface mock script from yapi-plugin-advanced-mock.
type AdvancedMock struct {
	ID          int64  `bson:"_id" json:"_id"`
	InterfaceID int64  `bson:"interface_id" json:"interface_id"`
	ProjectID   int64  `bson:"project_id" json:"project_id"`
	Enable      bool   `bson:"enable" json:"enable"`
	MockScript  string `bson:"mock_script,omitempty" json:"mock_script,omitempty"`
	UID         int64  `bson:"uid" json:"uid"`
	UpTime      int64  `bson:"up_time" json:"up_time"`
}

// AdvancedMockCase stores expected responses for yapi-plugin-advanced-mock.
type AdvancedMockCase struct {
	ID          int64          `bson:"_id" json:"_id"`
	InterfaceID int64          `bson:"interface_id" json:"interface_id"`
	ProjectID   int64          `bson:"project_id" json:"project_id"`
	IP          string         `bson:"ip,omitempty" json:"ip,omitempty"`
	IPEnable    bool           `bson:"ip_enable" json:"ip_enable"`
	Name        string         `bson:"name" json:"name"`
	Code        int            `bson:"code" json:"code"`
	Delay       int            `bson:"delay" json:"delay"`
	Headers     []CaseKeyValue `bson:"headers,omitempty" json:"headers,omitempty"`
	Params      bson.M         `bson:"params,omitempty" json:"params,omitempty"`
	UID         int64          `bson:"uid" json:"uid"`
	UpTime      int64          `bson:"up_time" json:"up_time"`
	ResBody     string         `bson:"res_body" json:"res_body"`
	CaseEnable  bool           `bson:"case_enable" json:"case_enable"`
}
