package note

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestMarshalFrontMatter(t *testing.T) {
	tests := []struct {
		name string
		in   Note
		want string
	}{
		{
			name: "log note with empty tags",
			in:   Note{Title: "Sun 5 Jul 2026", Date: "2026-07-05", Type: TypeLog, Tags: []string{}},
			want: "---\ntitle: Sun 5 Jul 2026\ndate: \"2026-07-05\"\ntype: log\ntags: []\n---\n\n",
		},
		{
			name: "ref note with tags and links",
			in: Note{
				Title: "Vector Clocks", Date: "2026-07-05", Type: TypeRef,
				Tags: []string{"distributed", "time"}, Links: []string{"lamport-timestamps"},
				Body: "# Vector Clocks\n\nbody text\n",
			},
			want: "---\ntitle: Vector Clocks\ndate: \"2026-07-05\"\ntype: ref\n" +
				"tags:\n    - distributed\n    - time\nlinks:\n    - lamport-timestamps\n---\n\n" +
				"# Vector Clocks\n\nbody text\n",
		},
		{
			name: "edited ref preserves date and stamps updated",
			in: Note{
				Title: "CRDTs", Date: "2026-01-02", Updated: "2026-07-05", Type: TypeRef,
				Tags: []string{}, Body: "body\n",
			},
			want: "---\ntitle: CRDTs\ndate: \"2026-01-02\"\nupdated: \"2026-07-05\"\ntype: ref\ntags: []\n---\n\nbody\n",
		},
		{
			name: "draft and private flags emit",
			in:   Note{Title: "WIP", Date: "2026-07-05", Type: TypeRef, Tags: []string{}, Draft: true, Private: true},
			want: "---\ntitle: WIP\ndate: \"2026-07-05\"\ntype: ref\ntags: []\ndraft: true\nprivate: true\n---\n\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Marshal(tt.in)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}
			if string(got) != tt.want {
				t.Errorf("Marshal mismatch\n got:\n%q\nwant:\n%q", got, tt.want)
			}
		})
	}
}

func TestRoundTrip(t *testing.T) {
	// The writer/reader contract: what jot marshals, index (and jot re-editing)
	// must parse back to the same fields.
	in := Note{
		Title: "Merkle Trees", Date: "2026-01-02", Updated: "2026-07-05", Type: TypeRef,
		Tags: []string{"crypto", "hashing"}, Links: []string{"hash-functions"},
		Slug: "merkle-trees", Body: "# Merkle Trees\n\nA hash tree.\n",
	}
	data, err := Marshal(in)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	got, err := Parse(data)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !reflect.DeepEqual(got, in) {
		t.Errorf("round trip mismatch\n got: %+v\nwant: %+v", got, in)
	}
}

func TestParseNoFrontMatter(t *testing.T) {
	n, err := Parse([]byte("just a body, no fence\n"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if n.Body != "just a body, no fence\n" {
		t.Errorf("body = %q", n.Body)
	}
	if n.Title != "" {
		t.Errorf("expected empty title, got %q", n.Title)
	}
}

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Vector Clocks":                 "vector-clocks",
		"Conflict-free Replicated Data": "conflict-free-replicated-data",
		"  Trailing/Leading  ":          "trailing-leading",
		"C++ & Rust: a comparison!":     "c-rust-a-comparison",
		"snake_case_thing":              "snake-case-thing",
		"already-a-slug":                "already-a-slug",
	}
	for in, want := range cases {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWriteAtomic(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sub", "note.md")
	if err := WriteAtomic(path, []byte("hello")); err != nil {
		t.Fatalf("WriteAtomic: %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(got) != "hello" {
		t.Errorf("content = %q", got)
	}
	// No temp files should be left behind in the target directory.
	entries, _ := os.ReadDir(filepath.Dir(path))
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".jot-") {
			t.Errorf("leftover temp file: %s", e.Name())
		}
	}
}
