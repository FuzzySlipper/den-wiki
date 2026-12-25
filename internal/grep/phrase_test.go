package grep

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPhrase(t *testing.T) {
	root := t.TempDir()
	for rel, src := range map[string]string{
		"wiki/alias.md":   "---\ntitle: Small cubes\naliases: [ Those tiny voxels in the Doom test ]\n---\n\nCubes.\n",
		"wiki/heading.md": "---\ntitle: Names\n---\n\n## Those tiny voxels in the Doom test\n",
		"wiki/fenced.md":  "---\ntitle: Fenced\n---\n\n```\n# tiny voxels in\n```\n",
		"wiki/wrapped.md": "---\ntitle: Wrapped\n---\n\nWe saw those tiny voxels in\nthe Doom test, twice.\n",
		"wiki/part.md":    "---\ntitle: Those tiny voxels in the Doom tests\n---\n",
		"sources/s/a.md":  "---\ntitle: Report\n---\n\nthose tiny voxels in the doom test\n",
		"trails/run.md":   "---\ntype: trail\n---\n\n| those tiny voxels in the Doom test | wiki_search |\n",
	} {
		p := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	alias := PhraseHit{"wiki/alias.md", "Small cubes", InTitle}
	heading := PhraseHit{"wiki/heading.md", "Names", InHeading}
	for _, c := range []struct {
		name, query string
		want        []PhraseHit
	}{
		{"a sentence", ` "those tiny  voxels in the Doom test?" `, []PhraseHit{
			alias, heading,
			{"wiki/wrapped.md", "Wrapped", InText},
			{"sources/s/a.md", "Report", InText},
		}},
		{"three words: titles and headings only", "tiny voxels in", []PhraseHit{
			alias, {"wiki/part.md", "Those tiny voxels in the Doom tests", InTitle}, heading,
		}},
		{"two words", "tiny voxels", nil},
		{"nothing", "?!", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := Phrase(root, c.query)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Errorf("got %+v\nwant %+v", got, c.want)
			}
		})
	}
}
