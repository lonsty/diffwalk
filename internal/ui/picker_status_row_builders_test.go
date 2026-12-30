package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/git"
)

func refRepoStatusSegments(m model, st git.RepoStatus) string {
	if st.Empty {
		return ""
	}
	var segs []string
	if st.Staged > 0 {
		segs = append(segs, fg(m.theme.Added, "+"+itoa(st.Staged)))
	}
	if st.Modified > 0 {
		segs = append(segs, fg(m.theme.Modified, "!"+itoa(st.Modified)))
	}
	if st.Untracked > 0 {
		segs = append(segs, fg(m.theme.Accent, "?"+itoa(st.Untracked)))
	}
	if st.Ahead > 0 {
		segs = append(segs, fg(m.theme.RepoAhead, "⇡"+itoa(st.Ahead)))
	}
	if st.Behind > 0 {
		segs = append(segs, fg(m.theme.RepoBehind, "⇣"+itoa(st.Behind)))
	}
	return strings.Join(segs, " ")
}

func refTreeStatusSegments(m model, st git.RepoStatus) string {
	if st.Empty {
		return ""
	}
	var segs []string
	if st.Staged > 0 {
		segs = append(segs, fg(m.theme.Added, "+"+itoa(st.Staged)))
	}
	if st.Modified > 0 {
		segs = append(segs, fg(m.theme.Modified, "!"+itoa(st.Modified)))
	}
	if st.Untracked > 0 {
		segs = append(segs, fg(m.theme.Dim, "?"+itoa(st.Untracked)))
	}
	if st.Ahead > 0 {
		segs = append(segs, fg(m.theme.RepoAhead, "⇡"+itoa(st.Ahead)))
	}
	if st.Behind > 0 {
		segs = append(segs, fg(m.theme.RepoBehind, "⇣"+itoa(st.Behind)))
	}
	return strings.Join(segs, " ")
}

func TestStatusSegmentsMatchReference(t *testing.T) {
	_, base := newModelRepo(t)
	statuses := []git.RepoStatus{
		{}, {Empty: true}, {Branch: "main"}, {Staged: 1}, {Modified: 2}, {Untracked: 3},
		{Ahead: 4}, {Behind: 5}, {Staged: 12, Modified: 34, Untracked: 56, Ahead: 7, Behind: 8},
		{Detached: true, Staged: 1, Behind: 2},
	}
	for _, th := range []Theme{themes["dark"], themes["light"], monoTheme, {Added: "114", Modified: "214", Accent: "51", Dim: "240", RepoAhead: "75", RepoBehind: "203"}} {
		m := base
		m.theme = th
		for _, st := range statuses {
			if got, want := m.repoStatusSegments(st), refRepoStatusSegments(m, st); got != want {
				t.Fatalf("repoStatusSegments(%+v) th=%+v:\ngot  %q\nwant %q", st, th, got, want)
			}
			if got, want := m.treeStatusSegments(st), refTreeStatusSegments(m, st); got != want {
				t.Fatalf("treeStatusSegments(%+v) th=%+v:\ngot  %q\nwant %q", st, th, got, want)
			}
		}
	}
}

func refBranchLabel(m model, name string, current bool) string {
	nameColor := m.theme.Body
	if current {
		nameColor = m.theme.Accent
	}
	if remote, rest, ok := strings.Cut(name, "/"); ok && m.isRemote(remote) {
		return italic(fg(m.theme.Faint, remote+"/")) + fg(nameColor, rest)
	}
	return fg(nameColor, name)
}

func TestBranchLabelMatchesReference(t *testing.T) {
	_, base := newModelRepo(t)
	names := []string{"main", "feature/x", "origin/master", "origin/feature/x", "upstream/中文", "a/b/c", "", "主分支"}
	for _, th := range []Theme{themes["dark"], themes["light"], monoTheme, {Faint: "", Body: "75", Accent: "51"}} {
		for _, cur := range []bool{false, true} {
			m := base
			m.theme = th
			m.repo.Remotes = []string{"origin", "upstream"}
			for _, name := range names {
				var b lineBuilder
				m.writeBranchLabel(&b, name, cur)
				if got, want := b.String(), refBranchLabel(m, name, cur); got != want {
					t.Fatalf("writeBranchLabel(%q,%v) th=%+v:\ngot  %q\nwant %q", name, cur, th, got, want)
				}
			}
		}
	}
}

