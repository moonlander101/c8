package app

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type ServerSelectionScreen struct {
	servers       []Server
	cursor        int
	selected      bool
	selectedIndex int
}

func NewServerSelectionScreen() ServerSelectionScreen {
	// Mock servers for demonstration
	servers := []Server{
		{ID: "1", Name: "General Community"},
		{ID: "2", Name: "Gaming Hub"},
		{ID: "3", Name: "Development Team"},
		{ID: "4", Name: "Music Lovers"},
		{ID: "5", Name: "Art & Design"},
	}

	return ServerSelectionScreen{
		servers: servers,
		cursor:  0,
	}
}

func (s ServerSelectionScreen) Update(msg tea.Msg) (ServerSelectionScreen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if s.cursor > 0 {
				s.cursor--
			}
		case "down", "j":
			if s.cursor < len(s.servers)-1 {
				s.cursor++
			}
		case "enter", " ":
			s.selected = true
			s.selectedIndex = s.cursor
		}
	}
	return s, nil
}

func (s ServerSelectionScreen) View() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("📡 Select a Server"))
	b.WriteString("\n\n")

	for i, server := range s.servers {
		cursor := "  "
		style := normalStyle

		if s.cursor == i {
			cursor = cursorStyle.Render("▶ ")
			style = selectedStyle
		}

		b.WriteString(fmt.Sprintf("%s%s\n", cursor, style.Render(server.Name)))
	}

	b.WriteString("\n")
	b.WriteString(helpStyle.Render("↑/k ↓/j: navigate • enter/space: select • ctrl+c: quit"))

	return lipgloss.NewStyle().Padding(2, 4).Render(b.String())
}

func (s ServerSelectionScreen) GetSelectedServer() *Server {
	if s.selected && s.selectedIndex >= 0 && s.selectedIndex < len(s.servers) {
		return &s.servers[s.selectedIndex]
	}
	return nil
}
