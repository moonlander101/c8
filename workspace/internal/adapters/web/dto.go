package web

import (
	"encoding/json"

	"github.com/moonlander101/c8-workspace/internal/domain"
)

func ensureSlice(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

type AddMemberRequest struct {
	WorkspaceID string  `json:"workspace_id"`
	UserID      string  `json:"user_id"`
	Role        *string `json:"role"`
}

type GetWorkspaceResponse struct {
	ID       string         `json:"id"`
	Name     string         `json:"name"`
	Metadata map[string]any `json:"metadata"`
	OwnerID  string         `json:"owner_id"`
	Access   string         `json:"access"`
}

func ToGetWorkspaceResponse(workspace *domain.Workspace, iconURLs map[string]string) *GetWorkspaceResponse {
	iconRef := workspace.Metadata.IconRef
	if workspace.Metadata.IconType == domain.IconTypeUpload {
		if url, ok := iconURLs[iconRef]; ok {
			iconRef = url
		}
	}

	metadata := map[string]any{
		"description": workspace.Metadata.Description,
		"icon_ref":    iconRef,
		"icon_type":   workspace.Metadata.IconType,
		"categories":  ensureSlice(workspace.Metadata.Categories),
	}
	if workspace.Metadata.BannerID != "" {
		metadata["banner_id"] = workspace.Metadata.BannerID
	}
	if workspace.Metadata.IconType == domain.IconTypePreset {
		metadata["background_color"] = workspace.Metadata.IconBackgroundColor
	}
	return &GetWorkspaceResponse{
		ID:       workspace.ID,
		Name:     workspace.Name,
		Metadata: metadata,
		OwnerID:  workspace.OwnerID,
		Access:   workspace.Access,
	}
}

func ToGetAllPublicWorkspacesResponse(workspaces []*domain.Workspace, iconURLs map[string]string) []*GetWorkspaceResponse {
	responses := make([]*GetWorkspaceResponse, len(workspaces))
	for i, w := range workspaces {
		iconRef := w.Metadata.IconRef
		if w.Metadata.IconType == domain.IconTypeUpload {
			if url, ok := iconURLs[iconRef]; ok {
				iconRef = url
			}
		}

		metadata := map[string]any{
			"description": w.Metadata.Description,
			"icon_ref":    iconRef,
			"icon_type":   w.Metadata.IconType,
			"categories":  ensureSlice(w.Metadata.Categories),
		}
		if w.Metadata.BannerID != "" {
			metadata["banner_id"] = w.Metadata.BannerID
		}
		if w.Metadata.IconType == domain.IconTypePreset {
			metadata["background_color"] = w.Metadata.IconBackgroundColor
		}
		responses[i] = &GetWorkspaceResponse{
			ID:       w.ID,
			Name:     w.Name,
			Metadata: metadata,
			OwnerID:  w.OwnerID,
			Access:   w.Access,
		}
	}

	return responses
}

type GenericResponse struct {
	Response []byte
	Code     int
}

type WorkspaceDetailsResponse struct {
	ID        string `json:"id"`
	BannerRef string `json:"banner_ref"`
}

type WorkspaceSettingsResponse struct {
	Workspace *GetWorkspaceResponse `json:"workspace"`
	BannerRef string                `json:"banner_ref"`
}

type WorkspaceProvisioningResponse struct {
	ID                 string        `json:"id"`
	ProvisioningStatus domain.Status `json:"provisioning_status"`
	StatusURL          string        `json:"status_url,omitempty"`
}

type MembershipResponse struct {
	IsMember bool `json:"is_member"`
}

func NewGenericResponse(msg string, code string, httpCode int) GenericResponse {
	payload, _ := json.Marshal(map[string]string{
		"code":    code,
		"message": msg,
	})

	return GenericResponse{
		Response: payload,
		Code:     httpCode,
	}
}
