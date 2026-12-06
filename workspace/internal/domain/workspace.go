package domain

import "strings"

const (
	AccessPublic  = "public"
	AccessPrivate = "private"
)

type Workspace struct {
	ID                 string            `json:"id" bson:"_id"`
	Name               string            `json:"name" bson:"name"`
	Metadata           WorkSpaceMetadata `json:"metadata" bson:"metadata"`
	OwnerID            string            `json:"owner_id" bson:"owner_id"`
	Access             string            `json:"access" bson:"access"`
	ProvisioningStatus Status            `json:"-" bson:"provisioning_status,omitempty"`
}

func NewPendingWorkspace(id, name, ownerID, access string) (*Workspace, error) {
	if strings.TrimSpace(name) == "" || strings.TrimSpace(ownerID) == "" {
		return nil, ErrNameRequired
	}
	if err := ValidateWorkspaceAccess(access); err != nil {
		return nil, err
	}
	return &Workspace{
		ID:                 id,
		Name:               name,
		OwnerID:            ownerID,
		Access:             access,
		ProvisioningStatus: StatusPending,
	}, nil
}

func ValidateWorkspaceAccess(access string) error {
	if access != AccessPublic && access != AccessPrivate {
		return ErrInvalidAccess
	}
	return nil
}

const (
	IconTypeUpload = "upload"
	IconTypePreset = "preset"
)

const (
	IconBuilding  = "urn:icon:building"
	IconSpark     = "urn:icon:spark"
	IconGlobe     = "urn:icon:globe"
	IconSuiteCase = "urn:icon:suitcase"
	IconCode      = "urn:icon:code"
	IconRocket    = "urn:icon:rocket"
	IconStar      = "urn:icon:star"
	IconHeart     = "urn:icon:heart"
	IconCpu       = "urn:icon:cpu"
	IconDatabase  = "urn:icon:database"
	IconCloud     = "urn:icon:cloud"
	IconBook      = "urn:icon:book"
	IconBox       = "urn:icon:box"
	IconCamera    = "urn:icon:camera"
	IconCompass   = "urn:icon:compass"
	IconFlag      = "urn:icon:flag"
	IconFlame     = "urn:icon:flame"
	IconGamepad   = "urn:icon:gamepad"
	IconGhost     = "urn:icon:ghost"
	IconHexagon   = "urn:icon:hexagon"
	IconLaptop    = "urn:icon:laptop"
	IconLeaf      = "urn:icon:leaf"
	IconLightbulb = "urn:icon:lightbulb"
	IconPalette   = "urn:icon:palette"
	IconPuzzle    = "urn:icon:puzzle"
	IconShield    = "urn:icon:shield"
	IconTarget    = "urn:icon:target"
	IconTerminal  = "urn:icon:terminal"
	IconUmbrella  = "urn:icon:umbrella"
)

var ValidIcons = map[string]bool{
	IconBuilding:  true,
	IconSpark:     true,
	IconGlobe:     true,
	IconSuiteCase: true,
	IconCode:      true,
	IconRocket:    true,
	IconStar:      true,
	IconHeart:     true,
	IconCpu:       true,
	IconDatabase:  true,
	IconCloud:     true,
	IconBook:      true,
	IconBox:       true,
	IconCamera:    true,
	IconCompass:   true,
	IconFlag:      true,
	IconFlame:     true,
	IconGamepad:   true,
	IconGhost:     true,
	IconHexagon:   true,
	IconLaptop:    true,
	IconLeaf:      true,
	IconLightbulb: true,
	IconPalette:   true,
	IconPuzzle:    true,
	IconShield:    true,
	IconTarget:    true,
	IconTerminal:  true,
	IconUmbrella:  true,
}

func IsValidIcon(urn string) bool {
	return ValidIcons[urn]
}

func ValidateWorkspaceIcon(hasUpload bool, presetURN string, hasBackgroundColor bool) error {
	switch {
	case hasUpload && presetURN != "":
		return ErrIconMutuallyExclusive
	case hasBackgroundColor && presetURN == "":
		return ErrIconColorNeedsPreset
	case !hasUpload && presetURN == "":
		return ErrIconRequired
	case presetURN != "" && !IsValidIcon(presetURN):
		return ErrInvalidIconURN
	default:
		return nil
	}
}

type WorkSpaceMetadata struct {
	Description         string   `json:"description" bson:"description"`
	BannerID            string   `json:"banner_id" bson:"banner_id"`
	IconRef             string   `json:"icon_ref" bson:"icon_ref"`
	IconType            string   `json:"icon_type" bson:"icon_type"`
	IconBackgroundColor string   `json:"background_color" bson:"background_color"`
	Categories          []string `json:"categories" bson:"categories"`
}

// WorkspaceSettingsChanges includes only fields supplied by the edit.
// An empty description or banner ID clears that field.
type WorkspaceSettingsChanges struct {
	Description *string
	Access      *string
	BannerID    *string
	Icon        *WorkspaceIcon
}

type WorkspaceIcon struct {
	Ref             string
	Type            string
	BackgroundColor string
}

const (
	RoleMember = "member"
	RoleOwner  = "owner"
)

var AllowedImageTypes = map[string]bool{
	".png": true,
	".jpg": true,
}

type Member struct {
	UserID      string `json:"user_id"`
	WorkspaceID string `json:"workspace_id"`
	Role        string `json:"role"`
	Status      Status `json:"-"`
}

type Status string

const (
	StatusPending Status = "pending"
	StatusActive  Status = "active"
	StatusFailed  Status = "failed"
)

func (s Status) IsActive() bool {
	return s == StatusActive || s == ""
}

func (m *Member) IsActive() bool {
	return m != nil && m.Status.IsActive()
}
