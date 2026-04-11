package web

import (
	"encoding/json"

	"github.com/moonlander101/c8-workspace/internal/domain"
)

type AddMemberRequest struct {
	WorkspaceID string  `json:"workspace_id"`
	UserID      string  `json:"user_id"`
	Role        *string `json:"role"`
}

type GetWorkspaceResponse struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Metadata map[string]string `json:"metadata"`
	OwnerID  string            `json:"owner_id"`
}

func ToGetWorkspaceResponse(workspace *domain.Workspace) *GetWorkspaceResponse {
	metadata := map[string]string{
		"description": workspace.Metadata.Description,
		"icon_ref":    workspace.Metadata.IconRef,
		"icon_type":   workspace.Metadata.IconType,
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
	}
}

func ToGetAllPublicWorkspacesResponse(workspace []*domain.Workspace) []*GetWorkspaceResponse {
	responses := make([]*GetWorkspaceResponse, len(workspace))
	for i, w := range workspace {
		metadata := map[string]string{
			"description": w.Metadata.Description,
			"icon_ref":    w.Metadata.IconRef,
			"icon_type":   w.Metadata.IconType,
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
		}
	}

	return responses
}

type ErrorResponse struct {
	Response []byte
	Code     int
}

func GenericResponsePayload(msg string, code int) ErrorResponse {
	payload, _ := json.Marshal(map[string]string{
		"message": msg,
	})

	return ErrorResponse{
		Response: payload,
		Code:     code,
	}
}
