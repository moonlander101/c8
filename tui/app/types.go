package app

// ViewState represents different screens in the application
type ViewState int

const (
	LoginView ViewState = iota
	ServerSelectionView
	ChatBrowserView
	ChatView
)

// Server represents a chat server
type Server struct {
	ID   string
	Name string
}

// Category represents a chat category
type Category struct {
	ID       string
	Name     string
	Channels []Channel
}

// Channel represents a text channel
type Channel struct {
	ID   string
	Name string
}

// Message represents a chat message
type Message struct {
	Author  string
	Content string
	Time    string
}
