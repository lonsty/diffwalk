package ui

import (
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/claude"
)

func TestRepoPickerMultiTermFilter(t *testing.T) {
	m := repoFilterTestModel(t)
	// Two terms from different fields/segments: "go" in path and "proj1".
	m.rps.filter = "go proj1"
	m.rps.refreshRows()
	rows := rowNames(m.rps.rows)
	if len(rows) != 2 || rows[0] != "go" || rows[1] != "proj1" {
		t.Fatalf("go proj1 rows = %v", rows)
	}
	// Reversed order matches too, and a name term works.
	m.rps.filter = "proj1 go"
	m.rps.refreshRows()
	if rows := rowNames(m.rps.rows); len(rows) != 2 || rows[1] != "proj1" {
		t.Fatalf("proj1 go rows = %v", rows)
	}
	m.rps.filter = "mine diffwalk"
	m.rps.refreshRows()
	if rows := rowNames(m.rps.rows); len(rows) != 2 || rows[1] != "diffwalk" {
		t.Fatalf("mine diffwalk rows = %v", rows)
	}
	// Terms matching different repositories yield no rows and the empty state
	// echoes the raw query.
	m.rps.filter = "proj1 diffwalk"
	m.rps.refreshRows()
	if len(m.rps.rows) != 0 {
		t.Fatalf("disjoint rows = %v", rowNames(m.rps.rows))
	}
	m.width, m.height = 100, 20
	if view := stripANSI(m.View()); !strings.Contains(view, `no repositories match "proj1 diffwalk"`) {
		t.Fatalf("empty state missing raw query:\n%s", view)
	}
	// Whitespace-only filter behaves like no filter.
	m.rps.filter = "   "
	m.rps.refreshRows()
	if len(m.rps.rows) != 6 {
		t.Fatalf("blank filter rows = %d, want 6", len(m.rps.rows))
	}
}

func TestRepoPickerMultiTermHighlight(t *testing.T) {
	_, base := newModelRepo(t)
	m := base
	m.rps.filter = "ALP HA"
	for _, r := range repoRowsFixture(m) {
		if r.Node.IsDir || r.Node.Name != "alpha" {
			continue
		}
		plain := m
		plain.rps.filter = ""
		got := m.renderRepoRow(r, false, false, 80)
		wantPlain := plain.renderRepoRow(r, false, false, 80)
		if stripANSI(got) != stripANSI(wantPlain) {
			t.Fatalf("filter changed row text: %q vs %q", stripANSI(got), stripANSI(wantPlain))
		}
		hl := matchHighlightSeq(m)
		// Both terms emphasized in the name (alp and ha are separate below
		// the merge threshold? "alpha" contains "alp" at 0-3 and "ha" at 3-5
		// -> adjacent, merged into one span covering the whole name).
		if !strings.Contains(got, hl+"alpha") {
			t.Fatalf("multi-term highlight missing: %q", got)
		}
		return
	}
	t.Fatal("alpha row missing")
}

