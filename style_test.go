package multibubble

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestStyleOpener(t *testing.T) {
	m := &MultiBubble{}
	t.Run("empty style", func(t *testing.T) {
		got := m.styleOpener(lipgloss.NewStyle())
		if got != "" {
			t.Errorf("styleOpener(NewStyle()) = %q, want empty", got)
		}
	})
	t.Run("bold style", func(t *testing.T) {
		style := lipgloss.NewStyle().Bold(true)
		r := style.Render("")
		if r == "" {
			t.Skip("bold style renders empty in this environment")
		}
		got := m.styleOpener(style)
		if got != "" && !strings.Contains(r, "\x1b[0m") {
			// If style produces a prefix without reset, opener might be the whole string
			_ = got
		}
		// styleOpener returns prefix up to first \x1b[0m, or full string if none
		if strings.Contains(got, "\x1b[0m") {
			t.Errorf("styleOpener should not include reset; got %q", got)
		}
	})
}

func TestStyleCloser(t *testing.T) {
	m := &MultiBubble{}
	const reset = "\x1b[0m"
	t.Run("already ends with reset", func(t *testing.T) {
		s := "hello" + reset
		got := m.styleCloser(s)
		if got != s {
			t.Errorf("styleCloser(%q) = %q, want unchanged", s, got)
		}
	})
	t.Run("empty string", func(t *testing.T) {
		got := m.styleCloser("")
		if got != reset {
			t.Errorf("styleCloser(\"\") = %q, want %q", got, reset)
		}
	})
	t.Run("no trailing reset", func(t *testing.T) {
		s := "hello"
		got := m.styleCloser(s)
		if got != s+reset {
			t.Errorf("styleCloser(%q) = %q, want %q", s, got, s+reset)
		}
	})
}

func TestGetAllStyledViewLines_NilStyles(t *testing.T) {
	models := []MultiBubbleModel{
		NewMultiBubbleModel(stubModel{view: "A\nB"}),
		NewMultiBubbleModel(stubModel{view: "C"}),
	}
	m := NewMultiBubble(models)
	m.SetSize(20, 5)
	// No SetStyleForView / SetStyleForFocusedView -> styleForView and styleForFocusedView are nil
	lines := m.getAllStyledViewLines(10, 5)
	if len(lines) != 2 {
		t.Fatalf("expected 2 view line slices, got %d", len(lines))
	}
	if len(lines[0]) != 2 || lines[0][0] != "A" || lines[0][1] != "B" {
		t.Errorf("first view lines = %v, want [A B]", lines[0])
	}
	if len(lines[1]) != 1 || lines[1][0] != "C" {
		t.Errorf("second view lines = %v, want [C]", lines[1])
	}
}

func TestGetAllStyledViewLines_WithStyle(t *testing.T) {
	models := []MultiBubbleModel{
		NewMultiBubbleModel(stubModel{view: "X"}),
		NewMultiBubbleModel(stubModel{view: "Y"}),
	}
	m := NewMultiBubble(models)
	m.SetSize(20, 5)
	m.SetStyleForView(func(idx int, view string, w, h int) lipgloss.Style {
		return lipgloss.NewStyle()
	})
	m.SetStyleForFocusedView(func(idx int, view string) lipgloss.Style {
		return lipgloss.NewStyle().Bold(true)
	})
	// Focus is 0; first view gets focused style, second gets unfocused (styleForView)
	lines := m.getAllStyledViewLines(10, 5)
	if len(lines) != 2 {
		t.Fatalf("expected 2 view line slices, got %d", len(lines))
	}
	// Content should still be present (possibly with ANSI codes)
	if !strings.Contains(lines[0][0], "X") {
		t.Errorf("first view should contain X, got %q", lines[0][0])
	}
	if !strings.Contains(lines[1][0], "Y") {
		t.Errorf("second view should contain Y, got %q", lines[1][0])
	}
}
