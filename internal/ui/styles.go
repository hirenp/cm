package ui

import (
	"github.com/charmbracelet/lipgloss"
)

var (
	// Colors
	primaryColor   = lipgloss.Color("#7C3AED")
	secondaryColor = lipgloss.Color("#64748B")
	successColor   = lipgloss.Color("#22C55E")
	warningColor   = lipgloss.Color("#EAB308")
	errorColor     = lipgloss.Color("#EF4444")
	textColor      = lipgloss.Color("#F8FAFC")
	mutedColor     = lipgloss.Color("#94A3B8")
	borderColor    = lipgloss.Color("#334155")

	// Title style
	TitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(primaryColor).
			MarginBottom(1)

	// Header row style
	HeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(mutedColor).
			BorderBottom(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(borderColor)

	// Selected row style
	SelectedStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(textColor).
			Background(lipgloss.Color("#1E293B"))

	// Normal row style
	NormalStyle = lipgloss.NewStyle().
			Foreground(textColor)

	// Running indicator
	RunningStyle = lipgloss.NewStyle().
			Foreground(successColor)

	// Stopped indicator
	StoppedStyle = lipgloss.NewStyle().
			Foreground(mutedColor)

	// Branch style
	BranchStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#38BDF8"))

	// Activity style
	ActivityStyle = lipgloss.NewStyle().
			Foreground(mutedColor)

	// Detail pane style
	DetailStyle = lipgloss.NewStyle().
			BorderTop(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(borderColor).
			Padding(0, 1).
			MarginTop(1)

	// Help style
	HelpStyle = lipgloss.NewStyle().
			Foreground(mutedColor).
			MarginTop(1)

	// Box style for main container
	BoxStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(borderColor).
			Padding(1, 2)

	// Filter label style
	FilterLabelStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(primaryColor)

	// Filter input style
	FilterInputStyle = lipgloss.NewStyle().
				Foreground(textColor)

	// Status message style
	StatusStyle = lipgloss.NewStyle().
			Foreground(successColor).
			MarginTop(1)
)
