package app

import "github.com/charmbracelet/lipgloss"

var (
	// Color palette
	primaryColor   = lipgloss.Color("63")  // blue
	secondaryColor = lipgloss.Color("170") // purple
	accentColor    = lipgloss.Color("42")  // green
	textColor      = lipgloss.Color("252") // light gray
	dimColor       = lipgloss.Color("240") // dim gray
	errorColor     = lipgloss.Color("196") // red

	// Styles
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(primaryColor).
			MarginTop(1).
			MarginBottom(1)

	subtitleStyle = lipgloss.NewStyle().
			Foreground(secondaryColor).
			MarginBottom(1)

	selectedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(accentColor).
			Background(lipgloss.Color("235"))

	normalStyle = lipgloss.NewStyle().
			Foreground(textColor)

	dimStyle = lipgloss.NewStyle().
			Foreground(dimColor)

	errorStyle = lipgloss.NewStyle().
			Foreground(errorColor).
			Bold(true)

	cursorStyle = lipgloss.NewStyle().
			Foreground(accentColor).
			Bold(true)

	inputStyle = lipgloss.NewStyle().
			Foreground(textColor).
			Background(lipgloss.Color("235")).
			Padding(0, 1)

	helpStyle = lipgloss.NewStyle().
			Foreground(dimColor).
			MarginTop(1)

	boxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(primaryColor).
			Padding(1, 2)

	messageStyle = lipgloss.NewStyle().
			Foreground(textColor).
			MarginBottom(0)

	authorStyle = lipgloss.NewStyle().
			Foreground(secondaryColor).
			Bold(true)

	timestampStyle = lipgloss.NewStyle().
			Foreground(dimColor)
)
