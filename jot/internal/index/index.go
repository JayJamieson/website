// Package index parses the notes tree into the shared note.Note type for the
// indexer. It is the read end of the same schema jot writes: front matter is
// decoded through internal/note, and the derived fields (slug, links, words,
// url) are computed here.
package index

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/JayJamieson/jot/internal/note"
)

// wikilink matches a [[target]] reference in the body.
var wikilink = regexp.MustCompile(`\[\[([^\]]+)\]\]`)

// Parse walks root for *.md notes and returns them as note.Note values with
// slug, type, links, words and url resolved. _index.md files and notes marked
// draft or private are skipped. Results are sorted by slug so the resulting
// Parquet is byte-stable across runs when the content is unchanged.
func Parse(root string) ([]note.Note, error) {
	contentRoot := filepath.Dir(root) // Hugo drops the "content/" prefix from URLs

	var notes []note.Note
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".md") {
			return nil
		}
		if filepath.Base(path) == "_index.md" {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		n, err := note.Parse(data)
		if err != nil {
			return err
		}
		if n.Draft || n.Private {
			return nil
		}

		if n.Type == "" {
			n.Type = inferType(path)
		}
		n.Slug = resolveSlug(n, path)
		n.Links = resolveLinks(n)
		n.Words = len(strings.Fields(n.Body))
		n.URL = deriveURL(contentRoot, path)

		notes = append(notes, n)
		return nil
	})
	if err != nil {
		return nil, err
	}

	sort.Slice(notes, func(i, j int) bool { return notes[i].Slug < notes[j].Slug })
	return notes, nil
}

// inferType derives the note type from its location when front matter omits it.
func inferType(path string) string {
	p := filepath.ToSlash(path)
	switch {
	case strings.Contains(p, "/log/"):
		return note.TypeLog
	case strings.Contains(p, "/ref/"):
		return note.TypeRef
	}
	return ""
}

// resolveSlug prefers an explicit slug, then the date for log files, then the
// filename — all normalised.
func resolveSlug(n note.Note, path string) string {
	if n.Slug != "" {
		return note.Slugify(n.Slug)
	}
	if n.Type == note.TypeLog && n.Date != "" {
		return note.Slugify(n.Date)
	}
	base := strings.TrimSuffix(filepath.Base(path), ".md")
	return note.Slugify(base)
}

// resolveLinks unions the front-matter links with every [[wikilink]] in the
// body, normalises each to a slug, and de-duplicates while preserving order.
func resolveLinks(n note.Note) []string {
	var out []string
	seen := map[string]bool{}
	add := func(raw string) {
		s := note.Slugify(raw)
		if s == "" || seen[s] {
			return
		}
		seen[s] = true
		out = append(out, s)
	}
	for _, l := range n.Links {
		add(l)
	}
	for _, m := range wikilink.FindAllStringSubmatch(n.Body, -1) {
		add(m[1])
	}
	return out
}

// deriveURL builds the site-relative permalink from the file path, matching
// Hugo's default section routing: content/notes/ref/foo.md → /notes/ref/foo/.
func deriveURL(contentRoot, path string) string {
	rel, err := filepath.Rel(contentRoot, path)
	if err != nil {
		rel = path
	}
	p := filepath.ToSlash(rel)
	p = strings.TrimSuffix(p, ".md")
	p = strings.TrimSuffix(p, "/index")
	p = strings.TrimSuffix(p, "/_index")
	return "/" + p + "/"
}
