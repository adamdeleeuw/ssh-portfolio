package tui

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

/**
 * Builds a sized model with one long tab and one short tab.
 */
func sizedModel(width, height int) Model {
	long := strings.Repeat("line\n", 100)
	m := NewModel([]Tab{{Name: "Long", Content: long}, {Name: "Short", Content: "hi"}})
	m.SetSize(width, height)
	return m
}

/**
 * Tests that the whole UI fills the terminal exactly, with and without the
 * key list, so nothing scrolls off or leaves a gap.
 */
func TestView_FitsTerminal(t *testing.T) {
	for _, size := range [][2]int{{80, 24}, {100, 30}, {120, 50}} {
		for _, help := range []bool{false, true} {
			m := sizedModel(size[0], size[1])
			m.helpOpen = help
			lines := strings.Split(m.View(), "\n")
			if len(lines) != size[1] {
				t.Errorf("%dx%d help=%v: got %d lines, want %d", size[0], size[1], help, len(lines), size[1])
			}
			for i, l := range lines {
				if w := ansi.StringWidth(l); w > size[0] {
					t.Errorf("%dx%d help=%v: line %d is %d columns wide", size[0], size[1], help, i, w)
				}
			}
		}
	}
}

/**
 * Tests the running header drops its middle title on narrow terminals.
 */
func TestView_HeaderNarrow(t *testing.T) {
	if h := ansi.Strip(sizedModel(100, 30).renderHeader()); !strings.Contains(h, "Portfolio Manual") {
		t.Errorf("wide header should have the title: %q", h)
	}
	if h := ansi.Strip(sizedModel(30, 24).renderHeader()); strings.Contains(h, "Portfolio Manual") {
		t.Errorf("narrow header should drop the title: %q", h)
	}
}

/**
 * Tests the status bar shows the scroll position only when content scrolls.
 */
func TestView_StatusScrollPosition(t *testing.T) {
	m := sizedModel(80, 24)
	if s := ansi.Strip(m.renderStatusBar()); !strings.Contains(s, "Top") {
		t.Errorf("long tab at top should say Top: %q", s)
	}
	m.viewport.GotoBottom()
	if s := ansi.Strip(m.renderStatusBar()); !strings.Contains(s, "Bot") {
		t.Errorf("long tab at bottom should say Bot: %q", s)
	}
	m.activeTab = 1
	m.updateViewportContent()
	if s := ansi.Strip(m.renderStatusBar()); strings.Contains(s, "Top") || strings.Contains(s, "%") {
		t.Errorf("short tab should show no position: %q", s)
	}
}

/**
 * Tests spread lays parts out across the full width.
 */
func TestSpread(t *testing.T) {
	if got := spread(11, "ab", "cd"); got != "ab       cd" {
		t.Errorf("got %q", got)
	}
	if got := spread(10, "a", "b", "c"); got != "a    b   c" {
		t.Errorf("got %q", got)
	}
	if got := spread(3, "abc", "def"); got != "abc" {
		t.Errorf("parts that don't fit should be dropped, got %q", got)
	}
}

// sgrRe matches SGR escape sequences (ESC [ params m).
var sgrRe = regexp.MustCompile(`\x1b\[([0-9;:]*)m`)

/**
 * Reports the first SGR color parameter in s, if any. Colors are 30-37,
 * 38 (extended), 40-47, 48 (extended background), 90-97 and 100-107;
 * 39 is "default color" and allowed.
 * @param s - Rendered output
 * @return The offending sequence, or "" if none
 */
func firstColorCode(s string) string {
	for _, match := range sgrRe.FindAllStringSubmatch(s, -1) {
		for _, p := range strings.FieldsFunc(match[1], func(r rune) bool { return r == ';' || r == ':' }) {
			n, err := strconv.Atoi(p)
			if err != nil {
				continue
			}
			if (n >= 30 && n <= 48 && n != 39) || (n >= 90 && n <= 97) || (n >= 100 && n <= 107) {
				return match[0]
			}
		}
	}
	return ""
}

/**
 * Tests the UI sets no colors, only text attributes, so it reads on light
 * and dark terminals alike.
 */
func TestView_NoColors(t *testing.T) {
	m := sizedModel(100, 30)
	if c := firstColorCode(m.View()); c != "" {
		t.Errorf("view uses a color: %q", c)
	}
	m.helpOpen = true
	if c := firstColorCode(m.View()); c != "" {
		t.Errorf("key list uses a color: %q", c)
	}
	// Sanity check: the attributes are really there
	if !strings.Contains(m.View(), "\x1b[") {
		t.Error("expected bold/faint/reverse escape codes in the view")
	}
}