func refPickerBranchRow(m model, it refItem) string {
	switch it.kind {
	case refWorktree:
		return fg(m.theme.Dim, "  ") + fg(m.theme.Accent, "working tree")
	default:
		gutter := fg(m.theme.Dim, "  ")
		if it.ref.Branch == m.currentSideBranch() {
			gutter = fg(m.theme.Accent, "* ")
		} else if it.head {
			gutter = fg(m.theme.Added, "● ")
		}
		return " " + gutter + refBranchLabel(m, it.ref.Branch, it.ref.Branch == m.currentSideBranch())
	}
}

func refPickerCommitWorktreeRow(m model) string {
	gutter := fg(m.theme.Dim, "  ")
	if m.currentSideBranch() == "" && m.currentSideCommit() == "" {
		gutter = fg(m.theme.Accent, "* ")
	}
	return " " + gutter + fg(m.theme.Accent, "working tree") +
		fg(m.theme.Dim, "  uncommitted changes")
}

func refPickerCommitRow(m model, it refItem, rightW int) string {
	cur := it.ref.Commit == m.effectiveCommit() &&
		it.ref.Branch == m.currentSideBranch()
	hashColor := m.theme.Hash
	gutter := fg(m.theme.Dim, "  ")
	if cur {
		hashColor = m.theme.Accent
		gutter = fg(m.theme.Accent, "* ")
	}
	author := fill(clip(it.author, 14), 14)
	return " " + gutter + fg(hashColor, it.ref.Short) + "  " +
		fg(m.theme.Dim, author) + " " +
		fg(m.theme.Faint, fill(it.when, 13)) + " " +
		fg(m.theme.Body, clip(it.subject, max(8, rightW-44)))
}

func refPickerLeftHeader(m model, vis []refItem, leftW int) string {
	p := &m.picker
	lc := fg(m.theme.Dim, " branches")
	if p.col == 0 {
		lc = fg(m.theme.Accent, " branches")
	}
	if p.searching {
		lc += fg(m.theme.Accent, " /"+p.filter+"_")
	} else if p.filter != "" {
		lc += fg(m.theme.Dim, " /"+p.filter)
	}
	if p.filter != "" {
		lc += fg(m.theme.Faint, fmt.Sprintf(" %d/%d", len(vis), len(p.branches)))
	}
	if vw(lc) > leftW {
		lc = clip(lc, leftW)
	}
	return lc
}

func refPickerRightHeader(m model) string {
	p := &m.picker
	rc := fg(m.theme.Dim, " commits")
	if p.col == 1 {
		rc = fg(m.theme.Accent, " commits")
	}
	if p.branch != "" {
		rc += fg(m.theme.Faint, "  in ") + refBranchLabel(m, p.branch, true)
	}
	return rc
}

