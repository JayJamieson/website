// Package tui is the interactive note editor: a Bubble Tea (v2) program with a
// text input per registry field plus a body textarea. It is built against the
// Charm v2 APIs (charm.land/*), which differ from v1 — Update returns
// (tea.Model, tea.Cmd), View returns a tea.View, and keys arrive as
// tea.KeyPressMsg.
package tui

import (
	"log"
	"os"
	"strings"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/JayJamieson/jot/internal/field"
	"github.com/JayJamieson/jot/internal/note"
)

// Mode selects the editor layout: an evergreen ref note (title/tags/links +
// body) or a log entry (tags + body, appended as a dated block).
type Mode int

const (
	ModeRef Mode = iota
	ModeLog
)

// Params configures a single editor session.
type Params struct {
	Mode   Mode
	Root   string    // JOT_DIR, used to recompute a new ref's path from its title
	Path   string    // target file on disk (fixed for logs and existing refs)
	Editor string    // $EDITOR, for the ctrl+e handoff
	Today  string    // today's date (YYYY-MM-DD); injected for deterministic tests
	Seed   note.Note // prefilled fields (title/tags/links/body/date/type)
	IsNew  bool      // true when scaffolding a brand-new note
}

// Result reports what the user did when the program exits.
type Result struct {
	Saved     bool
	Path      string
	Cancelled bool
	Handoff   bool // user asked to continue in $EDITOR
}

// Model is the Bubble Tea model for the editor.
type Model struct {
	params Params
	fields []field.Field
	inputs []textinput.Model
	body   textarea.Model
	focus  int // 0..len(inputs)-1 selects an input; len(inputs) selects body

	keys   keyMap
	help   help.Model
	styles Styles
	isDark bool

	width, height int
	dirty         bool
	confirm       bool // showing the discard-changes prompt
	status        string
	err           error
	quitting      bool
	result        Result
}

// panelFields returns the visible inputs for a mode. Ref shows every panel
// field; log shows only tags (its title is the date, and links are unusual).
func panelFields(mode Mode) []field.Field {
	all := field.Panel()
	if mode != ModeLog {
		return all
	}
	out := make([]field.Field, 0, 1)
	for _, f := range all {
		if f.Name == "tags" {
			out = append(out, f)
		}
	}
	return out
}

// New builds a Model with inputs prefilled from p.Seed and the body focused.
func New(p Params) Model {
	fields := panelFields(p.Mode)
	inputs := make([]textinput.Model, len(fields))
	for i, f := range fields {
		ti := textinput.New()
		ti.Prompt = ""
		ti.Placeholder = f.Placeholder
		switch f.Name {
		case "title":
			ti.SetValue(p.Seed.Title)
		case "tags":
			ti.SetValue(field.JoinList(p.Seed.Tags))
		case "links":
			ti.SetValue(field.JoinList(p.Seed.Links))
		}
		inputs[i] = ti
	}

	ta := textarea.New()
	ta.ShowLineNumbers = false
	ta.Prompt = "  "
	ta.SetValue(p.Seed.Body)
	ta.CharLimit = 0

	m := Model{
		params: p,
		fields: fields,
		inputs: inputs,
		body:   ta,
		focus:  len(fields), // body focused (per the definition of done)
		keys:   defaultKeyMap(),
		help:   help.New(),
		isDark: true,
		styles: newStyles(true),
	}
	m.applyFocus()
	m.applyTheme()
	return m
}

// applyTheme tints the input and body cursors and prompts with the site's amber
// accent, adapting to the detected background. It is re-run whenever the
// background changes.
func (m *Model) applyTheme() {
	accent := lipgloss.LightDark(m.isDark)(lipgloss.Color(amberLight), lipgloss.Color(amberDark))
	for i := range m.inputs {
		st := textinput.DefaultStyles(m.isDark)
		st.Cursor.Color = accent
		st.Focused.Prompt = st.Focused.Prompt.Foreground(accent)
		m.inputs[i].SetStyles(st)
	}
	ta := textarea.DefaultStyles(m.isDark)
	ta.Cursor.Color = accent
	m.body.SetStyles(ta)
}

// Init requests the terminal background colour (for adaptive theming) and kicks
// off cursor blinking.
func (m Model) Init() tea.Cmd {
	return tea.Batch(textarea.Blink, textinput.Blink, tea.RequestBackgroundColor)
}

// Update handles messages. Global bindings are matched first; everything else
// is routed to the focused widget.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.resize()
		return m, nil

	case tea.BackgroundColorMsg:
		m.isDark = msg.IsDark()
		m.styles = newStyles(m.isDark)
		m.applyTheme()
		return m, nil

	case editorFinishedMsg:
		if msg.err != nil {
			m.err = msg.err
			m.result.Saved = false
			return m, nil
		}
		m.quitting = true
		return m, tea.Quit

	case tea.KeyPressMsg:
		return m.handleKey(msg)
	}
	return m.updateFocused(msg)
}

