package multibubble

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestFocusChange_Forward(t *testing.T) {
	models := []MultiBubbleModel{
		NewMultiBubbleModel(stubModel{view: "A"}),
		NewMultiBubbleModel(stubModel{view: "B"}),
		NewMultiBubbleModel(stubModel{view: "C"}),
	}
	m := NewMultiBubble(models)
	_ = m.Init()
	if m.FocusedModelIndex() != 0 {
		t.Fatalf("after Init expected focus 0, got %d", m.FocusedModelIndex())
	}
	tab := tea.KeyMsg{Type: tea.KeyTab}
	// 0 -> 1
	model, _ := m.Update(tab)
	mm, ok := model.(*MultiBubble)
	if !ok {
		t.Fatalf("Update returned %T, want *MultiBubble", model)
	}
	if mm.FocusedModelIndex() != 1 {
		t.Errorf("after Tab expected focus 1, got %d", mm.FocusedModelIndex())
	}
	// 1 -> 2
	model, _ = mm.Update(tab)
	mm, _ = model.(*MultiBubble)
	if mm.FocusedModelIndex() != 2 {
		t.Errorf("after Tab expected focus 2, got %d", mm.FocusedModelIndex())
	}
	// 2 -> 0 (wrap)
	model, _ = mm.Update(tab)
	mm, _ = model.(*MultiBubble)
	if mm.FocusedModelIndex() != 0 {
		t.Errorf("after Tab wrap expected focus 0, got %d", mm.FocusedModelIndex())
	}
}

func TestFocusChange_Reverse(t *testing.T) {
	models := []MultiBubbleModel{
		NewMultiBubbleModel(stubModel{view: "A"}),
		NewMultiBubbleModel(stubModel{view: "B"}),
	}
	m := NewMultiBubble(models)
	_ = m.Init()
	shiftTab := tea.KeyMsg{Type: tea.KeyShiftTab}
	// 0 -> 1 (last) wrap
	model, _ := m.Update(shiftTab)
	mm, ok := model.(*MultiBubble)
	if !ok {
		t.Fatalf("Update returned %T, want *MultiBubble", model)
	}
	if mm.FocusedModelIndex() != 1 {
		t.Errorf("after Shift+Tab from 0 expected focus 1 (last), got %d", mm.FocusedModelIndex())
	}
	// 1 -> 0
	model, _ = mm.Update(shiftTab)
	mm, _ = model.(*MultiBubble)
	if mm.FocusedModelIndex() != 0 {
		t.Errorf("after Shift+Tab expected focus 0, got %d", mm.FocusedModelIndex())
	}
}

func TestFocusChange_SingleModel(t *testing.T) {
	models := []MultiBubbleModel{NewMultiBubbleModel(stubModel{view: "Only"})}
	m := NewMultiBubble(models)
	_ = m.Init()
	tab := tea.KeyMsg{Type: tea.KeyTab}
	model, _ := m.Update(tab)
	mm, ok := model.(*MultiBubble)
	if !ok {
		t.Fatalf("Update returned %T, want *MultiBubble", model)
	}
	if mm.FocusedModelIndex() != 0 {
		t.Errorf("single model: focus should stay 0, got %d", mm.FocusedModelIndex())
	}
}

func TestImmersive_DisablesTabFocusChange(t *testing.T) {
	models := []MultiBubbleModel{
		NewMultiBubbleModel(stubModel{view: "Immersive"}, WithImmersive("esc")),
		NewMultiBubbleModel(stubModel{view: "Other"}),
	}
	m := NewMultiBubble(models)
	_ = m.Init()

	if m.FocusedModelIndex() != 0 {
		t.Fatalf("after Init expected focus 0, got %d", m.FocusedModelIndex())
	}

	tab := tea.KeyMsg{Type: tea.KeyTab}
	model, _ := m.Update(tab)
	mm, ok := model.(*MultiBubble)
	if !ok {
		t.Fatalf("Update returned %T, want *MultiBubble", model)
	}
	if mm.FocusedModelIndex() != 0 {
		t.Errorf("immersive view: focus should stay 0 after Tab, got %d", mm.FocusedModelIndex())
	}
}

func TestImmersive_BreakKeyAdvancesFocus(t *testing.T) {
	models := []MultiBubbleModel{
		NewMultiBubbleModel(stubModel{view: "Immersive"}, WithImmersive("esc")),
		NewMultiBubbleModel(stubModel{view: "Other"}),
	}
	m := NewMultiBubble(models)
	_ = m.Init()

	if m.FocusedModelIndex() != 0 {
		t.Fatalf("after Init expected focus 0, got %d", m.FocusedModelIndex())
	}

	esc := tea.KeyMsg{Type: tea.KeyEsc}
	model, _ := m.Update(esc)
	mm, ok := model.(*MultiBubble)
	if !ok {
		t.Fatalf("Update returned %T, want *MultiBubble", model)
	}
	if mm.FocusedModelIndex() != 1 {
		t.Errorf("after break immersion key expected focus 1, got %d", mm.FocusedModelIndex())
	}
}
