package grep

import (
	"bytes"
	"os"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/FuzzySlipper/den-wiki/internal/content"
)

// Where a phrase was found in a file, best first.
const (
	InTitle   = "title" // the title or an alias
	InHeading = "heading"
	InText    = "text"
)

const (
	// minPhrase is the shortest query, in words, looked for as a phrase.
	// Shorter ones name a subject, which ranked search handles.
	minPhrase = 3
	// minTextPhrase is the shortest looked for in running text too: a few
	// words in passing say little about a page, a sentence says a lot.
	minTextPhrase = 5
)

// PhraseHit is a file that holds a whole query word for word.
type PhraseHit struct {
	Path  string
	Title string
	Where string
}

// Phrase finds the files under root that hold query as one phrase, ignoring
// case, line breaks and the punctuation around it: title and alias matches
// first, then headings, then running text, each wiki/, sources/, trails/ in
// path order. Text matches in trails are left out, because trails record the
// queries of earlier runs word for word. A query too short to be a phrase
// finds nothing.
func Phrase(root, query string) ([]PhraseHit, error) {
	words := strings.Fields(strings.TrimFunc(query, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	}))
	if len(words) < minPhrase {
		return nil, nil
	}
	lower := make([][]byte, len(words))
	for i, w := range words {
		lower[i] = bytes.ToLower([]byte(w))
	}
	re, err := phraseRe(words)
	if err != nil {
		return nil, err
	}
	r, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	files, err := scopeFiles(r, Scope{})
	if err != nil {
		return nil, err
	}
	var titles, heads, texts []PhraseHit
	for _, rel := range files {
		src, err := r.ReadFile(rel)
		if err != nil || !holdsAll(src, lower) || !re.Match(src) {
			continue
		}
		fm, body, err := content.Split(src)
		if err != nil {
			body = src
		}
		h := PhraseHit{Path: rel, Title: fm.Str("title")}
		switch {
		case slices.ContainsFunc(append(fm.List("aliases"), h.Title), re.MatchString):
			h.Where = InTitle
			titles = append(titles, h)
		case inHeading(string(body), re):
			h.Where = InHeading
			heads = append(heads, h)
		case len(words) >= minTextPhrase && !strings.HasPrefix(rel, "trails/") && re.Match(body):
			h.Where = InText
			texts = append(texts, h)
		}
	}
	return slices.Concat(titles, heads, texts), nil
}

// holdsAll reports whether src holds every word, ignoring case. It rules out
// nearly every file at a small part of what the phrase's regexp costs.
func holdsAll(src []byte, lower [][]byte) bool {
	src = bytes.ToLower(src)
	for _, w := range lower {
		if !bytes.Contains(src, w) {
			return false
		}
	}
	return true
}

func phraseRe(words []string) (*regexp.Regexp, error) {
	quoted := make([]string, len(words))
	for i, w := range words {
		quoted[i] = regexp.QuoteMeta(w)
	}
	// Whole words only: "art of war" is not in "part of warfare".
	const start, end = `(?:^|[^\pL\pN])`, `(?:$|[^\pL\pN])`
	return regexp.Compile(`(?i)` + start + strings.Join(quoted, `\s+`) + end)
}

func inHeading(body string, re *regexp.Regexp) bool {
	var f fence
	for _, l := range strings.Split(body, "\n") {
		if f.step(l) {
			continue
		}
		if h, ok := parseHeading(l); ok && re.MatchString(h.text) {
			return true
		}
	}
	return false
}
