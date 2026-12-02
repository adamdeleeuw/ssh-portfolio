package tui

import (
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// Force TrueColor support for consistent colors in Docker/SSH
func init() {
	lipgloss.SetColorProfile(termenv.TrueColor)
	// Also set COLORTERM env var to signal TrueColor support
	os.Setenv("COLORTERM", "truecolor")
}

// Monochrome palette, shared with the web page (web-portfolio/src/style.css).
// The background is left to the visitor's terminal.
const (
	ColorText   = "#bdbdbd" // Body text
	ColorStrong = "#ffffff" // Headings, keys
	ColorDim    = "#8a8a8a" // Running header, inactive tabs, status bar
	ColorBorder = "#404040" // Rule under the tab bar
	ColorRule   = "#262626" // Rule above the status bar
	colorInk    = "#000000" // Text on the active tab
)

var (
	dimStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorDim))

	textStyle = lipgloss.NewStyle().Foreground(lipgloss.Color(ColorText))

	strongStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(ColorStrong)).
			Bold(true)

	// Active tab is drawn in reverse video instead of an accent color
	activeTabStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color(colorInk)).
			Background(lipgloss.Color(ColorText)).
			Bold(true).
			Padding(0, 1)

	inactiveTabStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color(ColorDim)).
				Padding(0, 1)
)
