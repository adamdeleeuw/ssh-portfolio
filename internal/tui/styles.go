package tui

import (
	"os"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
)

// The server runs without a terminal (Docker, SSH), so lipgloss would detect
// the ASCII profile and drop every escape code, bold and faint included.
// Force a profile so text styles reach the visitor.
func init() {
	lipgloss.SetColorProfile(termenv.TrueColor)
	os.Setenv("COLORTERM", "truecolor")
}

// No colors on purpose: everything is drawn with text attributes (bold,
// faint, reverse) on the terminal's own foreground, so the UI reads the same
// on light and dark themes. view_test.go fails if a color creeps back in.
var (
	// Running header, status bar, inactive tabs, rules
	dimStyle = lipgloss.NewStyle().Faint(true)

	// Headings, keys in the key list
	strongStyle = lipgloss.NewStyle().Bold(true)

	activeTabStyle = lipgloss.NewStyle().
			Reverse(true).
			Bold(true).
			Padding(0, 1)

	inactiveTabStyle = lipgloss.NewStyle().
				Faint(true).
				Padding(0, 1)
)
