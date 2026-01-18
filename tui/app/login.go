package app

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type LoginScreen struct {
	username      string
	password      string
	focusedField  int // 0 for username, 1 for password
	error         string
	authenticated bool
}

func NewLoginScreen() LoginScreen {
	return LoginScreen{
		username:     "",
		password:     "",
		focusedField: 0,
	}
}

func (l LoginScreen) Update(msg tea.Msg) (LoginScreen, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "tab", "down":
			l.focusedField = (l.focusedField + 1) % 2
		case "shift+tab", "up":
			l.focusedField = (l.focusedField - 1 + 2) % 2
		case "enter":
			return l.attemptLogin()
		case "backspace":
			if l.focusedField == 0 && len(l.username) > 0 {
				l.username = l.username[:len(l.username)-1]
			} else if l.focusedField == 1 && len(l.password) > 0 {
				l.password = l.password[:len(l.password)-1]
			}
		default:
			// Handle regular character input
			if len(msg.String()) == 1 {
				if l.focusedField == 0 {
					l.username += msg.String()
				} else {
					l.password += msg.String()
				}
			}
		}
	}
	return l, nil
}

func (l LoginScreen) attemptLogin() (LoginScreen, tea.Cmd) {
	// Simple validation
	if l.username == "" {
		l.error = "Username cannot be empty"
		return l, nil
	}
	if l.password == "" {
		l.error = "Password cannot be empty"
		return l, nil
	}

	// For demo purposes, accept any non-empty credentials
	l.authenticated = true
	l.error = ""
	return l, nil
}

func (l LoginScreen) View() string {
	var s strings.Builder

	s.WriteString(titleStyle.Render("🚀 Chat Application"))
	s.WriteString("\n\n")
	s.WriteString(subtitleStyle.Render("Login to continue"))
	s.WriteString("\n\n")

	// Username field
	cursor := " "
	if l.focusedField == 0 {
		cursor = cursorStyle.Render(">")
		s.WriteString(cursor + " ")
		s.WriteString(normalStyle.Bold(true).Render("Username: "))
		s.WriteString(inputStyle.Render(l.username + "▎"))
	} else {
		s.WriteString(cursor + " ")
		s.WriteString(normalStyle.Render("Username: "))
		s.WriteString(dimStyle.Render(l.username))
	}
	s.WriteString("\n")

	// Password field
	cursor = " "
	if l.focusedField == 1 {
		cursor = cursorStyle.Render(">")
		s.WriteString(cursor + " ")
		s.WriteString(normalStyle.Bold(true).Render("Password: "))
		s.WriteString(inputStyle.Render(strings.Repeat("*", len(l.password)) + "▎"))
	} else {
		s.WriteString(cursor + " ")
		s.WriteString(normalStyle.Render("Password: "))
		s.WriteString(dimStyle.Render(strings.Repeat("*", len(l.password))))
	}
	s.WriteString("\n\n")

	// Error message
	if l.error != "" {
		s.WriteString(errorStyle.Render("⚠ " + l.error))
		s.WriteString("\n\n")
	}

	// Help text
	s.WriteString(helpStyle.Render("tab/shift+tab: switch field • enter: login • ctrl+c: quit"))

	return lipgloss.NewStyle().Padding(2, 4).Render(s.String())
}
