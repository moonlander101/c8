package domain

const (
	ChannelPermissionView        = "channel:view"
	ChannelPermissionSendMessage = "channel:send_message"
	ChannelPermissionAll         = "channel:all"

	CatagoryPermissionView          = "catagory:view"
	CatagoryPermissionSendMessage   = "catagory:send_message"
	CatagoryPermissionCreateChannel = "catagory:create_channel"
	CatagoryPermissionAll           = "catagory:all"
)

type ChannelPermission struct {
	UserID     string
	ChannelID  string
	Permission string
}

type CatagoryPermission struct {
	UserID     string
	CatagoryID string
	Permission string
}
