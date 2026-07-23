package domain

// InterfaceCategory represents the grouping of interfaces within a project.
type InterfaceCategory struct {
	ID        int64  `bson:"_id" json:"id"`
	Name      string `bson:"name" json:"name"`
	UID       int64  `bson:"uid" json:"uid"`
	ProjectID int64  `bson:"project_id" json:"project_id"`
	Desc      string `bson:"desc,omitempty" json:"desc,omitempty"`
	AddTime   int64  `bson:"add_time" json:"add_time"`
	UpTime    int64  `bson:"up_time" json:"up_time"`
	Index     int64  `bson:"index" json:"index"`

	Source            string `bson:"source,omitempty" json:"source,omitempty"`
	AgentProvider     string `bson:"agent_provider,omitempty" json:"agent_provider,omitempty"`
	LastChangeReason  string `bson:"last_change_reason,omitempty" json:"last_change_reason,omitempty"`
	LastChangeSummary string `bson:"last_change_summary,omitempty" json:"last_change_summary,omitempty"`
	LastChangedBy     int64  `bson:"last_changed_by,omitempty" json:"last_changed_by,omitempty"`
}
