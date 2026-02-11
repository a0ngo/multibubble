// Simple example: run multiple Bubble Tea models side-by-side.
//
// Panels: (1) Spinner (bubbles), (2) Text that changes when focused, (3) Interactive text input.
// Use Tab / Shift+Tab to change focus; Ctrl+C to quit.
// The input model uses NewMultiBubbleModelWithTypes so it only receives KeyMsg and focusMsg.
// Optional: tea.LogToFile("debug.log", "") before Run() for debugging (log files are gitignored).
package main

import (
	"fmt"
	"os"
	"reflect"

	"github.com/a0ngo/multibubble/multibubble"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// focusMsg is sent by the root when focus changes so the focus-aware panel can update.
type focusMsg int

const (
	focusAwareIndex = 1 // index of the panel that shows "focused" vs "no focus"
	textInputIndex  = 2 // index of the interactive text input
)

// spinnerModel wraps bubbles/spinner so it implements tea.Model.
type spinnerModel struct {
	spinner spinner.Model
}

func newSpinnerModel() spinnerModel {
	s := spinner.New(
		spinner.WithSpinner(spinner.Dot),
		spinner.WithStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("205"))),
	)
	return spinnerModel{spinner: s}
}

func (m spinnerModel) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m spinnerModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.spinner, cmd = m.spinner.Update(msg)
	return m, cmd
}

func (m spinnerModel) View() string {
	return m.spinner.View() + " Loading...\n\n(Tab to switch focus)"
}

// focusAwareModel shows different text depending on whether it has focus.
type focusAwareModel struct {
	index   int
	focused bool
}

func (m focusAwareModel) Init() tea.Cmd { return nil }

func (m focusAwareModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if f, ok := msg.(focusMsg); ok {
		m.focused = int(f) == m.index
	}
	return m, nil
}

func (m focusAwareModel) View() string {
	if m.focused {
		return "✓ You have focus!\n\nThis panel highlights\nwhen selected."
	}
	return "No focus\n\nTab here to select\nthis panel."
}

// inputModel wraps bubbles/textinput so it implements tea.Model.
type inputModel struct {
	textinput textinput.Model
}

func newInputModel() inputModel {
	ti := textinput.New()
	ti.Placeholder = "Type here..."
	ti.Width = 24
	return inputModel{textinput: ti}
}

func (m inputModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m inputModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Sync bubbles textinput focus with multibubble focus so it only accepts input when its panel is focused.
	if f, ok := msg.(focusMsg); ok {
		if int(f) == textInputIndex {
			return m, m.textinput.Focus()
		}
		m.textinput.Blur()
		return m, nil
	}
	var cmd tea.Cmd
	m.textinput, cmd = m.textinput.Update(msg)
	return m, cmd
}

func (m inputModel) View() string {
	return "Interactive input:\n\n" + m.textinput.View() + "\n\n(Esc to move focus)"
}

// rootModel wraps MultiBubble, forwards tea.WindowSizeMsg to SetSize, and sends focusMsg on Tab/Shift+Tab.
type rootModel struct {
	*multibubble.MultiBubble
}

func (r rootModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if w, ok := msg.(tea.WindowSizeMsg); ok {
		r.SetSize(w.Width, w.Height)
	}
	newM, cmd := r.MultiBubble.Update(msg)
	mm, ok := newM.(*multibubble.MultiBubble)
	if !ok {
		return newM, cmd
	}
	if key, ok := msg.(tea.KeyMsg); ok {
		if key.String() == "ctrl+c" {
			return rootModel{MultiBubble: mm}, tea.Quit
		}
		// When focus changed via Tab/Shift+Tab, notify panels so the focus-aware one can update.
		if key.String() == "tab" || key.String() == "shift+tab" {
			cmd = tea.Batch(cmd, func() tea.Msg { return focusMsg(mm.FocusedModelIndex()) })
		}
	}
	return rootModel{MultiBubble: mm}, cmd
}

func main() {
	// Spinner and focus-aware panel receive all messages. Input only gets KeyMsg and focusMsg.
	inputMsgTypes := []reflect.Type{
		reflect.TypeFor[tea.KeyMsg](),
		reflect.TypeFor[focusMsg](),
	}
	models := []multibubble.MultiBubbleModel{
		multibubble.NewMultiBubbleModel(newSpinnerModel()),
		multibubble.NewMultiBubbleModel(focusAwareModel{index: focusAwareIndex}),
		// Mark the input panel as immersive: Tab/Shift+Tab no longer change focus
		// while it is focused; press Esc to move focus to the next view.
		multibubble.NewMultiBubbleModelWithTypes(
			newInputModel(),
			&inputMsgTypes,
			multibubble.WithImmersive("esc"),
		),
	}
	mm := multibubble.NewMultiBubble(models)
	mm.SetTitle("multibubble — spinner | focus-aware text | interactive input")
	mm.SetSize(80, 24)
	// Spinner panel (index 0) gets a distinct background when focused.
	mm.SetStyleForFocusedView(func(modelIndex int, view string) lipgloss.Style {
		if modelIndex == 0 {
			return lipgloss.NewStyle().Background(lipgloss.Color("62"))
		}
		return lipgloss.NewStyle()
	})

	root := rootModel{MultiBubble: mm}
	// Optional: tea.LogToFile("debug.log", "") for debugging
	p := tea.NewProgram(root, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
