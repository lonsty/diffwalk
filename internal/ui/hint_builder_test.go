package ui

import (
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/diff"
)

// refHintGroupItems is the pre-refactor path kept as the byte-exact
// reference: each item becomes a standalone keyHint string and the pieces
// are joined with two spaces.
func refHintGroupItems(m model, items ...hintItem) string {
	parts := make([]string, 0, len(items))
	for _, it := range items {
		if it.raw {
			parts = append(parts, it.text)
			continue
		}
		if it.hasDesc {
			parts = append(parts, m.hintDescFor(it.id, it.desc))
		} else {
			parts = append(parts, m.hintFor(it.id))
		}
	}
	return hintGroup(parts...)
}

func TestHintGroupItemsMatchesReference(t *testing.T) {
	_, base := newModelRepo(t)
	themes := []Theme{themes["dark"], themes["light"], monoTheme}
	// A broad slice of keymap ids plus every entry with a hint description.
	// Pick ids whose Short is non-empty and which carry a footer key (entries
	// shown only in the help table have no HintKey/Keys form).
	var ids []string
	for _, e := range keymap {
		if e.Short != "" && (e.HintKey != "" || e.Keys != "") {
			ids = append(ids, e.ID)
		}
	}
	if len(ids) < 10 {
		t.Fatalf("expected many hint ids, got %d", len(ids))
	}
	items := []hintItem{hint(ids[0]), hint(ids[1]), hintWithDesc(ids[2], "custom desc")}
	for i := 3; i+2 < len(ids); i += 3 {
		items = append(items, hint(ids[i]), hintWithDesc(ids[i+1], "state "+ids[i+1]), hintRawText(fg(themes[0].Dim, "raw note")))
	}
	items = append(items, hintRawText(""), hintWithDesc(ids[0], ""), hintRawText("raw empty desc"))
	for _, th := range themes {
		m := base
		m.theme = th
		got := m.hintGroupItems(items...)
		want := refHintGroupItems(m, items...)
		if got != want {
			t.Fatalf("theme %s mismatch:\ngot  %q\nwant %q", th.Name, got, want)
		}
		for _, n := range []int{1, 2, 3, len(items) / 2, len(items)} {
			if n <= 0 || n > len(items) {
				continue
			}
			sub := items[:n]
			if g, w := m.hintGroupItems(sub...), refHintGroupItems(m, sub...); g != w {
				t.Fatalf("theme %s n=%d mismatch:\ngot  %q\nwant %q", th.Name, n, g, w)
			}
		}
		if empty := m.hintGroupItems(); empty != "" {
			t.Fatalf("empty items = %q, want \"\"", empty)
		}
	}
}

