// A component used to render multiple models at once.
// It displays the models in the order they are located in the models slice.
// Views are laid out side by side with equal width and margin.
package multibubble

import (
	"reflect"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type MultiBubble struct {
	width  int
	height int

	title      string
	titleStyle lipgloss.Style

	multiBubbleModels []MultiBubbleModel

	styleForView        StyleForViewFunc        // Styles for views when the model is not focused
	styleForFocusedView StyleForFocusedViewFunc // Styles for views when the model is focused

	focusedModelIndex int // Index of the model that is currently focused
}

// RegisterAllMessageTypes is a sentinel value for registeredMsgTypes. When specified (by reference),
// the model receives all message types. Use with NewMultiBubbleModelWithTypes(model, RegisterAllMessageTypes).
var (
	registerAllMessageTypesSlice []reflect.Type
	RegisterAllMessageTypes      = &registerAllMessageTypesSlice
)

// MultiBubbleModelOption configures a MultiBubbleModel at creation time.
// Use helpers like WithImmersive or WithRegisteredMsgTypes.
type MultiBubbleModelOption func(*MultiBubbleModel)

type MultiBubbleModel struct {
	model              tea.Model
	registeredMsgTypes *[]reflect.Type // RegisterAllMessageTypes = all messages; nil = none; otherwise only registered types

	// immersive marks this model as an "immersive" view. While an immersive view
	// is focused, Tab / Shift+Tab do not change focus. Instead, the
	// breakImmersionKeySequence (if non-empty) is used to move focus to the next view.
	immersive                 bool
	breakImmersionKeySequence string
}

// IsRegisteredMsgType reports whether msg's type is one of the registered message types.
// If registeredMsgTypes is RegisterAllMessageTypes (by reference), returns true for all messages.
// If registeredMsgTypes is nil, returns false (model receives no messages).
// Otherwise returns true only when msg's type is in the registered slice.
func (m *MultiBubbleModel) IsRegisteredMsgType(msg tea.Msg) bool {
	if msg == nil {
		return false
	}
	ptr := m.registeredMsgTypes
	if ptr == nil {
		return false
	}
	if ptr == RegisterAllMessageTypes {
		return true
	}
	types := *ptr
	t := reflect.TypeOf(msg)
	for _, reg := range types {
		if reg != nil && t == reg {
			return true
		}
	}
	return false
}

// NewMultiBubbleModel wraps a tea.Model as a MultiBubbleModel that receives all messages.
// Use NewMultiBubbleModelWithTypes to restrict which message types the model receives.
// Optional functional options can further configure the model (e.g. immersive mode).
func NewMultiBubbleModel(model tea.Model, opts ...MultiBubbleModelOption) MultiBubbleModel {
	return NewMultiBubbleModelWithTypes(model, RegisterAllMessageTypes, opts...)
}

// NewMultiBubbleModelWithTypes wraps a tea.Model and registers message types so only those
// messages are delivered. Pass types e.g. &[]reflect.Type{reflect.TypeFor[tea.KeyMsg]()}.
// Pass RegisterAllMessageTypes to receive all message types (by reference); pass nil so the model receives no messages.
func NewMultiBubbleModelWithTypes(model tea.Model, registeredMsgTypes *[]reflect.Type, opts ...MultiBubbleModelOption) MultiBubbleModel {
	m := MultiBubbleModel{model: model, registeredMsgTypes: registeredMsgTypes}
	for _, opt := range opts {
		if opt != nil {
			opt(&m)
		}
	}
	return m
}

// WithRegisteredMsgTypes is a MultiBubbleModelOption that overrides the registered
// message types for the model. Most callers should prefer NewMultiBubbleModelWithTypes,
// but this is useful when composing options dynamically.
func WithRegisteredMsgTypes(registeredMsgTypes *[]reflect.Type) MultiBubbleModelOption {
	return func(m *MultiBubbleModel) {
		m.registeredMsgTypes = registeredMsgTypes
	}
}

// WithImmersive marks the model as immersive and configures the key combination
// string (e.g. "esc", "ctrl+tab") that will break immersion. While an immersive
// model is focused, Tab / Shift+Tab do not change focus; pressing breakImmersionKeySequence
// moves focus to the next view.
// Importantly note that if breakImmersionKeySequence is not a valid key sequence, immersion will not be broken.
func WithImmersive(breakImmersionKeySequence string) MultiBubbleModelOption {
	return func(m *MultiBubbleModel) {
		m.immersive = true
		m.breakImmersionKeySequence = breakImmersionKeySequence
	}
}

// NewMultiBubble returns an initialized MultiBubble with the given models.
// Layout order matches the slice order.
func NewMultiBubble(models []MultiBubbleModel) *MultiBubble {
	m := &MultiBubble{}
	m.SetModels(models)
	return m
}

func (m *MultiBubble) SetModels(models []MultiBubbleModel) {
	m.multiBubbleModels = models
}

// SetTitle sets the title shown above the views. If empty, no title line is rendered.
func (m *MultiBubble) SetTitle(title string) {
	m.title = title
}

func (m *MultiBubble) SetSize(width, height int) {
	m.width = width
	m.height = height
}

func (m *MultiBubble) Init() tea.Cmd {
	m.focusedModelIndex = 0
	var initCmds []tea.Cmd
	for _, multiBubbleModel := range m.multiBubbleModels {
		initCmds = append(initCmds, multiBubbleModel.model.Init())
	}
	return tea.Batch(initCmds...)
}

func (m *MultiBubble) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if len(m.multiBubbleModels) == 0 {
		return m, nil
	}
	// focusedModel := m.multiBubbleModels[m.focusedModelIndex]
	if key, ok := msg.(tea.KeyMsg); ok {
		// if focusedModel.immersive {
		// 	if key.String() == focusedModel.breakImmersionKeySequence {
		// 		m.handleFocusChange(false) // always move forward when breaking immersion
		// 	}
		// } else {
		if key.String() == "tab" || key.String() == "shift+tab" {
			m.handleFocusChange(key.String() == "shift+tab")
		}
		// }
	}

	var updateCmds []tea.Cmd
	var newMultiBubbleModels []MultiBubbleModel
	for multiBubbleModelIdx, multiBubbleModel := range m.multiBubbleModels {
		if multiBubbleModel.IsRegisteredMsgType(msg) || m.focusedModelIndex == multiBubbleModelIdx {
			newModel, cmd := multiBubbleModel.model.Update(msg)
			multiBubbleModel.model = newModel
			updateCmds = append(updateCmds, cmd)
		}
		newMultiBubbleModels = append(newMultiBubbleModels, multiBubbleModel)
	}
	m.multiBubbleModels = newMultiBubbleModels
	return m, tea.Batch(updateCmds...)
}

