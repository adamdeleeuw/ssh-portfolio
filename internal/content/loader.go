package content

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/adamdeleeuw/ssh-portfolio/internal/tui"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/glamour/ansi"
	xansi "github.com/charmbracelet/x/ansi"
)

// Body text is indented this many columns under flush-left headings, like a
// man page. Preformatted blocks are not indented, so they can put their own
// gutter (e.g. line numbers) in those columns.
const bodyIndent = 7

// Glamour wraps text to this width, indent included. 76 fits an 80 column
// terminal once the TUI's side padding is taken off.
const wrapWidth = 76

/**
 * Loads markdown content files and converts to ANSI-styled strings.
 * @param contentDir - Directory containing markdown files
 * @return Slice of tabs with rendered content
 * @return error if files cannot be loaded
 */
func LoadTabs(contentDir string) ([]tui.Tab, error) {
	// Define tab order and filenames
	tabFiles := []struct {
		name     string
		filename string
	}{
		{"Welcome", "welcome.md"},
		{"About", "about.md"},
		{"Projects", "projects.md"},
		{"Future", "future.md"},
	}

	renderer, err := glamour.NewTermRenderer(
		glamour.WithStyles(manPageStyle()),
		glamour.WithWordWrap(wrapWidth),
		glamour.WithPreservedNewLines(),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create markdown renderer: %w", err)
	}

	var tabs []tui.Tab

	for _, tf := range tabFiles {
		path := filepath.Join(contentDir, tf.filename)

		// Read markdown file
		content, err := os.ReadFile(path)
		if err != nil {
			// If file doesn't exist, use placeholder
			tabs = append(tabs, tui.Tab{
				Name:    tf.name,
				Content: fmt.Sprintf("Content for %s coming soon!\n\nFile not found: %s", tf.name, tf.filename),
			})
			continue
		}

		// Render markdown to ANSI
		rendered, err := renderer.Render(string(content))
		if err != nil {
			return nil, fmt.Errorf("failed to render %s: %w", tf.filename, err)
		}

		tabs = append(tabs, tui.Tab{
			Name:    tf.name,
			Content: tidy(rendered),
		})
	}

	return tabs, nil
}

/**
 * Removes the blank lines glamour puts around a document and the padding
 * it adds to the end of each line, so narrow terminals don't overflow.
 * @param rendered - Glamour output
 * @return Cleaned output
 */
func tidy(rendered string) string {
	lines := strings.Split(rendered, "\n")
	for i, l := range lines {
		// The padding is styled, so cut at the last visible character
		visible := strings.TrimRight(xansi.Strip(l), " ")
		lines[i] = xansi.Truncate(l, xansi.StringWidth(visible), "")
	}

	// A line can hold nothing but colour codes, so test what is visible
	blank := func(l string) bool { return strings.TrimSpace(xansi.Strip(l)) == "" }
	for len(lines) > 0 && blank(lines[0]) {
		lines = lines[1:]
	}
	for len(lines) > 0 && blank(lines[len(lines)-1]) {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n")
}

/**
 * Builds a monochrome, man-page-like glamour style: bold flush-left
 * headings, body text indented underneath, no syntax colours.
 * @return Glamour style configuration
 */
func manPageStyle() ansi.StyleConfig {
	text, strong, dim, rule := tui.ColorText, tui.ColorStrong, tui.ColorDim, tui.ColorRule
	yes := true
	indent := uint(bodyIndent)
	zero := uint(0)

	return ansi.StyleConfig{
		Document: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{Color: &text},
		},
		Heading: ansi.StyleBlock{
			StylePrimitive: ansi.StylePrimitive{Color: &strong, Bold: &yes, Upper: &yes},
		},
		Paragraph: ansi.StyleBlock{Indent: &indent},
		List: ansi.StyleList{
			StyleBlock:  ansi.StyleBlock{Indent: &indent},
			LevelIndent: 2,
		},
		Item:        ansi.StylePrimitive{BlockPrefix: "• "},
		Enumeration: ansi.StylePrimitive{BlockPrefix: ". "},
		Emph:        ansi.StylePrimitive{Color: &dim},
		Strong:      ansi.StylePrimitive{Color: &strong, Bold: &yes},
		Link:        ansi.StylePrimitive{Color: &dim, Underline: &yes},
		LinkText:    ansi.StylePrimitive{Color: &text, Underline: &yes},
		Code:        ansi.StyleBlock{StylePrimitive: ansi.StylePrimitive{Color: &strong}},
		CodeBlock: ansi.StyleCodeBlock{
			StyleBlock: ansi.StyleBlock{Margin: &zero},
		},
		HorizontalRule: ansi.StylePrimitive{Color: &rule, Format: "\n" + strings.Repeat("─", 40) + "\n"},
	}
}
