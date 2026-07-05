// Package note defines the on-disk note schema shared by jot (the writer) and
// index (the reader). One struct, one set of yaml tags: the file format cannot
// drift between the tool that captures notes and the tool that indexes them.
package note

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Type values for Note.Type.
const (
	TypeLog = "log"
	TypeRef = "ref"
)

// Note is a single note: front-matter fields plus the markdown Body. Dates are
// kept as raw YYYY-MM-DD strings — the indexer casts them to DATE in SQL, and
// keeping them as strings avoids time.Time round-tripping in the front matter.
type Note struct {
	Title   string   `yaml:"title"`
	Date    string   `yaml:"date"`
	Updated string   `yaml:"updated,omitempty"`
	Type    string   `yaml:"type,omitempty"`
	Tags    []string `yaml:"tags"`
	Links   []string `yaml:"links,omitempty"`
	Draft   bool     `yaml:"draft,omitempty"`
	Private bool     `yaml:"private,omitempty"`
	Slug    string   `yaml:"slug,omitempty"`

	// Body is the markdown after the front matter. It is never marshalled into
	// the YAML block (yaml:"-"); Marshal appends it verbatim.
	Body string `yaml:"-"`

	// Words and URL are derived by the indexer, not stored in front matter and
	// never written by jot. They live here so index.Parse can return []Note
	// (the shared type) with the columns cmd/index appends.
	Words int    `yaml:"-"`
	URL   string `yaml:"-"`
}

// ErrNoFrontMatter is returned when data does not begin with a "---" fence.
var ErrNoFrontMatter = errors.New("note: no front matter")

const fence = "---"

// Marshal renders a Note as a Hugo-ready markdown document: a YAML front-matter
// block delimited by "---" fences, a blank line, then the body.
func Marshal(n Note) ([]byte, error) {
	fm, err := yaml.Marshal(n)
	if err != nil {
		return nil, err
	}
	var b bytes.Buffer
	b.WriteString(fence + "\n")
	b.Write(fm)
	b.WriteString(fence + "\n\n")
	b.WriteString(n.Body)
	return b.Bytes(), nil
}

// SplitFrontMatter separates the YAML front-matter block from the body. data
// must open with a "---" fence; fm is the bytes between the fences and body is
// everything after the closing fence's line (leading blank line trimmed once).
func SplitFrontMatter(data []byte) (fm, body []byte, err error) {
	s := string(data)
	s = strings.TrimPrefix(s, "\ufeff") // tolerate a UTF-8 BOM
	if !(strings.HasPrefix(s, fence+"\n") || strings.HasPrefix(s, fence+"\r\n")) {
		return nil, data, ErrNoFrontMatter
	}
	// Drop the opening fence line.
	rest := s[strings.IndexByte(s, '\n')+1:]
	// Find the closing fence: a line that is exactly "---".
	lines := strings.SplitAfter(rest, "\n")
	var fmB strings.Builder
	for i, ln := range lines {
		trimmed := strings.TrimRight(ln, "\r\n")
		if trimmed == fence {
			bodyStr := strings.Join(lines[i+1:], "")
			bodyStr = strings.TrimPrefix(bodyStr, "\n")
			bodyStr = strings.TrimPrefix(bodyStr, "\r\n")
			return []byte(fmB.String()), []byte(bodyStr), nil
		}
		fmB.WriteString(ln)
	}
	return nil, data, ErrNoFrontMatter
}

// Parse decodes a full note document into a Note. A missing front-matter fence
// is not fatal: the whole input becomes the body.
func Parse(data []byte) (Note, error) {
	var n Note
	fm, body, err := SplitFrontMatter(data)
	if err != nil {
		n.Body = string(data)
		return n, nil
	}
	if err := yaml.Unmarshal(fm, &n); err != nil {
		return n, err
	}
	n.Body = string(body)
	return n, nil
}

// Read parses the note at path.
func Read(path string) (Note, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Note{}, err
	}
	return Parse(data)
}

// WriteAtomic writes data to path via a temp file in the same directory and a
// rename, so a process killed mid-write can never leave a half-written note.
func WriteAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".jot-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // no-op once renamed away

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}

// Write marshals n and writes it atomically to path.
func Write(path string, n Note) error {
	data, err := Marshal(n)
	if err != nil {
		return err
	}
	return WriteAtomic(path, data)
}

// Slugify normalises a title into a slug: lowercase, spaces and underscores
// collapse to single hyphens, other punctuation is stripped.
func Slugify(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	prevDash := false
	for _, r := range s {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'):
			b.WriteRune(r)
			prevDash = false
		case r == ' ' || r == '-' || r == '_' || r == '/':
			if b.Len() > 0 && !prevDash {
				b.WriteByte('-')
				prevDash = true
			}
		default:
			// strip punctuation and everything else
		}
	}
	return strings.Trim(b.String(), "-")
}