func (m Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if m.confirm {
		switch msg.String() {
		case "y", "Y", "enter":
			m.result.Cancelled = true
			m.quitting = true
			return m, tea.Quit
		default:
			m.confirm = false
			return m, nil
		}
	}

	switch {
	case key.Matches(msg, m.keys.Quit):
		m.result.Cancelled = true
		m.quitting = true
		return m, tea.Quit

	case key.Matches(msg, m.keys.Cancel):
		if m.dirty {
			m.confirm = true
			return m, nil
		}
		m.result.Cancelled = true
		m.quitting = true
		return m, tea.Quit

	case key.Matches(msg, m.keys.NextField):
		cmd := m.moveFocus(1)
		return m, cmd

	case key.Matches(msg, m.keys.PrevField):
		cmd := m.moveFocus(-1)
		return m, cmd

	case key.Matches(msg, m.keys.Save):
		return m.save()

	case key.Matches(msg, m.keys.Editor):
		return m.handoff()
	}

	return m.updateFocused(msg)
}

// updateFocused routes msg to the focused widget and marks the buffer dirty on
// any key press.
func (m Model) updateFocused(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	if m.focus == len(m.inputs) {
		m.body, cmd = m.body.Update(msg)
	} else {
		m.inputs[m.focus], cmd = m.inputs[m.focus].Update(msg)
	}
	if _, ok := msg.(tea.KeyPressMsg); ok {
		m.dirty = true
		m.status = ""
	}
	return m, cmd
}

// moveFocus advances focus by delta (wrapping) and returns the focus command
// for the newly active widget.
func (m *Model) moveFocus(delta int) tea.Cmd {
	n := len(m.inputs) + 1
	m.focus = (m.focus + delta + n) % n
	return m.applyFocus()
}

// applyFocus blurs every widget except the focused one and returns that
// widget's focus command (a cursor-blink starter).
func (m *Model) applyFocus() tea.Cmd {
	var cmd tea.Cmd
	for i := range m.inputs {
		if i == m.focus {
			cmd = m.inputs[i].Focus()
		} else {
			m.inputs[i].Blur()
		}
	}
	if m.focus == len(m.inputs) {
		cmd = m.body.Focus()
	} else {
		m.body.Blur()
	}
	return cmd
}

// resize lays the widgets out to the current terminal size.
func (m *Model) resize() {
	w := m.width
	if w <= 0 {
		w = 80
	}
	for i := range m.inputs {
		m.inputs[i].SetWidth(w - 4)
	}
	m.body.SetWidth(w - 2)

	bodyH := m.height - 2*len(m.inputs) - 8
	if bodyH < 3 {
		bodyH = 3
	}
	m.body.SetHeight(bodyH)
}

// value returns the current text of the input bound to the named field.
func (m Model) value(name string) string {
	for i, f := range m.fields {
		if f.Name == name {
			return m.inputs[i].Value()
		}
	}
	return ""
}

func (m Model) View() tea.View {
	if m.quitting {
		return tea.NewView("")
	}

	var b strings.Builder
	b.WriteString(m.styles.Title.Render(m.header()))
	b.WriteString("\n")
	b.WriteString(m.styles.Meta.Render(m.metaLine()))
	b.WriteString("\n\n")

	for i, f := range m.fields {
		style := m.styles.Label
		if i == m.focus {
			style = m.styles.LabelActive
		}
		b.WriteString(style.Render(f.Label))
		b.WriteString("\n")
		b.WriteString(m.inputs[i].View())
		b.WriteString("\n\n")
	}

	bodyStyle := m.styles.Label
	if m.focus == len(m.inputs) {
		bodyStyle = m.styles.LabelActive
	}
	b.WriteString(bodyStyle.Render("Body"))
	b.WriteString("\n")
	b.WriteString(m.body.View())
	b.WriteString("\n")

	switch {
	case m.err != nil:
		b.WriteString("\n" + m.styles.ErrText.Render("error: "+m.err.Error()) + "\n")
	case m.confirm:
		b.WriteString("\n" + m.styles.Confirm.Render("discard unsaved changes? (y/N)") + "\n")
	case m.status != "":
		b.WriteString("\n" + m.styles.Status.Render(m.status) + "\n")
	}

	b.WriteString("\n")
	b.WriteString(m.help.View(m.keys))

	v := tea.NewView(b.String())
	v.AltScreen = true
	return v
}

func (m Model) header() string {
	if m.params.Mode == ModeLog {
		return "jot · log"
	}
	if m.params.IsNew {
		return "jot · new ref"
	}
	return "jot · ref"
}

func (m Model) metaLine() string {
	parts := []string{m.params.Path}
	if m.params.Seed.Date != "" {
		parts = append(parts, "date "+m.params.Seed.Date)
	}
	return strings.Join(parts, "  ·  ")
}

// Run launches the editor and returns what the user did. Set DEBUG=1 to append
// Bubble Tea's internal log (and our own messages) to jot-debug.log.
func Run(p Params) (Result, error) {
	if os.Getenv("DEBUG") != "" {
		if f, err := tea.LogToFile("jot-debug.log", "jot"); err == nil {
			defer f.Close()
			log.Printf("editor start: mode=%d path=%s new=%v", p.Mode, p.Path, p.IsNew)
		}
	}

	final, err := tea.NewProgram(New(p)).Run()
	if err != nil {
		return Result{}, err
	}
	if m, ok := final.(Model); ok {
		return m.result, nil
	}
	return Result{}, nil
}
