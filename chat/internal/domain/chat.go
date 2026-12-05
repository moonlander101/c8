package domain

import "time"

type Category struct {
	ID        string
	Name      string
	Icon      string
	CreatedAt time.Time
	ServerID  string
}

type CategoryWithChannels struct {
	Category
	Channels []Channel
}

const (
	ChannelTypeText  = "text"
	ChannelTypeVoice = "voice"
)

type Channel struct {
	ID         string
	CategoryID string
	Name       string
	Type       string
	CreatedAt  time.Time
}

const (
	MessageTypeText  = "text"
	MessageTypeImage = "image"
)

var AllowedImageTypes = map[string]bool{
	".png":  true,
	".jpg":  true,
	".gif":  true,
	".webp": true,
}

type Message struct {
	ID        string
	CreatedAt time.Time
	UserID    string
	TypeOf    string
	Content   string
	ChannelID string
	Reactions map[string]int
}

type MessageWithUser struct {
	Message
	User       User
	MyReaction *string
}

const (
	ReactionThumbsUp   = "👍"
	ReactionHeart      = "❤️"
	ReactionLaugh      = "😂"
	ReactionCelebrate  = "🎉"
	ReactionSurprised  = "😮"
	ReactionThumbsDown = "👎"

	ReactionOperationAdd    = "add"
	ReactionOperationRemove = "remove"
)

var AllowedReactions = map[string]bool{
	ReactionThumbsUp:   true,
	ReactionHeart:      true,
	ReactionLaugh:      true,
	ReactionCelebrate:  true,
	ReactionSurprised:  true,
	ReactionThumbsDown: true,
}

type MessageReaction struct {
	ID         string
	MessageID  string
	ChannelID  string
	UserID     string
	ReactionID string
	CreatedAt  time.Time
}

type ReactionChange struct {
	Changed            bool
	PreviousReactionID string
	CurrentReactionID  string
}

type ReactionCursor struct {
	CreatedAt time.Time
	ID        string
}

type ReactionUser struct {
	User
	RecordID  string
	ReactedAt time.Time
}

type User struct {
	ID          string
	WorkspaceID string
	Username    string
	RoleID      string
}

const (
	DefaultRoleKey  = "default"
	DefaultRoleName = "Member"
)
