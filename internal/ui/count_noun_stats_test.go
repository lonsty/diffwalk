package ui

import (
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/diff"
)

func refCountNoun(n int, singular string) string {
	if n == 1 {
		return "1 " + singular
	}
	return strconv.Itoa(n) + " " + singular + "s"
}

func TestCountNounMatchesReference(t *testing.T) {
	for _, n := range []int{0, 1, 2, 5, 10, 100, -1} {
		for _, s := range []string{"file", "comment", "repo", "session"} {
			if got, want := countNoun(n, s), refCountNoun(n, s); got != want {
				t.Fatalf("countNoun(%d,%q)=%q want %q", n, s, got, want)
			}
		}
	}
}

func refFormatCounts(c comment.Counts) string {
	n := c.Total()
	if n == 0 {
		return ""
	}
	noun := "comments"
	if n == 1 {
		noun = "comment"
	}
	if c.Open == n {
		return strconv.Itoa(n) + " " + noun
	}
	var parts []string
	if c.Open > 0 {
		parts = append(parts, strconv.Itoa(c.Open)+" open")
	}
	if c.Resolved > 0 {
		parts = append(parts, strconv.Itoa(c.Resolved)+" resolved")
	}
	if c.Outdated > 0 {
		parts = append(parts, strconv.Itoa(c.Outdated)+" outdated")
	}
	return strconv.Itoa(n) + " " + noun + " (" + strings.Join(parts, ", ") + ")"
}

func TestFormatCountsMatchesReference(t *testing.T) {
	for open := 0; open <= 3; open++ {
		for resolved := 0; resolved <= 3; resolved++ {
			for outdated := 0; outdated <= 3; outdated++ {
				c := comment.Counts{Open: open, Resolved: resolved, Outdated: outdated}
				if got, want := comment.FormatCounts(c), refFormatCounts(c); got != want {
					t.Fatalf("FormatCounts(%+v)=%q want %q", c, got, want)
				}
			}
		}
	}
}

func refTreeStats(m model) string {
	files, reviewed, lowAttention := m.counts()
	stats := refCountNoun(files, "file") + fmt.Sprintf(" · %d reviewed", reviewed)
	if comments := refFormatCounts(m.rangeCommentCounts()); comments != "" {
		stats += " · " + comments
	}
	if m.showAll && lowAttention > 0 {
		stats += fmt.Sprintf(" · %d low-attention", lowAttention)
	} else if !m.showAll && lowAttention > 0 {
		stats += fmt.Sprintf(" · %d hidden", lowAttention)
	}
	if m.revFilter != filterAll {
		stats += " · " + m.revFilter.label() + " only"
	}
	return stats
}

func TestTreeTitleStatsMatchReference(t *testing.T) {
	_, base := newModelRepo(t)
	var states []model
	for _, showAll := range []bool{false, true} {
		for _, rf := range []reviewedFilter{filterAll, filterUnreviewed, filterReviewed, filterWithComments, filterOutdated, filterBookmarked} {
			m := base
			m.showAll = showAll
			m.revFilter = rf
			states = append(states, m)
			m2 := m
			m2.files = []diff.FileEntry{
				{Path: "a.go", Status: diff.Modified, Reviewed: true},
				{Path: "b_test.go", Status: diff.Modified, LowAttention: true},
				{Path: "c.go", Status: diff.Modified},
			}
			m2.rebuild()
			states = append(states, m2)
		}
	}
	for _, m := range states {
		segs := treePage.TitleSegs(m)
		if len(segs) < 2 {
			t.Fatalf("tree title segs = %+v", segs)
		}
		if got, want := segs[1].text, refTreeStats(m); got != want {
			t.Fatalf("tree stats = %q want %q", got, want)
		}
	}
}

func refDiffTail(m model) string {
	tail := ""
	if s, _ := statOf(m.diffFile, m.theme); s != "" {
		tail = stripANSI(s) + "  "
	}
	if counts := m.fileCommentCounts(m.diffPath); counts.Total() > 0 {
		tail += refFormatCounts(counts) + "  "
	}
	if m.searchMode || m.searchQuery != "" {
		if m.searchQuery != "" && len(m.searchHits) == 0 {
			tail += fmt.Sprintf(" /%s  no match  ", m.searchQuery)
		} else {
			tail += fmt.Sprintf(" /%s  %d/%d  ", m.searchQuery, matchDisplay(m.searchHits, m.searchIdx), len(m.searchHits))
		}
	}
	tail += fmt.Sprintf("%d/%d ", min(m.diffOff+1, len(m.diffDisplay)), len(m.diffDisplay))
	return tail
}

func TestDiffTailMatchesReference(t *testing.T) {
	m := diffModelWithLines(t, unifiedLines())
	m.diffOff = 2
	m.searchMode = true
	m.searchQuery = "alpha"
	m.searchHits = []int{1, 3}
	m.searchIdx = 1
	if got, want := diffPage.Tail(m), refDiffTail(m); got != want {
		t.Fatalf("diff tail = %q want %q", got, want)
	}
	m.searchQuery = "zzz"
	m.searchHits = nil
	if got, want := diffPage.Tail(m), refDiffTail(m); got != want {
		t.Fatalf("no-match diff tail = %q want %q", got, want)
	}
	m.searchMode = false
	m.searchQuery = ""
	if got, want := diffPage.Tail(m), refDiffTail(m); got != want {
		t.Fatalf("idle diff tail = %q want %q", got, want)
	}
	m2 := m
	m2.diffFile = &diff.FileEntry{Path: "a.go", Added: 12, Deleted: 3}
	if got, want := diffPage.Tail(m2), refDiffTail(m2); got != want {
		t.Fatalf("stat diff tail = %q want %q", got, want)
	}
}

func refTreeTail(m model) string {
	if len(m.rows) == 0 {
		return ""
	}
	start := m.treeTop()
	end := min(start+m.treeViewport().listRows(), len(m.rows))
	return fmt.Sprintf(" %d/%d · rows %d-%d ", m.cursor+1, len(m.rows), start+1, end)
}

func TestTreeTailMatchesReference(t *testing.T) {
	m := syntheticModel(200)
	for _, cursor := range []int{0, 5, 199} {
		for _, off := range []int{0, 3, 100} {
			m.cursor, m.offset = cursor, off
			if got, want := treePage.Tail(m), refTreeTail(m); got != want {
				t.Fatalf("tree tail cursor=%d off=%d = %q want %q", cursor, off, got, want)
			}
		}
	}
	empty := m
	empty.rows = nil
	if got, want := treePage.Tail(empty), refTreeTail(empty); got != want {
		t.Fatalf("empty tree tail = %q want %q", got, want)
	}
}
