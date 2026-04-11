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
	return &GetWorkspaceResponse{
		ID:   workspace.ID,
		Name: workspace.Name,
		Metadata: map[string]string{
			"description":      workspace.Metadata.Description,
			"banner_id":        workspace.Metadata.BannerID,
			"icon_id":          workspace.Metadata.IconID,
			"background_color": workspace.Metadata.IconBackgroundColor,
		},
		OwnerID: workspace.OwnerID,
	}
}

func ToGetAllPublicWorkspacesResponse(workspace []*domain.Workspace) []*GetWorkspaceResponse {
	responses := make([]*GetWorkspaceResponse, len(workspace))
	for i, w := range workspace {
		responses[i] = &GetWorkspaceResponse{
			ID:   w.ID,
			Name: w.Name,
			Metadata: map[string]string{
				"description":      w.Metadata.Description,
				"banner_id":        w.Metadata.BannerID,
				"icon_id":          w.Metadata.IconID,
				"background_color": w.Metadata.IconBackgroundColor,
			},
			OwnerID: w.OwnerID,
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
