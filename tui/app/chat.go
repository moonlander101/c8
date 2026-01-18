package app

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/bubbles/viewport"
	"github.com/charmbracelet/lipgloss"
)

type ChatScreen struct {
	server       *Server
	channel      *Channel
	messages     []Message
	messageInput string
	viewport     viewport.Model
	ready        bool
}

func NewChatScreen(server *Server, channel *Channel) ChatScreen {
	// Mock messages
	messages := []Message{
		{
			Author:  "Alice",
			Content: "Hey everyone! How's it going?",
			Time:    "10:23 AM",
		},
		{
			Author:  "Bob",
			Content: "Pretty good! Working on the new feature.",
			Time:    "10:24 AM",
		},
		{
			Author:  "Charlie",
			Content: "Nice! Let me know if you need any help.",
			Time:    "10:25 AM",
		},
		{
			Author:  "Alice",
			Content: "Thanks Charlie! I might take you up on that.",
			Time:    "10:26 AM",
		},
		{
			Author:  "Dave",
			Content: "Has anyone seen the latest updates?",
			Time:    "10:30 AM",
		},
		{
			Author:  "Bob",
			Content: "Yeah, looks great! The UI improvements are really nice.",
			Time:    "10:32 AM",
		},
	}

	vp := viewport.New(80, 20)
	vp.Style = lipgloss.NewStyle()

	return ChatScreen{
		server:       server,
		channel:      channel,
		messages:     messages,
		messageInput: "",
		viewport:     vp,
		ready:        false,
	}
}

func (c ChatScreen) Update(msg tea.Msg) (ChatScreen, tea.Cmd) {
	var cmd tea.Cmd
	
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if !c.ready {
			c.viewport = viewport.New(msg.Width-8, msg.Height-15)
			c.viewport.Style = lipgloss.NewStyle()
			c.ready = true
			c.updateViewportContent()
		} else {
			c.viewport.Width = msg.Width - 8
			c.viewport.Height = msg.Height - 15
			c.updateViewportContent()
		}
		
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			if c.messageInput == "" {
				// Go back to chat browser if no input
				return c, nil
			}
			// Clear input
			c.messageInput = ""
		case "enter":
			if c.messageInput != "" {
				// Send message
				newMsg := Message{
					Author:  "You",
					Content: c.messageInput,
					Time:    time.Now().Format("3:04 PM"),
				}
				c.messages = append(c.messages, newMsg)
				c.messageInput = ""
				c.updateViewportContent()
				c.viewport.GotoBottom()
			}
		case "ctrl+u":
			// Clear input
			c.messageInput = ""
		case "backspace":
			if len(c.messageInput) > 0 {
				c.messageInput = c.messageInput[:len(c.messageInput)-1]
			}
		case "up", "down", "pgup", "pgdown":
			// Let viewport handle scrolling
			c.viewport, cmd = c.viewport.Update(msg)
			return c, cmd
		default:
			// Handle regular character input
			if len(msg.String()) == 1 || msg.String() == "space" {
				if msg.String() == "space" {
					c.messageInput += " "
				} else {
					c.messageInput += msg.String()
				}
			}
		}
	}
	
	return c, cmd
}

func (c *ChatScreen) updateViewportContent() {
	var b strings.Builder
	
	for _, msg := range c.messages {
		author := authorStyle.Render(msg.Author)
		timestamp := timestampStyle.Render(msg.Time)
		content := messageStyle.Render(msg.Content)

		b.WriteString(fmt.Sprintf("%s %s\n", author, timestamp))
		b.WriteString(fmt.Sprintf("  %s\n\n", content))
	}
	
	c.viewport.SetContent(b.String())
}

func (c ChatScreen) View() string {
	var b strings.Builder

	// Header
	serverName := "Unknown Server"
	if c.server != nil {
		serverName = c.server.Name
	}
	channelName := "unknown"
	if c.channel != nil {
		channelName = c.channel.Name
	}

	header := titleStyle.Render(fmt.Sprintf("🏠 %s", serverName))
	header += "\n" + subtitleStyle.Render(fmt.Sprintf("# %s", channelName))
	b.WriteString(header)
	b.WriteString("\n")
	b.WriteString(strings.Repeat("─", 80))
	b.WriteString("\n\n")

	// Viewport with messages
	b.WriteString(c.viewport.View())
	b.WriteString("\n")
	
	b.WriteString(strings.Repeat("─", 80))
	b.WriteString("\n")

	// Input box
	inputPrompt := normalStyle.Bold(true).Render("Message: ")
	inputText := inputStyle.Render(c.messageInput + "▎")
	b.WriteString(inputPrompt)
	b.WriteString(inputText)
	b.WriteString("\n\n")

	// Help
	scrollPercent := fmt.Sprintf("%3.f%%", c.viewport.ScrollPercent()*100)
	help := fmt.Sprintf("type to chat • enter: send • ↑↓: scroll (%s) • pgup/pgdown: page • esc: back • ctrl+c: quit", scrollPercent)
	b.WriteString(helpStyle.Render(help))

	return lipgloss.NewStyle().Padding(2, 4).Render(b.String())
}
