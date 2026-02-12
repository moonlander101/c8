package web_server

type ChatChannel struct {
	ID   string
	Name string
}

type SendMessageRequest struct {
	CatagoryID string `json:"catagory_id"`
	ChannelID  string `json:"channel_id"`
	TypeOf     string `json:"type"`
	Content    string `json:"content"`
}

type SuccessResponse struct {
	Message string `json:"message"`
}

type GrantRevokeChannelPermissionRequest struct {
	UserID       string `json:"user_id"`
	ChannelID    string `json:"channel_id"`
	PermissionID string `json:"permission_id"`
}

type GrantRevokeCategoryPermissionRequest struct {
	UserID       string `json:"user_id"`
	CategoryID   string `json:"category_id"`
	PermissionID string `json:"permission_id"`
}

type WebSocketConnectionRequest struct {
	Ticket string `json:"ticket"`
}
