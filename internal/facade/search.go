package facade

import (
	"context"
	"strings"

	"github.com/FuzzySlipper/den-wiki/internal/grep"
)

const (
	// defaultSearchLimit is OK's own limit when a search gives none.
	defaultSearchLimit = 20
	// maxPhraseHits bounds how many pages a phrase puts first, so a common
	// one does not push out everything OK ranked.
	maxPhraseHits = 5
)

// search runs OK's search and puts the pages that hold the whole query as a
// phrase first. OK adds up a score for each word, "the" and "in" included,
// so a sentence can rank the page it is the title of behind dozens of short
// pages that share only such words (#12654).
func (w *wiki) search(ctx context.Context, identity string, args map[string]any) (map[string]any, error) {
	res, err := w.call(ctx, identity, "search", args)
	if err != nil {
		return nil, err
	}
	query, _ := args["query"].(string)
	hits, err := grep.Phrase(w.dir, query)
	if err != nil || len(hits) == 0 {
		return res, nil // OK's order stands without the phrase
	}
	limit, _ := args["limit"].(int)
	if limit <= 0 {
		limit = defaultSearchLimit
	}
	res["results"] = phraseFirst(res["results"], hits, args["intent"] == "omnibar", limit)
	return res, nil
}

// phraseFirst moves the results named in hits to the front, in hits' order,
// adds those OK did not return, and keeps at most limit results.
func phraseFirst(results any, hits []grep.PhraseHit, titlesOnly bool, limit int) []any {
	ranked, _ := results.([]any)
	byDoc := map[string]map[string]any{}
	for _, r := range ranked {
		if m, ok := r.(map[string]any); ok && str(m, "kind") == "page" {
			byDoc[resultDoc(m)] = m
		}
	}
	var out []any
	moved := map[string]bool{}
	for _, h := range hits {
		if len(out) == maxPhraseHits {
			break
		}
		if titlesOnly && h.Where != grep.InTitle {
			continue
		}
		doc := strings.TrimSuffix(h.Path, ".md")
		m := byDoc[doc]
		if m == nil {
			title := h.Title
			if title == "" {
				title = doc
			}
			m = map[string]any{"kind": "page", "docName": doc, "path": h.Path, "title": title}
		}
		m["phrase"] = h.Where
		moved[doc] = true
		out = append(out, m)
	}
	for _, r := range ranked {
		if m, ok := r.(map[string]any); ok && str(m, "kind") == "page" && moved[resultDoc(m)] {
			continue
		}
		out = append(out, r)
	}
	return out[:min(len(out), limit)]
}

// resultDoc is a search result's document name, without .md.
func resultDoc(m map[string]any) string {
	doc := str(m, "docName")
	if doc == "" {
		doc = str(m, "path")
	}
	return strings.TrimSuffix(doc, ".md")
}
