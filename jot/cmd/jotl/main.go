// Command jot is a fast note-capture CLI.
//
//	jot "quick thought" -t idea      append a timestamped line to today's log
//	jot                              open today's log in $EDITOR
//	jot ref "Title" -t a,b -l slug   scaffold an evergreen note and edit it
//
// The editable fields (title, tags, links) come from internal/field, so the
// CLI flags below are generated from that one registry. --tui and --editor
// choose how a note is edited; the default is the interactive TUI for ref
// notes and a plain append for log notes.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/JayJamieson/jot/internal/field"
	"github.com/JayJamieson/jot/internal/note"
	"github.com/JayJamieson/jot/internal/tui"
)

type config struct {
	root   string
	editor string
}

// editMode selects how a note is opened for editing.
type editMode int

const (
	modeAuto   editMode = iota // TUI for ref, quick append for log
	modeTUI                    // force the interactive TUI
	modeEditor                 // force $EDITOR
)

func main() {
	cfg := config{
		root:   envOr("JOT_DIR", "content/notes"),
		editor: envOr("EDITOR", "code"),
	}

	args := os.Args[1:]
	sub := "log"
	if len(args) > 0 && args[0] == "ref" {
		sub, args = "ref", args[1:]
	}

	fs := flag.NewFlagSet("jot", flag.ContinueOnError)
	// Field flags are generated from the registry, not hardcoded.
	fieldFlags := map[string]*string{}
	for _, f := range field.Flags() {
		fieldFlags[f.Name] = fs.String(f.Flag, "", f.Label)
	}
	useTUI := fs.Bool("tui", false, "edit in the interactive TUI")
	useEditor := fs.Bool("editor", false, "edit in $EDITOR")

	positionals, err := parseInterleaved(fs, args)
	if err != nil {
		os.Exit(2) // flag package already printed the error
	}

	title := strings.TrimSpace(strings.Join(positionals, " "))
	tags := field.ParseList(*fieldFlags["tags"])
	links := field.ParseList(*fieldFlags["links"])
	mode := resolveMode(*useTUI, *useEditor)

	switch sub {
	case "ref":
		runRef(cfg, title, tags, links, mode)
	default:
		runLog(cfg, title, tags, mode)
	}
}

func resolveMode(tui, editor bool) editMode {
	switch {
	case tui:
		return modeTUI
	case editor:
		return modeEditor
	default:
		return modeAuto
	}
}

// parseInterleaved parses flags that may appear before or after positional
// arguments, so `jot "x" -t a` and `jot -t a "x"` behave the same. The stdlib
// flag package stops at the first non-flag argument; this pulls positionals
// out and re-parses the remainder until nothing is left.
func parseInterleaved(fs *flag.FlagSet, args []string) ([]string, error) {
	var positionals []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		rest := fs.Args()
		if len(rest) == 0 {
			return positionals, nil
		}
		positionals = append(positionals, rest[0])
		args = rest[1:]
	}
}

// runRef opens an evergreen note for editing. A new note is scaffolded from the
// title and flags; an existing one is loaded so its date and unshown front
// matter are preserved. The default is the TUI; --editor opens $EDITOR.
func runRef(cfg config, title string, tags, links []string, mode editMode) {
	if title == "" {
		fail(errors.New(`ref requires a title, e.g. jot ref "Vector clocks" -t distributed`))
	}
	path := filepath.Join(cfg.root, "ref", note.Slugify(title)+".md")

	seed := note.Note{Title: title, Type: note.TypeRef, Tags: tags, Links: links}
	isNew := true
	if existing, err := note.Read(path); err == nil {
		seed, isNew = existing, false // editing: the file's content wins
	}
	if isNew && seed.Body == "" {
		seed.Body = fmt.Sprintf("# %s\n\n", title)
	}

	if mode == modeEditor {
		if isNew {
			seed.Date = today()
			if err := note.Write(path, seed); err != nil {
				fail(err)
			}
			fmt.Println("created →", path)
		}
		edit(cfg, path)
		return
	}

	report(tui.Run(tui.Params{
		Mode: tui.ModeRef, Root: cfg.root, Path: path, Editor: cfg.editor,
		Today: today(), Seed: seed, IsNew: isNew,
	}))
}

// runLog handles the log path: a quick append when text is present, the TUI
// with --tui, otherwise opening today's log in $EDITOR.
func runLog(cfg config, text string, tags []string, mode editMode) {
	now := time.Now()
	path := todayLog(cfg.root, now)
	ensureLog(path, now)

	switch mode {
	case modeTUI:
		report(tui.Run(tui.Params{
			Mode: tui.ModeLog, Root: cfg.root, Path: path, Editor: cfg.editor,
			Today: now.Format("2006-01-02"), Seed: note.Note{Type: note.TypeLog, Tags: tags},
		}))
	case modeEditor:
		edit(cfg, path)
	default:
		if text != "" {
			appendLine(path, logLine(now, text, tags))
			fmt.Println("jotted →", path)
			return
		}
		edit(cfg, path)
	}
}

// report prints the outcome of a TUI session.
func report(res tui.Result, err error) {
	if err != nil {
		fail(err)
	}
	switch {
	case res.Saved:
		fmt.Println("saved →", res.Path)
	case res.Cancelled:
		fmt.Println("cancelled")
	}
}

func todayLog(root string, now time.Time) string {
	return filepath.Join(root, "log", now.Format("2006"), now.Format("2006-01-02")+".md")
}

func ensureLog(path string, now time.Time) {
	if _, err := os.Stat(path); err == nil {
		return
	}
	n := note.Note{
		Title: now.Format("Mon 2 Jan 2006"),
		Date:  now.Format("2006-01-02"),
		Type:  note.TypeLog,
		Tags:  []string{},
	}
	if err := note.Write(path, n); err != nil {
		fail(err)
	}
}

func logLine(now time.Time, text string, tags []string) string {
	line := fmt.Sprintf("- %s  %s", now.Format("15:04"), text)
	for _, t := range tags {
		line += " #" + t
	}
	return line
}

func appendLine(path, line string) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		fail(err)
	}
	defer f.Close()
	if _, err := fmt.Fprintln(f, line); err != nil {
		fail(err)
	}
}

func edit(cfg config, path string) {
	c := exec.Command(cfg.editor, path)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := c.Run(); err != nil {
		fail(err)
	}
}

func today() string { return time.Now().Format("2006-01-02") }

func envOr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "jot:", err)
	os.Exit(1)
}
