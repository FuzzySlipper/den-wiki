package facade

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSearchPutsPhraseFirst(t *testing.T) {
	dir := t.TempDir()
	for rel, src := range map[string]string{
		"wiki/cubes.md": "---\ntitle: Small cubes\naliases: [ those tiny voxels in the Doom test ]\n---\n",
		"wiki/names.md": "---\ntitle: Names\n---\n\n## Those tiny voxels in the Doom test\n",
		"wiki/other.md": "---\ntitle: The test\n---\n",
	} {
		p := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// OK ranks an unrelated page first, the titled page last, and leaves the
	// page with the heading out.
	ok := &countingWiki{answers: map[string]string{"search": `{"results":[
		{"kind":"page","path":"wiki/other","title":"The test","score":4000},
		{"kind":"file","path":"wiki/a.png","score":3500},
		{"kind":"page","path":"wiki/cubes","title":"Small cubes","score":3000}]}`}}
	h := newHarnessWith(t, ok, dir)

	const sentence = "those tiny voxels in the Doom test"
	for _, c := range []struct {
		name string
		args map[string]any
		want []string
	}{
		{"sentence", map[string]any{"query": sentence}, []string{"wiki/cubes.md title", "wiki/names.md heading", "wiki/other.md ", "wiki/a.png "}},
		{"limit", map[string]any{"query": sentence, "limit": 2}, []string{"wiki/cubes.md title", "wiki/names.md heading"}},
		{"titles only", map[string]any{"query": sentence, "titles_only": true}, []string{"wiki/cubes.md title", "wiki/other.md ", "wiki/a.png "}},
		{"no phrase", map[string]any{"query": "tiny voxels"}, []string{"wiki/other.md ", "wiki/a.png ", "wiki/cubes.md "}},
	} {
		t.Run(c.name, func(t *testing.T) {
			res, isErr := h.call(t, "agent", "wiki_search", c.args)
			if isErr {
				t.Fatalf("%v", res)
			}
			var got []string
			for _, r := range listOf(res["results"]) {
				got = append(got, str(r, "path")+" "+str(r, "phrase"))
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %q\nwant %q", got, c.want)
			}
		})
	}

	hits, err := NewReaderBackend(ok, dir).Search(context.Background(), sentence, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(hits) != 3 || hits[0].Path != "wiki/cubes.md" || hits[1].Path != "wiki/names.md" || hits[1].Title != "Names" {
		t.Errorf("reader hits %+v", hits)
	}
}
