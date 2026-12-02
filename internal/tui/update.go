package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

/**
 * Handles all user input and system events.
 * @param msg - Message from Bubble Tea (keypress, window resize, etc.)
 * @return Updated model and optional command
 * @effects Updates model state based on message type
 */
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "?":
			m.helpOpen = !m.helpOpen
			return m, nil
		}

		// While the key list is open, only ?, esc and q do anything
		if m.helpOpen {
			if msg.String() == "esc" {
				m.helpOpen = false
			}
			return m, nil
		}

		switch msg.String() {
		// Tab navigation
		case "tab", "l", "right":
			m.activeTab++
			if m.activeTab >= len(m.tabs) {
				m.activeTab = 0
			}
			m.updateViewportContent()

		case "shift+tab", "h", "left":
			m.activeTab--
			if m.activeTab < 0 {
				m.activeTab = len(m.tabs) - 1
			}
			m.updateViewportContent()

		// Scrolling
		case "j", "down", "k", "up":
			m.viewport, cmd = m.viewport.Update(msg)
			return m, cmd

		case "d", "ctrl+d":
			m.viewport.PageDown()

		case "u", "ctrl+u":
			m.viewport.PageUp()

		case "g":
			m.viewport.GotoTop()

		case "G":
			m.viewport.GotoBottom()
		}

	case tea.WindowSizeMsg:
		m.SetSize(msg.Width, msg.Height)
	}

	return m, cmd
}

/**
 * Updates viewport content when tab changes.
 * @effects Sets viewport content to current tab's content
 */
func (m *Model) updateViewportContent() {
	if m.activeTab >= 0 && m.activeTab < len(m.tabs) {
		m.viewport.SetContent(m.tabs[m.activeTab].Content)
		m.viewport.GotoTop()
	}
}
