package multibubble

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// StyleForViewFunc returns a style to apply when rendering the view at the given index.
// The style is applied only to that model's output for this render; other views are unchanged.
// Return lipgloss.NewStyle() for no visual change.
type StyleForFocusedViewFunc func(modelIndex int, view string) lipgloss.Style

// SetStyleForFocusedView sets an optional function that returns a style for the focused view.
// The style is applied only to that view's rendered output for the current frame.
func (m *MultiBubble) SetStyleForFocusedView(f StyleForFocusedViewFunc) {
	m.styleForFocusedView = f
}

// FocusedModelIndex returns the index of the currently focused model (0-based).
func (m *MultiBubble) FocusedModelIndex() int {
	return m.focusedModelIndex
}

func (m *MultiBubble) renderFocusedView(rawViewLines []string) []string {
	if m.styleForFocusedView == nil {
		return rawViewLines
	}
	rawLine := strings.Join(rawViewLines, "\n")
	style := m.styleForFocusedView(m.focusedModelIndex, rawLine)
	styledLine := style.Render(rawLine)
	// Re-apply the style after every SGR reset (\x1b[0m) so attributes (e.g. bold)
	// persist through view content that emits resets (e.g. bordered boxes).
	if opener := m.styleOpener(style); opener != "" {
		styledLine = strings.ReplaceAll(styledLine, "\x1b[0m", "\x1b[0m"+opener)
		styledLine = m.styleCloser(styledLine)
	}
	// Ensure each line ends with SGR reset so the style does not bleed into padding or adjacent columns.
	return m.ensureEachLineEndsWithReset(strings.Split(styledLine, "\n"))
}

func (m *MultiBubble) handleFocusChange(reverse bool) {
	diff := func() int {
		if reverse {
			return -1
		}
		return 1
	}()
	m.focusedModelIndex = (m.focusedModelIndex + diff) % len(m.multiBubbleModels)
	if m.focusedModelIndex < 0 {
		m.focusedModelIndex = len(m.multiBubbleModels) - 1
	}
}
