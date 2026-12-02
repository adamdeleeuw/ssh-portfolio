package tui

import (
	"testing"
)

/**
 * Tests model initialization with default values.
 */
func TestNewModel(t *testing.T) {
	tabs := []Tab{
		{Name: "Tab1", Content: "Content 1"},
		{Name: "Tab2", Content: "Content 2"},
	}

	m := NewModel(tabs)

	if m.activeTab != 0 {
		t.Errorf("Expected activeTab 0, got %d", m.activeTab)
	}

	if len(m.tabs) != 2 {
		t.Errorf("Expected 2 tabs, got %d", len(m.tabs))
	}

	if m.helpOpen {
		t.Error("Expected key list to start closed")
	}
}
