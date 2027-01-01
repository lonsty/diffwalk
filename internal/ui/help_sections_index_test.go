package ui

import (
	"reflect"
	"strings"
	"testing"
)

func TestKeymapSectionIndexMatchesTableOrder(t *testing.T) {
	for _, sec := range helpSections {
		var want []int
		for i, e := range keymap {
			if e.HelpSec == sec {
				want = append(want, i)
			}
		}
		got := keymapSectionIdx[sec]
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("section %q index = %v, want %v", sec, got, want)
		}
	}
	// Every entry with a HelpSec appears in the index exactly once.
	total := 0
	for _, idx := range keymapSectionIdx {
		total += len(idx)
	}
	wantTotal := 0
	for _, e := range keymap {
		if e.HelpSec != "" {
			wantTotal++
		}
	}
	if total != wantTotal {
		t.Fatalf("indexed %d entries, want %d", total, wantTotal)
	}
}

func TestHelpKeymapLinesForIndexedMatchesFullScan(t *testing.T) {
	m := testModel(0)
	m.width = 120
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
	for _, q := range []string{"", "move", "MOVE", "diff", "tree", "无匹配xyz"} {
		got := m.helpKeymapLinesFor(q)
		want := reference(q)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("query %q: got %d lines want %d", q, len(got), len(want))
		}
	}
}
