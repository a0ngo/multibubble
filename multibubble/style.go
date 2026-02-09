package multibubble

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// StyleForViewFunc returns a style to apply when rendering the view at the given index.
// The style is applied only to that model's output for this render; other views are unchanged.
// Return lipgloss.NewStyle() for no visual change.
type StyleForViewFunc func(modelIndex int, view string, width, height int) lipgloss.Style

// SetStyleForView sets an optional function that returns a style per view. The style is applied
// only to that view's rendered output for the current frame; other views are not affected.
func (m *MultiBubble) SetStyleForView(f StyleForViewFunc) {
	m.styleForView = f
}

// SetTitleStyle sets the style used to render the title (e.g. bold, color, alignment).
func (m *MultiBubble) SetTitleStyle(style lipgloss.Style) {
	m.titleStyle = style
}

func (m *MultiBubble) getAllStyledViewLines(viewWidth, viewHeight int) [][]string {
	var allModelViewLines [][]string
	for modelIdx, multiBubbleModel := range m.multiBubbleModels {
		viewLines := strings.Split(multiBubbleModel.model.View(), "\n")
		var styledViewLines []string
		if modelIdx == m.focusedModelIndex {
			styledViewLines = m.renderFocusedView(viewLines)
		} else {
			styledViewLines = m.renderModelViewWithStyle(viewLines, modelIdx, viewWidth, viewHeight)
		}
		allModelViewLines = append(allModelViewLines, styledViewLines)
	}
	return allModelViewLines
}

func (m *MultiBubble) renderModelViewWithStyle(rawViewLines []string, viewModelIndex int, viewWidth, viewHeight int) []string {
	if m.styleForView == nil {
		return rawViewLines
	}
	rawLine := strings.Join(rawViewLines, "\n")
	style := m.styleForView(viewModelIndex, rawLine, viewWidth, viewHeight)
	styledLine := style.Render(rawLine)
	// Re-apply the style after every SGR reset (\x1b[0m) so attributes (e.g. bold)
	// persist through view content that emits resets (e.g. bordered boxes).
	if opener := m.styleOpener(style); opener != "" {
		styledLine = strings.ReplaceAll(styledLine, "\x1b[0m", "\x1b[0m"+opener)
		styledLine = m.styleCloser(styledLine)
	}
	return m.ensureEachLineEndsWithReset(strings.Split(styledLine, "\n"))
}

// ensureEachLineEndsWithReset appends an SGR reset to any line that does not end with one,
// so the terminal state does not bleed into padding or adjacent columns.
func (m *MultiBubble) ensureEachLineEndsWithReset(lines []string) []string {
	for i, line := range lines {
		if line != "" && !strings.HasSuffix(line, "\x1b[0m") {
			lines[i] = line + "\x1b[0m"
		}
	}
	return lines
}

// ensureStyleCloser appends an SGR reset to s if it does not already end with one,
// so the terminal state is restored after the styled line.
func (m *MultiBubble) styleCloser(s string) string {
	if s == "" || !strings.HasSuffix(s, "\x1b[0m") {
		return s + "\x1b[0m"
	}
	return s
}

func (m *MultiBubble) styleOpener(style lipgloss.Style) string {
	r := style.Render("")
	if i := strings.Index(r, "\x1b[0m"); i >= 0 {
		return r[:i]
	}
	return r
}
