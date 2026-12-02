package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

/**
 * Tests tab navigation forward wraps around.
 */
func TestUpdate_TabNavigationForward(t *testing.T) {
	tabs := []Tab{
		{Name: "Tab1", Content: "Content 1"},
		{Name: "Tab2", Content: "Content 2"},
		{Name: "Tab3", Content: "Content 3"},
	}

	m := NewModel(tabs)
	m.ready = true

	// Navigate forward
	updatedModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = updatedModel.(Model)
	if m.activeTab != 1 {
		t.Errorf("Expected activeTab 1, got %d", m.activeTab)
	}

	// Navigate forward again
	updatedModel, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = updatedModel.(Model)
	if m.activeTab != 2 {
		t.Errorf("Expected activeTab 2, got %d", m.activeTab)
	}

	// Should wrap around to 0
	updatedModel, _ = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = updatedModel.(Model)
	if m.activeTab != 0 {
		t.Errorf("Expected activeTab to wrap to 0, got %d", m.activeTab)
	}
}

/**
 * Tests tab navigation backward wraps around.
 */
func TestUpdate_TabNavigationBackward(t *testing.T) {
	tabs := []Tab{
		{Name: "Tab1", Content: "Content 1"},
		{Name: "Tab2", Content: "Content 2"},
	}

	m := NewModel(tabs)
	m.ready = true
	m.activeTab = 0

	// Navigate backward from 0 should wrap to last tab
	updatedModel, _ := m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	m = updatedModel.(Model)
	if m.activeTab != 1 {
		t.Errorf("Expected activeTab to wrap to 1, got %d", m.activeTab)
	}
}

/**
 * Tests quit command.
 */
func TestUpdate_Quit(t *testing.T) {
	m := NewModel([]Tab{})

	// Test 'q' key
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Error("Expected quit command, got nil")
	}

	// Test Ctrl+C
	_, cmd = m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})
	if cmd == nil {
		t.Error("Expected quit command for Ctrl+C, got nil")
	}
}

/**
 * Tests that ? opens and closes the key list, and esc closes it.
 */
func TestUpdate_HelpToggle(t *testing.T) {
	m := NewModel([]Tab{})

	press := func(m Model, k tea.KeyMsg) Model {
		updated, _ := m.Update(k)
		return updated.(Model)
	}
	question := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'?'}}

	m = press(m, question)
	if !m.helpOpen {
		t.Fatal("? should open the key list")
	}
	m = press(m, question)
	if m.helpOpen {
		t.Fatal("? should close the key list")
	}
	m = press(press(m, question), tea.KeyMsg{Type: tea.KeyEsc})
	if m.helpOpen {
		t.Fatal("esc should close the key list")
	}
}

/**
 * Tests that tab keys do nothing while the key list is open, and q still quits.
 */
func TestUpdate_HelpOpenBlocksNavigation(t *testing.T) {
	m := NewModel([]Tab{{Name: "A"}, {Name: "B"}})
	m.helpOpen = true

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = updated.(Model)
	if m.activeTab != 0 {
		t.Errorf("Tab should be ignored while the key list is open, activeTab = %d", m.activeTab)
	}

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Error("q should quit while the key list is open")
	}
}
