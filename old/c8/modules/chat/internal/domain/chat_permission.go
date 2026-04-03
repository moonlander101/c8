package domain

const (
	ChannelPermissionView        = "channel:view"
	ChannelPermissionSendMessage = "channel:send_message"
	ChannelPermissionAll         = "channel:all"
	ChannelPermissionManage      = "channel:manage"

	CatagoryPermissionView          = "catagory:view"
	CatagoryPermissionSendMessage   = "catagory:send_message"
	CatagoryPermissionCreateChannel = "catagory:create_channel"
	CatagoryPermissionAll           = "catagory:all"
	CatagoryPermissionManage        = "catagory:manage"
)

type ChannelPermission struct {
	ID         string
	UserID     string
	ChannelID  string
	Permission string
	RoleID     string
}

type CatagoryPermission struct {
	ID         string
	UserID     string
	CatagoryID string
	Permission string
	RoleID     string
}