// TestPageHintsByteStable compares each page's Hint output against the old
// hintGroup(hintFor/hintDescFor) construction across the states that change
// the footer.
func TestPageHintsByteStable(t *testing.T) {
	_, base := newModelRepo(t)
	for _, th := range []Theme{themes["dark"], themes["light"], monoTheme} {
		check := func(name string, mut func(*model), want func(m model) string) {
			t.Helper()
			m := base
			m.width, m.height = 120, 40
			m.theme = th
			mut(&m)
			h := m.pageSpec().Hint
			if h == nil {
				t.Fatalf("%s/%s: page has no Hint", name, th.Name)
			}
			got, exp := h(m), want(m)
			if got != exp {
				t.Fatalf("%s/%s:\ngot  %q\nwant %q", name, th.Name, got, exp)
			}
		}

		treeDefault := func(m model) string {
			show, space := "show hidden", "reviewed"
			if m.showAll {
				show = "hide hidden"
			}
			if cur := m.currentNode(); cur != nil && cur.IsDir {
				space = "fold"
			}
			groups := []string{
				m.hintFor("tree-move"), m.hintFor("tree-open"),
				m.hintDescFor("tree-reviewed", space),
				m.hintDescFor("tree-show-hidden", show),
				m.hintDescFor("tree-review-filter-state", "filter: "+m.revFilter.label()),
				m.hintFor("tree-ignore-whitespace"),
			}
			if m.treeSort != diff.SortName {
				groups = append(groups, m.hintDescFor("tree-sort", "sort: "+m.treeSort.Label()))
			}
			groups = append(groups, m.hintFor("tree-compare"), m.hintFor("tree-refs"), m.hintFor("tree-help"))
			return hintGroup(groups...)
		}
		filterHint := func(m model) string {
			return hintGroup(m.hintFor("filter-type"), m.hintFor("filter-backspace"), m.hintFor("filter-keep"), m.hintFor("filter-clear"))
		}
		check("tree-default", func(m *model) { m.cur = pageTree }, treeDefault)
		check("tree-showAll", func(m *model) { m.cur = pageTree; m.showAll = true }, treeDefault)
		check("tree-filter-mode", func(m *model) { m.cur = pageTree; m.filterMode = true }, filterHint)
		check("tree-header-edit", func(m *model) { m.cur = pageTree; m.hdr = headerEditing }, func(m model) string {
			return hintGroup(m.hintFor("tree-input-n"), m.hintFor("tree-input-apply"), m.hintFor("tree-input-cancel"))
		})
		diffDefault := func(m model) string {
			return hintGroup(
				m.hintFor("diff-move"), m.hintFor("diff-comment"), m.hintFor("diff-reply"),
				m.hintFor("diff-outdated"), m.hintFor("diff-layout"), m.hintFor("diff-whitespace"), m.hintFor("diff-export"), m.hintFor("diff-send"), m.hintFor("diff-reviewed"), m.hintDescFor("diff-bookmark-state", "bookmark"), m.hintFor("diff-help"),
			)
		}
		check("diff-default", func(m *model) { m.cur = pageDiff }, diffDefault)
		searchHint := func(m model) string {
			return hintGroup(m.hintFor("search-type"), m.hintFor("search-backspace"), m.hintFor("search-keep"), m.hintFor("search-clear"))
		}
		check("diff-search", func(m *model) { m.cur = pageDiff; m.searchMode = true }, searchHint)
		check("diff-editor", func(m *model) { m.cur = pageDiff; m.editor.open = true }, func(m model) string {
			return hintGroup(m.hintFor("editor-save"), m.hintFor("editor-newline"), m.hintFor("editor-cancel"))
		})
		check("diff-outdated", func(m *model) { m.cur = pageDiff; m.reattachID = "abcd1234" }, func(m model) string {
			return hintGroup(
				m.hintFor("outdated-move"), m.hintFor("outdated-attach"), m.hintFor("outdated-skip"),
				m.hintFor("outdated-prev"), m.hintFor("outdated-resolve"), m.hintFor("outdated-delete"),
				m.hintFor("outdated-cancel"), fg(m.theme.Dim, "click pre-attach · double-click attach"),
			)
		})
		check("diff-outdated-pre", func(m *model) { m.cur = pageDiff; m.reattachID = "abcd1234"; m.hasPreAttach = true }, func(m model) string {
			return hintGroup(m.hintFor("outdated-attach"), m.hintFor("outdated-cancel"))
		})
		check("picker-default", func(m *model) { m.cur = pagePicker }, func(m model) string {
			return hintGroup(
				m.hintFor("picker-move"), m.hintFor("picker-column"), m.hintFor("picker-search"),
				m.hintFor("picker-pick"), m.hintFor("picker-side"), m.hintFor("picker-reload"), m.hintFor("picker-cancel"),
			)
		})
		check("picker-search", func(m *model) { m.cur = pagePicker; m.picker.searching = true }, searchHint)
		check("repo-default", func(m *model) { m.cur = pageRepo }, func(m model) string {
			return hintGroup(
				m.hintFor("repo-move"), m.hintFor("repo-open"), m.hintFor("repo-filter"),
				m.hintFor("repo-rescan"), m.hintFor("repo-help"), m.hintFor("repo-quit"),
			)
		})
		check("repo-filter-mode", func(m *model) { m.cur = pageRepo; m.rps.filterMode = true }, filterHint)
		check("claude-default", func(m *model) { m.cur = pageClaude }, func(m model) string {
			return hintGroup(
				m.hintFor("claude-move"), m.hintFor("claude-filter"), m.hintFor("claude-send"), m.hintFor("claude-rescan"), m.hintFor("claude-help"), m.hintFor("claude-cancel"),
			)
		})
		commentsDefault := func(m model) string {
			// commentsSortHint is skipped when the sort is path (the default).
			return hintGroup(
				m.hintFor("comments-move"), m.hintFor("comments-open"), m.hintFor("comments-filter"),
				m.hintFor("comments-help"), m.hintFor("comments-reload"), m.hintFor("comments-resolve"),
				m.hintFor("comments-delete"), m.hintFor("comments-cancel"),
			)
		}
		claudeDefault := func(m model) string {
			return hintGroup(
				m.hintFor("claude-move"), m.hintFor("claude-filter"), m.hintFor("claude-send"),
				m.hintFor("claude-rescan"), m.hintFor("claude-help"), m.hintFor("claude-cancel"),
			)
		}
		check("comments-default", func(m *model) { m.cur = pageComments }, commentsDefault)
		check("claude-default", func(m *model) { m.cur = pageClaude }, claudeDefault)
		check("claude-filter-mode", func(m *model) { m.cur = pageClaude; m.claudePage.filterMode = true }, filterHint)
		// The page's real Hint output (not the test's expected string) must
		// carry the ? help keycap on both pages.
		for _, tc := range []struct {
			name string
			cur  page
		}{{"comments", pageComments}, {"claude", pageClaude}} {
			m := base
			m.cur = tc.cur
			var actual string
			switch tc.cur {
			case pageComments:
				actual = commentsDefault(m)
			case pageClaude:
				actual = claudeDefault(m)
			}
			// Compare against the page spec's Hint, then require ? help in it.
			h := m.pageSpec().Hint
			if h == nil {
				t.Fatalf("%s: page has no Hint", tc.name)
			}
			if got := h(m); got != actual {
				t.Fatalf("%s: Hint mismatch", tc.name)
			}
			if !strings.Contains(stripANSI(actual), "? help") {
				t.Fatalf("%s default hint missing ? help", tc.name)
			}
		}
		check("help-default", func(m *model) { m.showHelp = true }, func(m model) string {
			if m.helpTotalLines() > m.bodyHeight() {
				return hintGroup(m.hintFor("help-search"), m.hintFor("help-scroll"), m.hintFor("help-sections"), m.hintFor("help-close"))
			}
			return hintGroup(m.hintFor("help-search"), m.hintFor("help-sections"), m.hintFor("help-close"))
		})
		check("help-search", func(m *model) { m.showHelp = true; m.helpSearching = true }, searchHint)
	}
}

func BenchmarkHintGroupItems(b *testing.B) {
	m := syntheticModel(20)
	m.width, m.height = 120, 40
	m.theme = themes["dark"]
	items := []hintItem{hint("tree-move"), hint("tree-open"), hintWithDesc("tree-reviewed", "reviewed"), hintWithDesc("tree-show-hidden", "show hidden"), hintWithDesc("tree-review-filter-state", "filter: all"), hint("tree-compare"), hint("tree-refs"), hint("tree-help")}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = m.hintGroupItems(items...)
	}
}

func BenchmarkRefHintGroupItems(b *testing.B) {
	m := syntheticModel(20)
	m.width, m.height = 120, 40
	m.theme = themes["dark"]
	items := []hintItem{hint("tree-move"), hint("tree-open"), hintWithDesc("tree-reviewed", "reviewed"), hintWithDesc("tree-show-hidden", "show hidden"), hintWithDesc("tree-review-filter-state", "filter: all"), hint("tree-compare"), hint("tree-refs"), hint("tree-help")}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = refHintGroupItems(m, items...)
	}
}
