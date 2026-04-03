package app

import (
	tea "github.com/charmbracelet/bubbletea"
)

type Model struct {
	currentView       ViewState
	loginScreen       LoginScreen
	serverScreen      ServerSelectionScreen
	chatBrowserScreen ChatBrowserScreen
	chatScreen        ChatScreen
	selectedServer    *Server
	selectedChannel   *Channel
}

func InitialModel() Model {
	return Model{
		currentView:  LoginView,
		loginScreen:  NewLoginScreen(),
		serverScreen: NewServerSelectionScreen(),
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Global quit
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
	}

	// Route updates to the appropriate screen
	switch m.currentView {
	case LoginView:
		var cmd tea.Cmd
		m.loginScreen, cmd = m.loginScreen.Update(msg)

		// Check if login was successful
		if m.loginScreen.authenticated {
			m.currentView = ServerSelectionView
		}

		return m, cmd

	case ServerSelectionView:
		var cmd tea.Cmd
		m.serverScreen, cmd = m.serverScreen.Update(msg)

		// Check if a server was selected
		if selectedServer := m.serverScreen.GetSelectedServer(); selectedServer != nil {
			m.selectedServer = selectedServer
			m.chatBrowserScreen = NewChatBrowserScreen(selectedServer)
			m.currentView = ChatBrowserView
		}

		return m, cmd

	case ChatBrowserView:
		// Handle escape to go back
		if keyMsg, ok := msg.(tea.KeyMsg); ok {
			if keyMsg.String() == "esc" || keyMsg.String() == "backspace" {
				m.currentView = ServerSelectionView
				m.serverScreen = NewServerSelectionScreen()
				return m, nil
			}
		}

		var cmd tea.Cmd
		m.chatBrowserScreen, cmd = m.chatBrowserScreen.Update(msg)

		// Check if a channel was selected
		if selectedChannel := m.chatBrowserScreen.GetSelectedChannel(); selectedChannel != nil {
			m.selectedChannel = selectedChannel
			m.chatScreen = NewChatScreen(m.selectedServer, selectedChannel)
			m.currentView = ChatView
		}

		return m, cmd

	case ChatView:
		// Handle escape to go back
		if keyMsg, ok := msg.(tea.KeyMsg); ok {
			if keyMsg.String() == "esc" {
				if m.chatScreen.messageInput == "" {
					m.currentView = ChatBrowserView
					m.chatBrowserScreen = NewChatBrowserScreen(m.selectedServer)
					return m, nil
				}
			}
		}

		var cmd tea.Cmd
		m.chatScreen, cmd = m.chatScreen.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m Model) View() string {
	switch m.currentView {
	case LoginView:
		return m.loginScreen.View()
	case ServerSelectionView:
		return m.serverScreen.View()
	case ChatBrowserView:
		return m.chatBrowserScreen.View()
	case ChatView:
		return m.chatScreen.View()
	default:
		return "Unknown view"
	}
}
