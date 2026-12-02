package tui

import (
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
)

/**
 * Represents a single tab in the portfolio.
 */
type Tab struct {
	Name    string
	Content string
}

// Layout: columns of padding on each side, and the rows the chrome takes up.
// Top: margin, running header, gap, tab bar, rule, gap (6).
// Bottom: rule, status bar (2).
const (
	padX         = 2
	chromeHeight = 8
)

/**
 * Main Bubble Tea model holding application state.
 */
type Model struct {
	activeTab int            // Current tab index
	tabs      []Tab          // All tabs
	viewport  viewport.Model // Scrollable content area
	width     int            // Terminal width
	height    int            // Terminal height
	ready     bool           // Whether the size is known
	helpOpen  bool           // Key list shown in place of the content
}

/**
 * Creates a new TUI model with default state.
 * @param tabs - List of tabs to display
 * @return Initialized Model
 */
func NewModel(tabs []Tab) Model {
	vp := viewport.New(80, 20)
	vp.MouseWheelEnabled = false // SSH doesn't support mouse

	m := Model{
		tabs:     tabs,
		viewport: vp,
	}
	m.updateViewportContent()
	return m
}

/**
 * Initializes the Bubble Tea program.
 * @return No initial command
 */
func (m Model) Init() tea.Cmd {
	return nil
}

/**
 * Sets the window size and lays out the viewport.
 * This should be called before starting the Bubble Tea program.
 * @param width - Terminal width
 * @param height - Terminal height
 */
func (m *Model) SetSize(width, height int) {
	m.width = width
	m.height = height
	m.ready = true

	m.viewport.Width = max(width-2*padX, 0)
	m.viewport.Height = max(height-chromeHeight, 1)
	m.viewport.SetYOffset(m.viewport.YOffset) // clamp after a resize
}

/**
 * Width available inside the side padding.
 * @return Inner width in columns
 */
func (m Model) innerWidth() int {
	return max(m.width-2*padX, 0)
}
