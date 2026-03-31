package web

import "encoding/json"

type AddMemberRequest struct {
	WorkspaceID string  `json:"workspace_id"`
	UserID      string  `json:"user_id"`
	Role        *string `json:"role"`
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
