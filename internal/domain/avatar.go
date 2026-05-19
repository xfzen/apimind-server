package domain

// Avatar stores user avatar binary data or references.
type Avatar struct {
	ID       int64  `bson:"_id" json:"id"`
	UID      int64  `bson:"uid" json:"uid"`
	Basecode string `bson:"basecode,omitempty" json:"basecode,omitempty"`
	Type     string `bson:"type,omitempty" json:"type,omitempty"`
}
