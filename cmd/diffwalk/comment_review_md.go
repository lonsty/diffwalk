package main

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/lonsty/diffwalk/internal/comment"
)

// renderReviewMarkdown renders the `diffwalk comment review --markdown`
// report: a title and header list, a `## Files` checklist covering
// res.Files (the paged rows when --limit/--offset are given), and a
// `## Comments` section with the filtered threads of the full changed set
// (changedSet, not only res.Files, so paging never truncates Comments). It
// is deterministic (path order, then line/creation/id) and colour-free.
// hiddenPending names the files outside the visible change list (for example
// whitespace-only files hidden by --ignore-whitespace) that still hold
// unresolved comments counted by --check: with --check set their threads are
// included in the Comments section and a header line names them so the report
// never contradicts the exit code.
func renderReviewMarkdown(repoName string, res reviewResult, kind string, changedSet map[string]bool, hiddenPending map[string]bool, filtered map[string]map[string]comment.Comment, outdated map[string]map[string]bool, known bool, filterSet map[string]bool) string {
	var b strings.Builder
	if kind == "" {
		kind = "range"
	}
	fmt.Fprintf(&b, "# Review: %s — %s (%s)\n\n", repoName, res.Scope, kind)
	fmt.Fprintf(&b, "- base: `%s`\n", res.Base)
	fmt.Fprintf(&b, "- head: `%s`\n", res.Head)
	fmt.Fprintf(&b, "- compare: %s\n", res.Compare)
	if res.Baseline != "" {
		fmt.Fprintf(&b, "- baseline: `%s`\n", res.Baseline)
	} else {
		fmt.Fprintf(&b, "- baseline: (none)\n")
	}
	pct := 0
	if res.Marks.Files > 0 {
		pct = res.Marks.Reviewed * 100 / res.Marks.Files
	}
	fmt.Fprintf(&b, "- marks: %d/%d reviewed (%d%%)\n", res.Marks.Reviewed, res.Marks.Files, pct)
	fmt.Fprintf(&b, "- comments: %d (open %d, resolved %d, outdated %d)\n", res.Comments.Total, res.Comments.Open, res.Comments.Resolved, res.Comments.Outdated)
	fmt.Fprintf(&b, "- bookmarks: %d (%d files, %d stale)\n", res.Bookmarks.Total, res.Bookmarks.Files, res.Bookmarks.Stale)
	if res.Check != nil && len(hiddenPending) > 0 {
		paths := make([]string, 0, len(hiddenPending))
		for p := range hiddenPending {
			paths = append(paths, p)
		}
		sort.Strings(paths)
		fmt.Fprintf(&b, "- pending on hidden files: %s\n", strings.Join(paths, ", "))
	}
	b.WriteString("\n")

	b.WriteString("## Files\n\n")
	if len(res.Files) == 0 {
		b.WriteString("no files\n")
	}
	for _, f := range res.Files {
		box := " "
		if f.Reviewed {
			box = "x"
		}
		suffix := ""
		if f.Status != "" && f.Status != "M" {
			suffix += " `" + f.Status + "`"
		}
		if f.LowAttention {
			suffix += " (low)"
		}
		hasComments := f.Comments.Open+f.Comments.Resolved+f.Comments.Outdated > 0
		if hasComments {
			suffix += fmt.Sprintf(" — %d open, %d resolved, %d outdated", f.Comments.Open, f.Comments.Resolved, f.Comments.Outdated)
		}
		if f.Bookmarks > 0 {
			suffix += fmt.Sprintf(" — %d bookmarks", f.Bookmarks)
		}
		fmt.Fprintf(&b, "- [%s] `%s` (+%d -%d)%s\n", box, f.Path, f.Added, f.Deleted, suffix)
	}

	// Comments section: every changed file of the range (including rows
	// outside the current page), matching the header counts; sorted by path,
	// line, created time and id.
	var items []commentEntry
	for path, byID := range filtered {
		if !changedSet[path] && !(res.Check != nil && hiddenPending[path]) {
			continue
		}
		for id, cm := range byID {
			st := commentStatusType(cm.Resolved, known && outdated[path][id])
			if len(filterSet) > 0 && !filterSet[st] {
				continue
			}
			items = append(items, commentEntry{path: path, c: cm})
		}
	}
	if len(items) == 0 {
		return b.String()
	}
	sortCommentEntries(items)
	b.WriteString("\n## Comments\n\n")
	for _, it := range items {
		cm := it.c
		st := commentStatusType(cm.Resolved, known && outdated[it.path][cm.ID])
		fmt.Fprintf(&b, "### `%s` %s — %s\n\n", it.path, reviewAnchorLabel(cm), st)
		if len(cm.Messages) == 0 {
			who := nonEmpty(cm.RootAuthor(), "unknown")
			when := formatReviewTime(cm.CreatedAt)
			fmt.Fprintf(&b, "**%s**%s:\n\n", who, when)
			writeMarkdownQuote(&b, cm.RootText())
			b.WriteString("\n")
			continue
		}
		for i, msg := range cm.Messages {
			who := msg.Author
			if who == "" {
				who = cm.Author
			}
			if who == "" {
				who = "unknown"
			}
			when := formatReviewTime(msg.CreatedAt)
			if i == 0 {
				fmt.Fprintf(&b, "**%s**%s:\n\n", who, when)
				writeMarkdownQuote(&b, msg.Body)
				b.WriteString("\n")
				continue
			}
			fmt.Fprintf(&b, "- reply by **%s**%s: %s\n", who, when, singleLineBody(msg.Body))
		}
		b.WriteString("\n")
	}
	return b.String()
}

// reviewAnchorLabel names the comment's anchor with its side, e.g. "new:2"
// (context/added lines) or "old:2" (deleted lines), so comments on the same
// number on different sides stay distinguishable.
func reviewAnchorLabel(cm comment.Comment) string {
	loc := comment.AnchorLocations(cm)
	if len(loc) == 0 {
		return "line ?"
	}
	s := strings.Join(loc, "/")
	return s
}

// formatReviewTime renders a message time for the report as " · 2006-01-02
// 15:04 UTC"; a zero time renders as "".
func formatReviewTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return " · " + t.UTC().Format("2006-01-02 15:04 UTC")
}

// writeMarkdownQuote writes body as a Markdown blockquote, one "> " line per
// source line.
func writeMarkdownQuote(b *strings.Builder, body string) {
	for _, line := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		if line == "" {
			b.WriteString(">\n")
			continue
		}
		b.WriteString("> " + line + "\n")
	}
}

// singleLineBody flattens a reply body onto one line for the reply bullet,
// joining source lines with " ↵ " so line breaks stay visible.
func singleLineBody(body string) string {
	lines := strings.Split(strings.TrimRight(strings.ReplaceAll(body, "\r\n", "\n"), "\n"), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], "\r")
	}
	return strings.Join(lines, " ↵ ")
}
