package domain

const (
	AccessPublic  = "public"
	AccessPrivate = "private"
)

type Workspace struct {
	ID       string            `json:"id" bson:"_id"`
	Name     string            `json:"name" bson:"name"`
	Metadata WorkSpaceMetadata `json:"metadata" bson:"metadata"`
	OwnerID  string            `json:"owner_id" bson:"owner_id"`
	Access   string            `json:"access" bson:"access"`
}

const (
	IconBuilding  = "urn:icon:building"
	IconSpark     = "urn:icon:spark"
	IconGlobe     = "urn:icon:globe"
	IconSuiteCase = "urn:icon:suitcase"
)

type WorkSpaceMetadata struct {
	Description         string `json:"description" bson:"description"`
	BannerURL           string `json:"banner_url" bson:"banner_url"`
	IconURL             string `json:"icon_url" bson:"icon_url"`
	IconBackgroundColor string `json:"background_color" bson:"background_color"`
}

const (
	RoleMember = "member"
	RoleOwner  = "owner"
)

type Member struct {
	UserID      string `json:"user_id" bson:"user_id"`
	WorkspaceID string `json:"workspace_id" bson:"workspace_id"`
	Role        string `json:"role" bson:"role"`
}