func TestPickerRowsMatchReference(t *testing.T) {
	_, base := newModelRepo(t)
	base.repo.Remotes = []string{"origin", "upstream"}
	branches := []refItem{
		{kind: refWorktree},
		{kind: refBranch, ref: git.Ref{Branch: "main"}, head: true},
		{kind: refBranch, ref: git.Ref{Branch: "feature/x"}},
		{kind: refBranch, ref: git.Ref{Branch: "origin/main"}},
		{kind: refBranch, ref: git.Ref{Branch: "upstream/中文/分支"}},
	}
	commits := []refItem{
		{kind: refWorktree},
		{kind: refCommit, ref: git.Ref{Commit: "abc1234", Short: "abc1234", Branch: "main"}, author: "ann", when: "2 hours ago", subject: "short"},
		{kind: refCommit, ref: git.Ref{Commit: "def5678", Short: "def5678", Branch: "feature/x"}, author: "a-very-long-author-name-here", when: "3 days ago", subject: strings.Repeat("subject ", 20)},
		{kind: refCommit, ref: git.Ref{Commit: "abc1234", Short: "abc1234", Branch: "main"}, author: "中文作者", when: "now", subject: "中文主题 🚀"},
	}
	for _, th := range []Theme{themes["dark"], themes["light"], monoTheme, {Body: "75", Dim: "240", Faint: "238", Accent: "51", Hash: "214", Added: "114", Guide: "237"}} {
		for _, col := range []int{0, 1} {
			for _, filter := range []string{"", "feat"} {
				for _, searching := range []bool{false, true} {
					for _, w := range []int{10, 30, 60, 120} {
						m := base
						m.theme = th
						m.picker.col = col
						m.picker.filter = filter
						m.picker.searching = searching
						m.picker.branch = "origin/feature/x"
						m.picker.branches = branches
						m.base = git.Ref{Branch: "main", Commit: "abc1234"}
						m.head = git.Ref{Branch: "feature/x", Commit: "def5678", Short: "def5678"}
						m.picker.editing = editBase
						visFiltered := branches[:3]
						for _, it := range branches {
							got, want := m.pickerBranchRow(it, w), refPickerBranchRow(m, it)
							if filter != "" && fuzzyMatchSpans(it.ref.Branch, filter) != nil {
								// Filter-active rows highlight the fuzzy match spans, so
								// compare visible text, width and require emphasis; the
								// remote italics stay.
								if !strings.Contains(got, matchHighlightSeq(m)) {
									t.Fatalf("pickerBranchRow(%+v) filter=%q missing emphasis: %q", it, filter, got)
								}
								if stripANSI(got) != stripANSI(want) || vw(got) != vw(want) {
									t.Fatalf("pickerBranchRow(%+v) col=%d filter=%q w=%d th=%+v text mismatch:\ngot  %q\nwant %q", it, col, filter, w, th, stripANSI(got), stripANSI(want))
								}
								continue
							}
							if got != want {
								t.Fatalf("pickerBranchRow(%+v) col=%d filter=%q w=%d th=%+v:\ngot  %q\nwant %q", it, col, filter, w, th, got, want)
							}
						}
						for _, it := range commits {
							if it.kind == refWorktree {
								if got, want := m.pickerCommitWorktreeRow(w), refPickerCommitWorktreeRow(m); got != want {
									t.Fatalf("pickerCommitWorktreeRow th=%+v:\ngot  %q\nwant %q", th, got, want)
								}
								continue
							}
							if got, want := m.pickerCommitRow(it, w), refPickerCommitRow(m, it, w); got != want {
								t.Fatalf("pickerCommitRow(%+v) w=%d th=%+v:\ngot  %q\nwant %q", it, w, th, got, want)
							}
						}
						if got, want := m.pickerLeftHeader(visFiltered, w), refPickerLeftHeader(m, visFiltered, w); got != want {
							t.Fatalf("pickerLeftHeader w=%d th=%+v:\ngot  %q\nwant %q", w, th, got, want)
						}
						// Empty edited side makes the working-tree commit row's
						// gutter accent.
						m2 := m
						m2.picker.editing = editHead
						m2.head = git.Ref{}
						if got, want := m2.pickerCommitWorktreeRow(w), refPickerCommitWorktreeRow(m2); got != want {
							t.Fatalf("pickerCommitWorktreeRow empty side th=%+v:\ngot  %q\nwant %q", th, got, want)
						}
						if got, want := m.pickerRightHeader(w), refPickerRightHeader(m); got != want {
							t.Fatalf("pickerRightHeader th=%+v:\ngot  %q\nwant %q", th, got, want)
						}
					}
				}
			}
		}
	}
}

func BenchmarkPickerRows(b *testing.B) {
	m := model{width: 120, height: 40, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	it := refItem{kind: refCommit, ref: git.Ref{Commit: "abc1234", Short: "abc1234", Branch: "feature/x"}, author: "ann", when: "2 hours ago", subject: "fix: clean up the parser edge case"}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = m.pickerCommitRow(it, 60)
	}
}

func BenchmarkRefPickerRows(b *testing.B) {
	m := model{width: 120, height: 40, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	it := refItem{kind: refCommit, ref: git.Ref{Commit: "abc1234", Short: "abc1234", Branch: "feature/x"}, author: "ann", when: "2 hours ago", subject: "fix: clean up the parser edge case"}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = refPickerCommitRow(m, it, 60)
	}
}

func BenchmarkRepoStatusSegments(b *testing.B) {
	m := model{width: 120, height: 40, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	st := git.RepoStatus{Branch: "main", Staged: 2, Modified: 3, Untracked: 4, Ahead: 1, Behind: 5}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = m.repoStatusSegments(st)
	}
}

func BenchmarkRefRepoStatusSegments(b *testing.B) {
	m := model{width: 120, height: 40, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	st := git.RepoStatus{Branch: "main", Staged: 2, Modified: 3, Untracked: 4, Ahead: 1, Behind: 5}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = refRepoStatusSegments(m, st)
	}
}
