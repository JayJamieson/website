package tui

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/JayJamieson/jot/internal/note"
)

func TestSaveNewRefUsesTodayNoUpdated(t *testing.T) {
	root := t.TempDir()
	m := New(Params{
		Mode: ModeRef, Root: root, Today: "2026-07-05", IsNew: true,
		Path: filepath.Join(root, "ref", "vector-clocks.md"),
		Seed: note.Note{Title: "Vector Clocks", Type: note.TypeRef, Tags: []string{"distributed"}, Body: "# Vector Clocks\n\n"},
	})

	next, _ := m.save()
	res := next.(Model).result
	if !res.Saved {
		t.Fatalf("expected save to succeed; err=%v", next.(Model).err)
	}

	n, err := note.Read(res.Path)
	if err != nil {
		t.Fatalf("read saved note: %v", err)
	}
	if n.Date != "2026-07-05" {
		t.Errorf("date = %q, want today", n.Date)
	}
	if n.Updated != "" {
		t.Errorf("new note should have no updated, got %q", n.Updated)
	}
	if n.Type != note.TypeRef || n.Title != "Vector Clocks" {
		t.Errorf("unexpected note: %+v", n)
	}
}

func TestSaveExistingRefPreservesDateStampsUpdated(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "ref", "crdts.md")
	// An existing note created back in January, with a slug in front matter.
	orig := note.Note{Title: "CRDTs", Date: "2026-01-02", Type: note.TypeRef, Tags: []string{"old"}, Slug: "crdts", Body: "old body\n"}
	if err := note.Write(path, orig); err != nil {
		t.Fatal(err)
	}

	seed, _ := note.Read(path)
	m := New(Params{Mode: ModeRef, Root: root, Path: path, Today: "2026-07-05", IsNew: false, Seed: seed})
	// Edit the body.
	m.body.SetValue("new body\n")

	next, _ := m.save()
	if !next.(Model).result.Saved {
		t.Fatalf("save failed: %v", next.(Model).err)
	}

	n, _ := note.Read(path)
	if n.Date != "2026-01-02" {
		t.Errorf("date should be preserved, got %q", n.Date)
	}
	if n.Updated != "2026-07-05" {
		t.Errorf("updated should be stamped today, got %q", n.Updated)
	}
	if n.Slug != "crdts" {
		t.Errorf("unshown slug field should be preserved, got %q", n.Slug)
	}
	if n.Body != "new body\n" {
		t.Errorf("body = %q", n.Body)
	}
}

func TestSaveNewRefFollowsEditedTitleSlug(t *testing.T) {
	root := t.TempDir()
	m := New(Params{
		Mode: ModeRef, Root: root, Today: "2026-07-05", IsNew: true,
		Path: filepath.Join(root, "ref", "old-title.md"),
		Seed: note.Note{Title: "Old Title", Type: note.TypeRef, Tags: []string{}},
	})
	// Focus the title and change it.
	m = step(m, tabKey())
	m.inputs[0].SetValue("Brand New Title")

	next, _ := m.save()
	res := next.(Model).result
	want := filepath.Join(root, "ref", "brand-new-title.md")
	if res.Path != want {
		t.Errorf("saved path = %q, want %q", res.Path, want)
	}
	if _, err := os.Stat(want); err != nil {
		t.Errorf("expected file at %q: %v", want, err)
	}
}

func TestSaveRefRequiresTitle(t *testing.T) {
	root := t.TempDir()
	m := New(Params{Mode: ModeRef, Root: root, Today: "2026-07-05", IsNew: true, Seed: note.Note{Type: note.TypeRef}})
	next, _ := m.save()
	if next.(Model).result.Saved {
		t.Error("empty-title ref should not save")
	}
	if next.(Model).err == nil {
		t.Error("expected an error for empty title")
	}
}

func TestSaveLogAppendsDatedBlock(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "log", "2026", "2026-07-05.md")
	// The log file must already exist (the CLI ensures this).
	if err := note.Write(path, note.Note{Title: "Sun 5 Jul 2026", Date: "2026-07-05", Type: note.TypeLog, Tags: []string{}}); err != nil {
		t.Fatal(err)
	}

	m := New(Params{Mode: ModeLog, Root: root, Path: path, Today: "2026-07-05", Seed: note.Note{Type: note.TypeLog, Tags: []string{"idea"}}})
	m.body.SetValue("a longer thought\nover two lines")

	next, _ := m.save()
	if !next.(Model).result.Saved {
		t.Fatalf("save failed: %v", next.(Model).err)
	}

	data, _ := os.ReadFile(path)
	s := string(data)
	if !strings.Contains(s, "type: log") {
		t.Error("original front matter should be preserved")
	}
	// First line is a timeline bullet: "- HH:MM  a longer thought #idea".
	if !regexp.MustCompile(`(?m)^- \d\d:\d\d {2}a longer thought #idea$`).MatchString(s) {
		t.Errorf("expected a bullet entry with inline tags, got:\n%s", s)
	}
	// Second line is an indented continuation, not a new bullet.
	if !strings.Contains(s, "\n  over two lines\n") {
		t.Errorf("second line should be an indented continuation, got:\n%s", s)
	}
	// No double blank line between the front matter and the first entry.
	if strings.Contains(s, "---\n\n\n") {
		t.Errorf("front matter should be followed by a single blank line, got:\n%s", s)
	}
}

func TestLogEntryEmptyBodyIsJustTimeAndTags(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "log", "2026", "2026-07-05.md")
	if err := note.Write(path, note.Note{Title: "x", Date: "2026-07-05", Type: note.TypeLog, Tags: []string{}}); err != nil {
		t.Fatal(err)
	}
	m := New(Params{Mode: ModeLog, Root: root, Path: path, Today: "2026-07-05", Seed: note.Note{Type: note.TypeLog, Tags: []string{"blank"}}})
	// No body set at all — must not panic and must produce a clean bullet.
	next, _ := m.save()
	if !next.(Model).result.Saved {
		t.Fatalf("save failed: %v", next.(Model).err)
	}
	data, _ := os.ReadFile(path)
	if !regexp.MustCompile(`(?m)^- \d\d:\d\d #blank$`).MatchString(string(data)) {
		t.Errorf("empty-body entry should be '- HH:MM #blank', got:\n%s", data)
	}
}
