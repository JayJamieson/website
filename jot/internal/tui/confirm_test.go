package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/JayJamieson/jot/internal/note"
)

func escKey() tea.KeyPressMsg   { return tea.KeyPressMsg{Code: tea.KeyEscape} }
func ctrlCKey() tea.KeyPressMsg { return tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl} }
func quittingModel() Model {
	return New(Params{Mode: ModeRef, Today: "2026-07-05", IsNew: true,
		Seed: note.Note{Title: "T", Type: note.TypeRef, Tags: []string{}}})
}

func TestEscCleanCancelsImmediately(t *testing.T) {
	m := quittingModel()
	next, cmd := m.Update(escKey())
	nm := next.(Model)
	if nm.confirm {
		t.Error("a clean buffer should not prompt on esc")
	}
	if !nm.result.Cancelled || !nm.quitting {
		t.Error("clean esc should cancel and quit")
	}
	if cmd == nil {
		t.Error("expected tea.Quit command")
	}
}

func TestEscDirtyPromptsThenDiscards(t *testing.T) {
	m := quittingModel()
	m = step(m, tabKey())   // focus title
	m = step(m, press("x")) // dirty it
	m = step(m, escKey())
	if !m.confirm {
		t.Fatal("dirty esc should raise the discard prompt")
	}
	if m.quitting {
		t.Error("should not quit while confirming")
	}
	// "n" dismisses the prompt, keeps editing.
	m = step(m, press("n"))
	if m.confirm || m.quitting {
		t.Error("'n' should dismiss the prompt and keep editing")
	}
	// Re-trigger and confirm with "y".
	m = step(m, escKey())
	next, cmd := m.Update(press("y"))
	if !next.(Model).result.Cancelled || !next.(Model).quitting || cmd == nil {
		t.Error("'y' should discard and quit")
	}
}

func TestCtrlCQuitsAndCancels(t *testing.T) {
	m := quittingModel()
	next, cmd := m.Update(ctrlCKey())
	if !next.(Model).result.Cancelled || !next.(Model).quitting || cmd == nil {
		t.Error("ctrl+c should cancel and quit")
	}
}

func TestHandoffRequiresTitle(t *testing.T) {
	m := New(Params{Mode: ModeRef, Today: "2026-07-05", IsNew: true, Seed: note.Note{Type: note.TypeRef}})
	next, cmd := m.handoff()
	if next.(Model).err == nil {
		t.Error("handoff with empty title should error")
	}
	if cmd != nil {
		t.Error("handoff should not exec with an empty title")
	}
}
