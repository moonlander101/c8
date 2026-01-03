package web_server

type ChatChannel struct {
	ID   string
	Name string
}

type SendMessageRequest struct {
	ChannelID string `json:"channel_id"`
	TypeOf    string `json:"type"`
	Content   string `json:"content"`
}

type SuccessResponse struct {
	Message string `json:"message"`
}
