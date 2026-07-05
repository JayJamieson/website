package tui

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/JayJamieson/jot/internal/field"
	"github.com/JayJamieson/jot/internal/note"
)

// editorFinishedMsg is delivered when the ctrl+e $EDITOR handoff returns.
type editorFinishedMsg struct{ err error }

// save writes the note to disk and exits. Ref notes are written whole (atomic
// temp+rename); log entries are appended as a dated block to today's file.
func (m Model) save() (tea.Model, tea.Cmd) {
	if m.params.Mode == ModeRef && strings.TrimSpace(m.value("title")) == "" {
		m.err = errors.New("a ref note needs a title")
		return m, nil
	}

	var (
		path string
		err  error
	)
	if m.params.Mode == ModeLog {
		path, err = m.saveLog()
	} else {
		path, err = m.saveRef()
	}
	if err != nil {
		m.err = err
		return m, nil
	}

	m.result = Result{Saved: true, Path: path}
	m.quitting = true
	return m, tea.Quit
}

// saveRef builds the note from the seed (so unshown fields like slug/draft are
// preserved) overlaid with the edited fields, then writes it. A new note gets
// today's date; editing an existing one preserves the original date and stamps
// updated.
func (m Model) saveRef() (string, error) {
	n := m.params.Seed
	n.Title = strings.TrimSpace(m.value("title"))
	n.Type = note.TypeRef
	n.Tags = field.ParseList(m.value("tags"))
	n.Links = field.ParseList(m.value("links"))
	n.Body = m.body.Value()

	if m.params.IsNew {
		n.Date = m.today()
		n.Updated = ""
	} else {
		if n.Date == "" {
			n.Date = m.today()
		}
		n.Updated = m.today()
	}

	path := m.targetPath()
	if err := note.Write(path, n); err != nil {
		return "", err
	}
	return path, nil
}

// saveLog appends a timestamped block to today's log file (which the caller has
// already ensured exists) and rewrites it atomically.
func (m Model) saveLog() (string, error) {
	path := m.params.Path
	existing, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	// Ensure the file ends in exactly one newline so the new entry starts on a
	// fresh line, flush against the previous entry (a tight timeline).
	if n := len(existing); n > 0 && existing[n-1] != '\n' {
		existing = append(existing, '\n')
	}
	return path, note.WriteAtomic(path, append(existing, m.logEntry()...))
}

// logEntry renders a log entry in the same bulleted timeline format as the
// quick-capture path: "- HH:MM  first line #tags", with any further lines
// indented two spaces so they stay part of the same list item.
func (m Model) logEntry() []byte {
	head := "- " + time.Now().Format("15:04")

	var tags strings.Builder
	for _, t := range field.ParseList(m.value("tags")) {
		tags.WriteString(" #" + t)
	}

	lines := strings.Split(strings.TrimRight(m.body.Value(), "\n"), "\n")
	var b strings.Builder
	if first := lines[0]; first != "" {
		b.WriteString(head + "  " + first + tags.String() + "\n")
	} else {
		b.WriteString(head + tags.String() + "\n")
	}
	// Remaining lines become indented continuations of the same list item.
	for _, ln := range lines[1:] {
		if strings.TrimSpace(ln) == "" {
			b.WriteString("\n")
			continue
		}
		b.WriteString("  " + ln + "\n")
	}
	return []byte(b.String())
}

// targetPath is where the note will be written. A new ref follows its (possibly
// edited) title's slug; everything else keeps the path it was opened with.
func (m Model) targetPath() string {
	if m.params.Mode == ModeRef && m.params.IsNew {
		return filepath.Join(m.params.Root, "ref", note.Slugify(m.value("title"))+".md")
	}
	return m.params.Path
}

// today returns the injected date or falls back to the wall clock.
func (m Model) today() string {
	if m.params.Today != "" {
		return m.params.Today
	}
	return time.Now().Format("2006-01-02")
}

// handoff persists the current buffer, then hands the file to $EDITOR via
// tea.ExecProcess so the user can continue in their editor. When $EDITOR
// returns, the file on disk is authoritative and the TUI exits.
func (m Model) handoff() (tea.Model, tea.Cmd) {
	var (
		path string
		err  error
	)
	switch m.params.Mode {
	case ModeLog:
		path = m.params.Path
		if strings.TrimSpace(m.body.Value()) != "" {
			path, err = m.saveLog()
		}
	default:
		if strings.TrimSpace(m.value("title")) == "" {
			m.err = errors.New("a ref note needs a title")
			return m, nil
		}
		path, err = m.saveRef()
	}
	if err != nil {
		m.err = err
		return m, nil
	}

	editor := m.params.Editor
	if editor == "" {
		editor = "vi"
	}
	m.result = Result{Saved: true, Path: path, Handoff: true}
	c := exec.Command(editor, path)
	return m, tea.ExecProcess(c, func(err error) tea.Msg { return editorFinishedMsg{err} })
}
