package domain

// InterfaceQueryParam represents query parameters embedded within a path template.
type InterfaceQueryParam struct {
	Name  string `bson:"name" json:"name"`
	Value string `bson:"value" json:"value"`
}

// InterfaceQueryPath persists the parsed path and its dynamic segments.
type InterfaceQueryPath struct {
	Path   string                `bson:"path" json:"path"`
	Params []InterfaceQueryParam `bson:"params" json:"params"`
}

// InterfaceKeyValue captures request key-value tuples with optional metadata.
type InterfaceKeyValue struct {
	Name     string `bson:"name" json:"name"`
	Value    string `bson:"value,omitempty" json:"value,omitempty"`
	Example  string `bson:"example,omitempty" json:"example,omitempty"`
	Desc     string `bson:"desc,omitempty" json:"desc,omitempty"`
	Required string `bson:"required,omitempty" json:"required,omitempty"`
	Enable   *bool  `bson:"enable,omitempty" json:"enable,omitempty"`
	Type     string `bson:"type,omitempty" json:"type,omitempty"`
}

// InterfaceSimpleParam stores simple name/description/example tuples.
type InterfaceSimpleParam struct {
	Name    string `bson:"name" json:"name"`
	Desc    string `bson:"desc,omitempty" json:"desc,omitempty"`
	Example string `bson:"example,omitempty" json:"example,omitempty"`
}

// Interface represents a single API definition in YApi.
type Interface struct {
	ID                  int64                  `bson:"_id" json:"id"`
	Title               string                 `bson:"title" json:"title"`
	UID                 int64                  `bson:"uid" json:"uid"`
	Path                string                 `bson:"path" json:"path"`
	Method              string                 `bson:"method" json:"method"`
	ProjectID           int64                  `bson:"project_id" json:"project_id"`
	CatID               int64                  `bson:"catid" json:"catid"`
	EditUID             int64                  `bson:"edit_uid" json:"edit_uid"`
	Status              string                 `bson:"status" json:"status"`
	Desc                string                 `bson:"desc,omitempty" json:"desc,omitempty"`
	Markdown            string                 `bson:"markdown,omitempty" json:"markdown,omitempty"`
	AddTime             int64                  `bson:"add_time" json:"add_time"`
	UpTime              int64                  `bson:"up_time" json:"up_time"`
	Type                string                 `bson:"type" json:"type"`
	QueryPath           InterfaceQueryPath     `bson:"query_path,omitempty" json:"query_path,omitempty"`
	ReqQuery            []InterfaceKeyValue    `bson:"req_query,omitempty" json:"req_query,omitempty"`
	ReqHeaders          []InterfaceKeyValue    `bson:"req_headers,omitempty" json:"req_headers,omitempty"`
	ReqParams           []InterfaceSimpleParam `bson:"req_params,omitempty" json:"req_params,omitempty"`
	ReqBodyType         string                 `bson:"req_body_type,omitempty" json:"req_body_type,omitempty"`
	ReqBodyIsJSONSchema bool                   `bson:"req_body_is_json_schema" json:"req_body_is_json_schema"`
	ReqBodyForm         []InterfaceKeyValue    `bson:"req_body_form,omitempty" json:"req_body_form,omitempty"`
	ReqBodyOther        string                 `bson:"req_body_other,omitempty" json:"req_body_other,omitempty"`
	ResBodyType         string                 `bson:"res_body_type,omitempty" json:"res_body_type,omitempty"`
	ResBody             string                 `bson:"res_body,omitempty" json:"res_body,omitempty"`
	ResBodyIsJSONSchema bool                   `bson:"res_body_is_json_schema" json:"res_body_is_json_schema"`
	CustomFieldValue    string                 `bson:"custom_field_value,omitempty" json:"custom_field_value,omitempty"`
	Field2              string                 `bson:"field2,omitempty" json:"field2,omitempty"`
	Field3              string                 `bson:"field3,omitempty" json:"field3,omitempty"`
	APIOpened           bool                   `bson:"api_opened" json:"api_opened"`
	Index               int64                  `bson:"index" json:"index"`
	Tag                 []string               `bson:"tag,omitempty" json:"tag,omitempty"`
	AssetType           string                 `bson:"asset_type,omitempty" json:"asset_type,omitempty"`
	TemplateKey         string                 `bson:"template_key,omitempty" json:"template_key,omitempty"`
	TemplateSeedHash    string                 `bson:"template_seed_hash,omitempty" json:"template_seed_hash,omitempty"`

	Source            string `bson:"source,omitempty" json:"source,omitempty"`
	AgentProvider     string `bson:"agent_provider,omitempty" json:"agent_provider,omitempty"`
	LastChangeReason  string `bson:"last_change_reason,omitempty" json:"last_change_reason,omitempty"`
	LastChangeSummary string `bson:"last_change_summary,omitempty" json:"last_change_summary,omitempty"`
	LastChangedBy     int64  `bson:"last_changed_by,omitempty" json:"last_changed_by,omitempty"`
}