func (m *MultiBubble) View() string {
	numberOfModelsToRender := len(m.multiBubbleModels)
	if numberOfModelsToRender == 0 {
		return ""
	}

	if m.width <= 0 {
		m.width = 256
	}
	if m.height <= 0 {
		m.height = 64
	}

	margin := max(int(float64(m.width)*0.02), 1)
	sizePerModel := max((m.width-(numberOfModelsToRender-1)*margin)/numberOfModelsToRender, 2)

	allStyledViewLines := m.getAllStyledViewLines(sizePerModel, m.height)
	maxRowHeight := m.getMaxHeight(allStyledViewLines)

	renderedView := strings.Builder{}
	if m.title != "" {
		titleLine := m.titleStyle.Width(m.width).Render(m.title)
		renderedView.WriteString(titleLine)
		renderedView.WriteString("\n")
	}

	for rowIdx := range maxRowHeight {
		for modelIdx := range numberOfModelsToRender {
			line := ""
			if rowIdx < len(allStyledViewLines[modelIdx]) {
				line = allStyledViewLines[modelIdx][rowIdx]
			}
			w := ansi.StringWidth(line)
			if w > sizePerModel {
				line = ansi.Truncate(line, sizePerModel, "…")
			} else {
				line = line + strings.Repeat(" ", sizePerModel-w)
			}

			renderedView.WriteString(line)
			if modelIdx < numberOfModelsToRender-1 {
				renderedView.WriteString(strings.Repeat(" ", margin))
			}
		}
		renderedView.WriteString("\n")
	}
	return renderedView.String()
}

// returns the maximum height of the views.
func (m *MultiBubble) getMaxHeight(views [][]string) int {
	maxHeight := 0
	for _, view := range views {
		if len(view) > maxHeight {
			maxHeight = len(view)
		}
	}
	return maxHeight
}