func TestClaudePickerMultiTermFilterAndHighlight(t *testing.T) {
	sessions := []claude.Session{
		{PID: 1, SessionID: "9f8e7d6c-2", Name: "gamma", CWD: "/Work/Repo/alpha", Status: "idle", Socket: "/tmp/s"},
		{PID: 2, SessionID: "cccccccc-3", Name: "beta", CWD: "/Work/Repo/beta", Status: "idle", Socket: "/tmp/s"},
		{PID: 4, SessionID: "9f8e7d6c-4", Name: "", CWD: "/Work/Other", Status: "idle", Socket: "/tmp/s"},
	}
	// Filtering by the session ID keeps only that unnamed session; the row
	// shows the full ID when it is filtered so the match is visible.
	m0 := testModel(0)
	m0.width, m0.height = 120, 20
	m0.claudePage.sessions = sessions
	m0.claudePage.filter = "d6c-4"
	if vis := m0.claudeVisibleSessions(); len(vis) != 1 || vis[0].PID != 4 {
		t.Fatalf("session id suffix visible = %+v", vis)
	}
	row0 := m0.renderClaudeRow(sessions[2], false, false, 120)
	if !strings.Contains(stripANSI(row0), "9f8e7d6c-4") {
		t.Fatalf("filtered row should show the full session id: %q", stripANSI(row0))
	}
	if !strings.Contains(row0, matchHighlightSeq(m0)+"d6c-4") {
		t.Fatalf("session id match not highlighted: %q", row0)
	}
	// Unfiltered rows keep the short 8-character id.
	m0.claudePage.filter = ""
	if plain := stripANSI(m0.renderClaudeRow(sessions[2], false, false, 120)); !strings.Contains(plain, "9f8e7d6c") || strings.Contains(plain, "9f8e7d6c-4") {
		t.Fatalf("unfiltered row id display: %q", plain)
	}
	m := testModel(0)
	m.width, m.height = 120, 20
	m.claudePage.sessions = sessions
	m.claudePage.discover = func(string) []claude.Session { return sessions }
	m.cur = pageClaude
	// "gamma work" hits name + cwd of the first session only.
	m.claudePage.filter = "gamma work"
	vis := m.claudeVisibleSessions()
	if len(vis) != 1 || vis[0].PID != 1 {
		t.Fatalf("gamma work visible = %+v", vis)
	}
	// Reversed order same.
	m.claudePage.filter = "work gamma"
	if vis := m.claudeVisibleSessions(); len(vis) != 1 || vis[0].PID != 1 {
		t.Fatalf("work gamma visible = %+v", vis)
	}
	// Terms across sessions fail.
	m.claudePage.filter = "gamma beta"
	if vis := m.claudeVisibleSessions(); len(vis) != 0 {
		t.Fatalf("gamma beta visible = %+v", vis)
	}
	// Highlight both terms in the row (name gamma, cwd Repo).
	m.claudePage.filter = "gamma repo"
	row := m.renderClaudeRow(sessions[0], false, false, 120)
	hl := matchHighlightSeq(m)
	if !strings.Contains(row, hl+"gam") && !strings.Contains(row, hl+"gamma") {
		t.Fatalf("name term not highlighted: %q", row)
	}
	if !strings.Contains(row, hl+"Repo") && !strings.Contains(row, hl+"repo") {
		t.Fatalf("cwd term not highlighted: %q", row)
	}
	// No match shows the raw query in the empty state.
	m.claudePage.filter = "gamma nowhere"
	m.width, m.height = 100, 12
	if view := stripANSI(m.View()); !strings.Contains(view, `no sessions match "gamma nowhere"`) {
		t.Fatalf("empty state missing raw query:\n%s", view)
	}
}

func TestHelpSearchMultiTerm(t *testing.T) {
	m := testModel(0)
	m.width = 120
	lines := m.helpKeymapLinesFor("sort cycle")
	joined := stripANSI(strings.Join(lines, "\n"))
	if !strings.Contains(joined, "cycle file sort") {
		t.Fatalf("sort cycle help missing tree sort entry:\n%s", joined)
	}
	// A term with no matching entry yields no rows at all; the no-match
	// explanation names the multi-term rule and echoes the raw query.
	if got := m.helpKeymapLinesFor("sort zzzznotaword"); len(got) != 0 {
		t.Fatalf("disjoint query should match no entries, got:\n%s", strings.Join(got, "\n"))
	}
	m.helpQuery = "sort zzzznotaword"
	m.showHelp = true
	view := stripANSI(m.View())
	if !strings.Contains(view, `no keys match "sort zzzznotaword"`) {
		t.Fatalf("no-match message:\n%s", view)
	}
	// "cycle" alone matches more entries than "sort cycle": the AND narrows.
	if len(m.helpKeymapLinesFor("cycle")) <= len(lines) {
		t.Fatalf("multi-term query should narrow: cycle=%d sort cycle=%d", len(m.helpKeymapLinesFor("cycle")), len(lines))
	}
	// Reversed terms match the same entries.
	reversed := m.helpKeymapLinesFor("cycle sort")
	if len(reversed) == 0 || len(reversed) != len(lines) {
		t.Fatalf("reversed help lines %d vs %d", len(reversed), len(lines))
	}
	if !strings.Contains(view, "space-separated terms must all match") {
		t.Fatalf("no-match hint missing multi-term explanation:\n%s", view)
	}
	// Repo legend uses the same rule: "staged changes" hits both terms.
	legend := m.repoStatusLegendFor("staged changes")
	if len(legend) == 0 || !strings.Contains(stripANSI(strings.Join(legend, "\n")), "staged changes") {
		t.Fatalf("legend multi-term = %v", legend)
	}
	if legend := m.repoStatusLegendFor("staged untracked"); len(legend) != 0 {
		t.Fatalf("disjoint legend rows = %v", legend)
	}
	// Single-word help search still matches.
	if got := m.helpKeymapLinesFor("sort"); len(got) == 0 {
		t.Fatal("single-word help search empty")
	}
	// Blank help query shows the full body.
	if got := m.helpKeymapLinesFor("   "); len(got) != len(m.helpKeymapLinesFor("")) {
		t.Fatal("blank help query changed body")
	}
}

