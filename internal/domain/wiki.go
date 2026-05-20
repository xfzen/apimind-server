package domain

// Wiki stores project-level wiki content used by the legacy YApi wiki plugin.
type Wiki struct {
	ID        int64  `bson:"_id" json:"_id"`
	ProjectID int64  `bson:"project_id" json:"project_id"`
	Username  string `bson:"username,omitempty" json:"username,omitempty"`
	UID       int64  `bson:"uid" json:"uid"`
	EditUID   int64  `bson:"edit_uid" json:"edit_uid"`
	Desc      string `bson:"desc,omitempty" json:"desc,omitempty"`
	Markdown  string `bson:"markdown,omitempty" json:"markdown,omitempty"`
	AddTime   int64  `bson:"add_time" json:"add_time"`
	UpTime    int64  `bson:"up_time" json:"up_time"`
}
