package domain

// Doc stores workspace-level and project-level Markdown documents.
type Doc struct {
	ID          int64    `bson:"_id" json:"id"`
	WorkspaceID int64    `bson:"workspace_id" json:"workspace_id"`
	ProjectID   int64    `bson:"project_id" json:"project_id"`
	ParentID    int64    `bson:"parent_id" json:"parent_id"`
	Title       string   `bson:"title" json:"title"`
	Slug        string   `bson:"slug,omitempty" json:"slug,omitempty"`
	ContentMD   string   `bson:"content_md" json:"content_md"`
	DocType     string   `bson:"doc_type,omitempty" json:"doc_type,omitempty"`
	Tags        []string `bson:"tags,omitempty" json:"tags,omitempty"`
	Sort        int64    `bson:"sort" json:"sort"`
	CreatedBy   int64    `bson:"created_by" json:"created_by"`
	UpdatedBy   int64    `bson:"updated_by" json:"updated_by"`
	CreatedAt   int64    `bson:"created_at" json:"created_at"`
	UpdatedAt   int64    `bson:"updated_at" json:"updated_at"`
	DeletedAt   int64    `bson:"deleted_at,omitempty" json:"deleted_at,omitempty"`
}
