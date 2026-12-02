package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Key list shown when ? is pressed. Keep in step with INTERACTIVE COMMANDS
// in web-portfolio/index.html.
var helpKeys = []struct{ keys, desc string }{
	{"h l", "previous / next tab (also Tab, ← →)"},
	{"j k", "scroll down / up (also ↓ ↑)"},
	{"d u", "page down / up"},
	{"g G", "jump to top / bottom"},
	{"?", "close this list"},
	{"q", "quit"},
}

/**
 * Renders the entire TUI as a string.
 * @return String representation of the UI
 */
func (m Model) View() string {
	if !m.ready {
		return "\n  Initializing..."
	}

	body := m.viewport.View()
	if m.helpOpen {
		body = m.renderHelp()
	}

	rows := []string{
		"",
		m.renderHeader(),
		"",
		m.renderTabBar(),
		m.renderRule(ColorBorder),
		"",
		body,
		m.renderRule(ColorRule),
		m.renderStatusBar(),
	}

	return lipgloss.NewStyle().
		PaddingLeft(padX).
		Render(strings.Join(rows, "\n"))
}

/**
 * Renders the man-page running header. The middle title is dropped when the
 * terminal is too narrow for all three parts.
 * @return Styled header string
 */
func (m Model) renderHeader() string {
	name := "ADELEEUW(1)"
	parts := []string{name, "Portfolio Manual", name}
	if m.innerWidth() < lipgloss.Width(strings.Join(parts, ""))+8 {
		parts = []string{name, name}
	}
	return dimStyle.Render(spread(m.innerWidth(), parts...))
}

/**
 * Renders the tab navigation bar.
 * @return Styled tab bar string
 */
func (m Model) renderTabBar() string {
	var tabs []string
	for i, tab := range m.tabs {
		if i == m.activeTab {
			tabs = append(tabs, activeTabStyle.Render(tab.Name))
		} else {
			tabs = append(tabs, inactiveTabStyle.Render(tab.Name))
		}
	}
	return strings.Join(tabs, "  ")
}

/**
 * Renders a full-width horizontal rule.
 * @param color - Rule color
 * @return Styled rule string
 */
func (m Model) renderRule(color string) string {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(color)).
		Render(strings.Repeat("─", m.innerWidth()))
}

/**
 * Renders the status bar: the notice on the left, scroll position and keys
 * on the right.
 * @return Styled status bar string
 */
func (m Model) renderStatusBar() string {
	keys := "? help  q quit"
	if m.helpOpen {
		keys = "? close  q quit"
	} else if pos := m.scrollPosition(); pos != "" {
		keys = pos + "  " + keys
	}
	return dimStyle.Render(spread(m.innerWidth(), "Being rewritten", keys))
}

/**
 * Describes the scroll position the way less does, only when the content
 * is taller than the viewport.
 * @return "Top", "Bot", a percentage, or "" when nothing scrolls
 */
func (m Model) scrollPosition() string {
	if m.viewport.TotalLineCount() <= m.viewport.Height {
		return ""
	}
	switch {
	case m.viewport.AtTop():
		return "Top"
	case m.viewport.AtBottom():
		return "Bot"
	default:
		return fmt.Sprintf("%d%%", int(m.viewport.ScrollPercent()*100))
	}
}

/**
 * Renders the key list shown in place of the content when ? is pressed.
 * @return Styled key list, exactly as tall as the viewport
 */
func (m Model) renderHelp() string {
	lines := []string{strongStyle.Render("INTERACTIVE COMMANDS")}
	for _, k := range helpKeys {
		lines = append(lines, "       "+
			strongStyle.Width(7).Render(k.keys)+
			textStyle.Render(k.desc))
	}
	return lipgloss.NewStyle().
		Height(m.viewport.Height).
		MaxHeight(m.viewport.Height).
		Render(strings.Join(lines, "\n"))
}

/**
 * Lays parts out across a width with the free space split evenly between
 * them, like CSS justify-content: space-between. Parts that don't fit are
 * dropped from the right.
 * @param width - Total width in columns
 * @param parts - Strings to lay out
 * @return One line exactly width columns wide, or shorter if nothing fits
 */
func spread(width int, parts ...string) string {
	for len(parts) > 1 {
		used := 0
		for _, p := range parts {
			used += lipgloss.Width(p)
		}
		gaps := len(parts) - 1
		free := width - used
		if free >= gaps {
			var b strings.Builder
			for i, p := range parts {
				b.WriteString(p)
				if i < gaps {
					// Spread the remainder over the first gaps
					n := free / gaps
					if i < free%gaps {
						n++
					}
					b.WriteString(strings.Repeat(" ", n))
				}
			}
			return b.String()
		}
		parts = parts[:len(parts)-1]
	}
	if len(parts) == 1 {
		return parts[0]
	}
	return ""
}