func TestHelpSearchTypingMultiTerm(t *testing.T) {
	m := testModel(0)
	m.width, m.height = 100, 30
	m = pressKey(m, "?")
	m = pressKey(m, "/")
	for _, r := range "sort cycle" {
		m = pressKey(m, string(r))
	}
	m = pressKey(m, "enter")
	if m.helpQuery != "sort cycle" || m.helpSearching {
		t.Fatalf("help query = %q searching=%v", m.helpQuery, m.helpSearching)
	}
	if got := m.helpKeymapLinesFor(m.helpQuery); len(got) == 0 {
		t.Fatal("typed multi-term help query matched nothing")
	}
	// "os" matches many, "o sort" narrows to the tree sort entry.
	if len(m.helpKeymapLinesFor("o sort")) == 0 {
		t.Fatal("typed o sort matched nothing")
	}
}

func TestHelpEntryMatchesMultiTermReference(t *testing.T) {
	// The cached matcher and the direct matcher agree with an independent
	// multi-term reference (split on whitespace, every term in some field).
	ref := func(e keyEntry, q string) bool {
		terms := strings.Fields(strings.ToLower(q))
		if len(terms) == 0 {
			return true
		}
		fields := append([]string{e.Keys, e.Long, e.Short}, e.Notes...)
		for _, term := range terms {
			hit := false
			for _, f := range fields {
				if strings.Contains(strings.ToLower(f), term) {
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
	for _, q := range []string{"tree sort", "sort tree", "esc clear", "zzz tree", "  ", "cycle"} {
		for i, e := range keymap {
			want := ref(e, q)
			if got := helpEntryMatchesLowered(i, strings.ToLower(strings.TrimSpace(q))); got != want {
				t.Fatalf("q=%q entry=%s: lowered=%v want=%v", q, e.ID, got, want)
			}
			if got := helpEntryMatches(e, q); got != want {
				t.Fatalf("q=%q entry=%s: entry=%v want=%v", q, e.ID, got, want)
			}
		}
	}
}

func TestClaudeSessionsMatchMultiTerm(t *testing.T) {
	// Sanity that the picker calls the shared matcher with the raw query.
	m := testModel(0)
	sessions := []claude.Session{{PID: 3, SessionID: "abc123", Name: "alpha", CWD: "/tmp/x", Socket: "/tmp/s"}}
	m.claudePage.sessions = sessions
	m.claudePage.filter = "alpha abc"
	if vis := m.claudeVisibleSessions(); len(vis) != 1 {
		t.Fatalf("visible = %+v", vis)
	}
	m.claudePage.filter = "alpha tmp"
	if vis := m.claudeVisibleSessions(); len(vis) != 1 {
		t.Fatalf("visible cwd = %+v", vis)
	}
}

func TestHelpNoMatchEchoesRawQuery(t *testing.T) {
	m := testModel(0)
	m.width, m.height = 120, 30
	m.showHelp = true
	m.helpQuery = " zzz-not-a-key "
	view := stripANSI(m.View())
	if !strings.Contains(view, `no keys match " zzz-not-a-key "`) {
		t.Fatalf("raw query not echoed in no-match message:\n%s", view)
	}
}
