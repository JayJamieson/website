package index

import (
	"reflect"
	"testing"
)

func TestParseFixtures(t *testing.T) {
	notes, err := Parse("testdata/notes")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}

	// _index.md, draft and private notes are skipped.
	bySlug := map[string]int{}
	for i, n := range notes {
		bySlug[n.Slug] = i
	}
	for _, gone := range []string{"notes", "wip", "secret"} {
		if _, ok := bySlug[gone]; ok {
			t.Errorf("slug %q should have been skipped", gone)
		}
	}

	wantSlugs := []string{"2026-07-05", "crdts", "my-custom-slug", "vector-clocks"}
	gotSlugs := make([]string, len(notes))
	for i, n := range notes {
		gotSlugs[i] = n.Slug
	}
	if !reflect.DeepEqual(gotSlugs, wantSlugs) {
		t.Fatalf("slugs (should be sorted) = %v, want %v", gotSlugs, wantSlugs)
	}

	// vector-clocks: FM link + body wikilinks, de-duplicated & slugified.
	vc := notes[bySlug["vector-clocks"]]
	wantLinks := []string{"lamport-timestamps", "crdts"}
	if !reflect.DeepEqual(vc.Links, wantLinks) {
		t.Errorf("vector-clocks links = %v, want %v", vc.Links, wantLinks)
	}
	if vc.Type != "ref" {
		t.Errorf("vector-clocks type = %q, want ref", vc.Type)
	}
	if vc.URL != "/notes/ref/vector-clocks/" {
		t.Errorf("vector-clocks url = %q", vc.URL)
	}
	if vc.Date != "2026-01-02" || vc.Updated != "2026-07-05" {
		t.Errorf("vector-clocks dates = %q / %q", vc.Date, vc.Updated)
	}
	if vc.Words == 0 {
		t.Error("vector-clocks should have a non-zero word count")
	}

	// explicit slug wins over filename.
	ex := notes[bySlug["my-custom-slug"]]
	if ex.Slug != "my-custom-slug" {
		t.Errorf("explicit slug = %q", ex.Slug)
	}

	// log note: type inferred from path, slug from date, url reflects section.
	lg := notes[bySlug["2026-07-05"]]
	if lg.Type != "log" {
		t.Errorf("log type = %q, want log (inferred from path)", lg.Type)
	}
	if lg.URL != "/notes/log/2026/2026-07-05/" {
		t.Errorf("log url = %q", lg.URL)
	}
	if !reflect.DeepEqual(lg.Links, []string{"crdts"}) {
		t.Errorf("log links = %v, want [crdts]", lg.Links)
	}
}

func TestParseDeterministicOrder(t *testing.T) {
	a, err := Parse("testdata/notes")
	if err != nil {
		t.Fatal(err)
	}
	b, err := Parse("testdata/notes")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(a, b) {
		t.Error("Parse should be deterministic across runs")
	}
}
