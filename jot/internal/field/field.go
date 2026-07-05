// Package field is the single source of truth for a note's editable fields.
// The CLI flags and the TUI input panel are both generated from this one
// registry, so adding a field in one place surfaces it in both.
package field

import "strings"

// Kind is how a field's value is entered and stored.
type Kind int

const (
	// String is a single-line free-text value (e.g. the title).
	String Kind = iota
	// List is a comma-separated value stored as a []string (tags, links).
	List
	// Enum is a value constrained to a fixed set (the type).
	Enum
)

// Field describes one editable note field.
type Field struct {
	Name        string   // internal key ("title", "tags", "links", "type")
	Flag        string   // CLI flag name; "" means positional (title) or none
	Label       string   // human label for the TUI
	Placeholder string   // TUI placeholder text
	Kind        Kind     // how the value is parsed
	Enum        []string // allowed values when Kind == Enum
	Panel       bool     // rendered as an input in the TUI panel
}

// registry is the ordered set of fields. Order is the CLI/TUI presentation
// order. `type` is carried by the invocation (jot vs jot ref) rather than
// edited, so it is not shown in the panel — see the kickoff note.
var registry = []Field{
	{Name: "title", Flag: "", Label: "Title", Placeholder: "note title", Kind: String, Panel: true},
	{Name: "tags", Flag: "t", Label: "Tags", Placeholder: "comma, separated", Kind: List, Panel: true},
	{Name: "links", Flag: "l", Label: "Links", Placeholder: "slugs or [[targets]] to link", Kind: List, Panel: true},
	{Name: "type", Flag: "", Label: "Type", Kind: Enum, Enum: []string{"ref", "log"}, Panel: false},
}

// All returns the full registry in presentation order.
func All() []Field { return registry }

// Panel returns the fields rendered as inputs in the TUI, in order.
func Panel() []Field {
	out := make([]Field, 0, len(registry))
	for _, f := range registry {
		if f.Panel {
			out = append(out, f)
		}
	}
	return out
}

// Flags returns the fields that map to a named CLI flag, in order.
func Flags() []Field {
	out := make([]Field, 0, len(registry))
	for _, f := range registry {
		if f.Flag != "" {
			out = append(out, f)
		}
	}
	return out
}

// Get returns the field with the given name.
func Get(name string) (Field, bool) {
	for _, f := range registry {
		if f.Name == name {
			return f, true
		}
	}
	return Field{}, false
}

// ParseList splits a comma-separated flag value into a trimmed, de-duplicated,
// empty-free slice. A blank input yields an empty (non-nil) slice.
func ParseList(s string) []string {
	out := []string{}
	seen := map[string]bool{}
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" || seen[part] {
			continue
		}
		seen[part] = true
		out = append(out, part)
	}
	return out
}

// JoinList renders a []string back to a comma-separated string for a text input.
func JoinList(v []string) string { return strings.Join(v, ", ") }
