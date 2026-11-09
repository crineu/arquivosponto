package main

import (
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/lipgloss"
)

// Charm-inspired color palette
const (
	ColorPrimary = "#22C36B" // Green - installed, accents
	ColorWarning = "#FF9F1C" // Orange - outdated, output title
	ColorMuted   = "#5C5C5C" // Dark gray - not installed
	ColorSubtle  = "#A0A0A0" // Light gray - help/output text
	ColorTitleFg = "#F0F0F0"
	ColorTitleBg = "#1A5C3A"
)

var (
	titleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorTitleFg)).
			Background(lipgloss.Color(ColorTitleBg)).
			Padding(0, 2)

	// Unselected rows are indented to line up with the "▶ " of the selected row.
	itemStyle         = lipgloss.NewStyle().PaddingLeft(4)
	selectedItemStyle = lipgloss.NewStyle().
				PaddingLeft(2).
				Background(lipgloss.Color(ColorPrimary)).
				Foreground(lipgloss.Color("#000000"))

	statusStyles = map[Status]lipgloss.Style{
		Installed:    itemStyle.Foreground(lipgloss.Color(ColorPrimary)),
		Outdated:     itemStyle.Foreground(lipgloss.Color(ColorWarning)),
		NotInstalled: itemStyle.Foreground(lipgloss.Color(ColorMuted)),
	}

	paginationStyle = list.DefaultStyles().PaginationStyle.PaddingLeft(4)

	keyHelpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorSubtle)).
			PaddingLeft(2)

	quitTextStyle = lipgloss.NewStyle().
			Margin(1, 0, 2, 4).
			Foreground(lipgloss.Color(ColorSubtle))

	outputTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color(ColorWarning))

	outputTextStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorSubtle))

	borderStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color(ColorPrimary)).
			PaddingRight(2)
)
