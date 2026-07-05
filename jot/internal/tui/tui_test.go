package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/JayJamieson/jot/internal/note"
)

func newRefModel() Model {
	return New(Params{
		Mode:  ModeRef,
		Path:  "content/notes/ref/vector-clocks.md",
		Seed:  note.Note{Title: "Vector Clocks", Date: "2026-07-05", Type: note.TypeRef, Tags: []string{"distributed", "time"}, Links: []string{"lamport"}, Body: "# Vector Clocks\n\n"},
		IsNew: true,
	})
}

// step feeds one message through Update and returns the concrete Model.
func step(m Model, msg tea.Msg) Model {
	next, _ := m.Update(msg)
	return next.(Model)
}

// press builds a printable single-character key event.
func press(s string) tea.KeyPressMsg {
	return tea.KeyPressMsg{Text: s, Code: []rune(s)[0]}
}

func tabKey() tea.KeyPressMsg      { return tea.KeyPressMsg{Code: tea.KeyTab} }
func shiftTabKey() tea.KeyPressMsg { return tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift} }

func TestPrefillFromSeed(t *testing.T) {
	m := newRefModel()
	if got := m.value("title"); got != "Vector Clocks" {
		t.Errorf("title input = %q, want %q", got, "Vector Clocks")
	}
	if got := m.value("tags"); got != "distributed, time" {
		t.Errorf("tags input = %q, want %q", got, "distributed, time")
	}
	if got := m.value("links"); got != "lamport" {
		t.Errorf("links input = %q, want %q", got, "lamport")
	}
	if got := m.body.Value(); got != "# Vector Clocks\n\n" {
		t.Errorf("body = %q, want prefilled", got)
	}
}

func TestInitialFocusIsBody(t *testing.T) {
	m := newRefModel()
	if m.focus != len(m.inputs) {
		t.Fatalf("initial focus = %d, want body index %d", m.focus, len(m.inputs))
	}
	if !m.body.Focused() {
		t.Error("body should be focused initially")
	}
}

func TestFocusCyclesWithTab(t *testing.T) {
	m := newRefModel()
	// From body, tab wraps to the first input (title).
	m = step(m, tabKey())
	if m.focus != 0 {
		t.Fatalf("after tab, focus = %d, want 0 (title)", m.focus)
	}
	if !m.inputs[0].Focused() || m.body.Focused() {
		t.Error("title should be focused, body blurred")
	}
	// shift+tab from the first input wraps back to the body.
	m = step(m, shiftTabKey())
	if m.focus != len(m.inputs) {
		t.Fatalf("after shift+tab, focus = %d, want body %d", m.focus, len(m.inputs))
	}
}

func TestTypingMarksDirtyAndEditsField(t *testing.T) {
	m := newRefModel()
	m = step(m, tabKey()) // focus title
	m = step(m, press("!"))
	if !m.dirty {
		t.Error("typing should mark the buffer dirty")
	}
	if got := m.value("title"); got != "Vector Clocks!" {
		t.Errorf("title after typing = %q, want %q", got, "Vector Clocks!")
	}
}

func TestViewRendersWithoutPanic(t *testing.T) {
	m := newRefModel()
	m = step(m, tea.WindowSizeMsg{Width: 100, Height: 40})
	m = step(m, tea.BackgroundColorMsg{}) // exercises the theme-rebuild path
	v := m.View()
	if !strings.Contains(v.Content, "Vector Clocks") {
		t.Error("view should contain the title")
	}
	if !v.AltScreen {
		t.Error("view should request the alt screen")
	}
	if !strings.Contains(v.Content, "tab") || !strings.Contains(v.Content, "save") {
		t.Error("view should render the help footer")
	}
}

func TestLogModeShowsOnlyTags(t *testing.T) {
	m := New(Params{Mode: ModeLog, Path: "log/2026/2026-07-05.md", Seed: note.Note{Type: note.TypeLog}})
	if len(m.fields) != 1 || m.fields[0].Name != "tags" {
		t.Fatalf("log mode fields = %+v, want [tags]", m.fields)
	}
}
