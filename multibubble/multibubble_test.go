package multibubble

import (
	"reflect"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// stubModel is a minimal tea.Model for tests.
type stubModel struct {
	view string
}

func (s stubModel) Init() tea.Cmd { return nil }

func (s stubModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return s, nil
}

func (s stubModel) View() string {
	return s.view
}

func TestGetMaxHeight(t *testing.T) {
	m := &MultiBubble{}
	t.Run("empty", func(t *testing.T) {
		got := m.getMaxHeight(nil)
		if got != 0 {
			t.Errorf("getMaxHeight(nil) = %d, want 0", got)
		}
	})
	t.Run("one view", func(t *testing.T) {
		views := [][]string{{"a", "b", "c"}}
		got := m.getMaxHeight(views)
		if got != 3 {
			t.Errorf("getMaxHeight(one 3-line view) = %d, want 3", got)
		}
	})
	t.Run("multiple views", func(t *testing.T) {
		views := [][]string{
			{"a"},
			{"a", "b", "c", "d"},
			{"a", "b"},
		}
		got := m.getMaxHeight(views)
		if got != 4 {
			t.Errorf("getMaxHeight(multiple) = %d, want 4", got)
		}
	})
}

func TestView_NoModels(t *testing.T) {
	m := NewMultiBubble(nil)
	out := m.View()
	if out != "" {
		t.Errorf("View() with no models = %q, want %q", out, "")
	}
}

func TestView_WithStubModels(t *testing.T) {
	models := []MultiBubbleModel{
		NewMultiBubbleModel(stubModel{view: "Left"}),
		NewMultiBubbleModel(stubModel{view: "Right"}),
	}
	m := NewMultiBubble(models)
	m.SetSize(40, 10)
	out := m.View()
	if out == "" {
		t.Error("View() with stub models returned empty string")
	}
	if !strings.Contains(out, "Left") || !strings.Contains(out, "Right") {
		t.Errorf("View() should contain stub content; got:\n%s", out)
	}
}

func TestView_DefaultSize(t *testing.T) {
	models := []MultiBubbleModel{NewMultiBubbleModel(stubModel{view: "x"})}
	m := NewMultiBubble(models)
	// Don't call SetSize; width/height are 0, View() should use defaults and not panic
	out := m.View()
	if out == "" {
		t.Error("View() with default size returned empty")
	}
	lines := strings.Count(out, "\n")
	if lines < 1 {
		t.Errorf("expected at least one line of output, got %d newlines", lines)
	}
}

func TestIsRegisteredMsgType(t *testing.T) {
	keyMsgType := reflect.TypeFor[tea.KeyMsg]()
	types := []reflect.Type{keyMsgType}
	m := MultiBubbleModel{model: stubModel{view: "x"}, registeredMsgTypes: &types}
	if !m.IsRegisteredMsgType(tea.KeyMsg{Type: tea.KeyEnter}) {
		t.Error("IsRegisteredMsgType(KeyMsg) = false, want true")
	}
	if m.IsRegisteredMsgType(tea.WindowSizeMsg{Width: 80, Height: 24}) {
		t.Error("IsRegisteredMsgType(WindowSizeMsg) = true, want false")
	}
	// nil = no messages
	mNil := MultiBubbleModel{model: stubModel{view: "x"}, registeredMsgTypes: nil}
	if mNil.IsRegisteredMsgType(tea.KeyMsg{}) {
		t.Error("nil registeredMsgTypes: IsRegisteredMsgType(KeyMsg) = true, want false")
	}
	// NewMultiBubbleModel uses RegisterAllMessageTypes = all messages
	mAll := NewMultiBubbleModel(stubModel{view: "x"})
	if !mAll.IsRegisteredMsgType(tea.KeyMsg{}) {
		t.Error("NewMultiBubbleModel: IsRegisteredMsgType(KeyMsg) = false, want true")
	}
	// Explicit RegisterAllMessageTypes = all messages
	mRef := NewMultiBubbleModelWithTypes(stubModel{view: "x"}, RegisterAllMessageTypes)
	if !mRef.IsRegisteredMsgType(tea.KeyMsg{}) {
		t.Error("RegisterAllMessageTypes: IsRegisteredMsgType(KeyMsg) = false, want true")
	}
}
