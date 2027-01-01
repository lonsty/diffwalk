package ui

import (
	"reflect"
	"strings"
	"testing"
)

// oldHelpMatches is the reference per-call field matching (lowercases every
// field on every match) used to check the precomputed cache returns the same
// result.
func oldHelpMatches(e keyEntry, query string) bool {
	// Independent multi-term reference: split the trimmed lowercase query on
	// whitespace and require every term to be a substring of some field.
	fields := make([]string, 0, 3+len(e.Notes))
	fields = append(fields, e.Keys, e.Long, e.Short)
	fields = append(fields, e.Notes...)
	terms := strings.Fields(strings.ToLower(strings.TrimSpace(query)))
	if len(terms) == 0 {
		return true
	}
	for _, t := range terms {
		hit := false
		for _, f := range fields {
			if strings.Contains(strings.ToLower(f), t) {
				hit = true
				break
			}
		}
		if !hit {
			return false
		}
	}
	return true
}

func TestHelpSearchLowerCacheMatchesReference(t *testing.T) {
	if len(keymapSearchLower) != len(keymap) {
		t.Fatalf("cache len=%d want keymap len=%d", len(keymapSearchLower), len(keymap))
	}
	queries := []string{"move", "MOVE", "tree", "diff", "提交", "esc", "x", "zzz-no-match", "tree sort", "sort tree", "tree zzz", "  sort  "}
	for _, q := range queries {
		ql := strings.ToLower(strings.TrimSpace(q))
		for i, e := range keymap {
			want := oldHelpMatches(e, q)
			got := helpEntryMatchesLowered(i, ql)
			if got != want {
				t.Fatalf("query %q entry %q: lowered=%v want %v", q, e.ID, got, want)
			}
			if legacy := helpEntryMatches(e, q); legacy != want {
				t.Fatalf("query %q entry %q: helpEntryMatches=%v want %v", q, e.ID, legacy, want)
			}
		}
	}
}

func TestHelpKeymapLinesForMatchesReferenceFilter(t *testing.T) {
	m := testModel(0)
	m.width = 120
	// Reference: rows built by filtering each entry with the old matcher.
	reference := func(query string) []string {
		q := strings.TrimSpace(query)
		var out []string
		for _, sec := range helpSections {
			var rows []string
			for _, e := range keymap {
				if e.HelpSec != sec {
					continue
				}
				if q != "" && !oldHelpMatches(e, q) {
					continue
				}
				rows = append(rows, m.helpEntryRowsQuery(e.Keys, e.Long, e.Notes, q)...)
			}
			if len(rows) == 0 {
				continue
			}
			if len(out) > 0 {
				out = append(out, "")
			}
			out = append(out, m.helpSectionHeader(sec))
			out = append(out, rows...)
		}
		return out
	}
	for _, q := range []string{"", "move", "MOVE", "tree", "无匹配项", "sort cycle", "cycle sort", "cycle zzz"} {
		got := m.helpKeymapLinesFor(q)
		want := reference(q)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("query %q: got %d lines want %d", q, len(got), len(want))
		}
	}
}
