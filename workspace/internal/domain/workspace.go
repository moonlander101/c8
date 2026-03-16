package domain

type Workspace struct {
	ID      string `json:"id" bson:"_id"`
	Name    string `json:"name" bson:"name"`
	OwnerID string `json:"owner_id" bson:"owner_id"`
}

type Member struct {
	UserID      string `json:"user_id" bson:"user_id"`
	WorkspaceID string `json:"workspace_id" bson:"workspace_id"`
	Role        string `json:"role" bson:"role"`
}
