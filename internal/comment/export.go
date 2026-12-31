package comment

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/lonsty/diffwalk/internal/git"
)

// FormatOptions selects optional FormatWithOptions output variations.
type FormatOptions struct {
	// IncludeResolved keeps resolved threads in the body (the header count
	// includes them) instead of skipping them like Format does.
	IncludeResolved bool
	// PatchForHunk, when set, returns a unified diff hunk excerpt to render
	// as a ```diff code block after the thread's messages (empty = no
	// excerpt). The path is the file path and c the thread (callers can
	// pick the hunk around the comment's anchor line).
	PatchForHunk func(path string, c Comment) string
}

// Format renders the given comment threads as compact Markdown for LLM-based
// fixes. Comments are ordered by path, then line number, then creation time
// and id, grouped under one heading per file so the path is not repeated for
// each comment. Each entry carries its stable comment id alongside the line
// anchors (new and/or old), the quoted source line and every message in the
// thread with its author; resolved comments are skipped (Format is
// FormatWithOptions with the zero FormatOptions). The header includes CLI
// usage hints so an agent receiving the text knows how to reply, edit,
// resolve or leave a comment open.
func Format(repoName, scope string, base, head git.Ref, mode git.CompareMode, comments map[string]map[string]Comment) string {
	return FormatWithOptions(repoName, scope, base, head, mode, comments, FormatOptions{})
}

// FormatWithOptions is Format with explicit output options. The zero
// FormatOptions value produces the same bytes as Format; IncludeResolved
// renders resolved threads in sorted order and counts them in the header.
func FormatWithOptions(repoName, scope string, base, head git.Ref, mode git.CompareMode, comments map[string]map[string]Comment, opts FormatOptions) string {
	text, _ := formatWithOptions(repoName, scope, base, head, mode, comments, opts)
	return text
}

// FormatWithOptionsCount is FormatWithOptions that also reports how many
// comment entries it rendered into the body (the header count), so callers
// can tell a header-only output from a skipped-resolved one without scanning
// the text.
func FormatWithOptionsCount(repoName, scope string, base, head git.Ref, mode git.CompareMode, comments map[string]map[string]Comment, opts FormatOptions) (string, int) {
	return formatWithOptions(repoName, scope, base, head, mode, comments, opts)
}

func formatWithOptions(repoName, scope string, base, head git.Ref, mode git.CompareMode, comments map[string]map[string]Comment, opts FormatOptions) (string, int) {
	type item struct {
		path string
		c    Comment
	}
	var items []item
	for path, byID := range comments {
		for _, c := range byID {
			if c.Resolved && !opts.IncludeResolved {
				continue
			}
			items = append(items, item{path: path, c: c})
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].path != items[j].path {
			return items[i].path < items[j].path
		}
		li, lj := Line(items[i].c), Line(items[j].c)
		if li != lj {
			return li < lj
		}
		ti, tj := items[i].c.CreatedAt, items[j].c.CreatedAt
		if !ti.Equal(tj) {
			return ti.Before(tj)
		}
		return items[i].c.ID < items[j].c.ID
	})
	var b strings.Builder
	fmt.Fprintf(&b, "# diffwalk review comments\n")
	fmt.Fprintf(&b, "repo: %s | scope: %s | base: %s | head: %s | compare: %s | comments: %d\n",
		repoName, scope, base.Label(), head.Label(), mode, len(items))
	if scope != "" {
		fmt.Fprintf(&b, "list with: diffwalk comment list --scope %s\n", scope)
	}
	b.WriteString("reply with: diffwalk comment reply <id> --as Claude --message <text> [--resolve]\n")
	b.WriteString("edit with: diffwalk comment edit <id> [--seq N] --as Claude --message <text>\n")
	b.WriteString("delete with: diffwalk comment delete <id> --seq N --as Claude\n")
	b.WriteString("resolve with: diffwalk comment resolve <id> --as Claude\n")
	b.WriteString("leave open: no command needed; reply without --resolve keeps the thread open\n")
	lastPath := ""
	for _, it := range items {
		if it.path != lastPath {
			b.WriteString("\n## ")
			b.WriteString(it.path)
			b.WriteByte('\n')
			lastPath = it.path
		}
		b.WriteString("\n### ")
		if it.c.ID != "" {
			b.WriteString("[" + it.c.ID + "] ")
		}
		b.WriteString(strings.Join(AnchorLocations(it.c), " "))
		b.WriteByte('\n')
		if it.c.Quote != "" {
			b.WriteString("> " + it.c.Quote + "\n")
		}
		b.WriteString("\n")
		for i, m := range it.c.Messages {
			if i > 0 {
				b.WriteString("\n")
			}
			author := m.Author
			if author == "" {
				author = it.c.Author
			}
			if author == "" {
				author = "unknown"
			}
			stamp := ""
			if !m.CreatedAt.IsZero() {
				stamp = " (" + m.CreatedAt.UTC().Format(time.RFC3339) + ")"
			}
			b.WriteString("**" + author + "**" + stamp + ":\n")
			b.WriteString(strings.TrimRight(m.Body, "\n"))
			b.WriteString("\n")
		}
		if len(it.c.Messages) == 0 {
			b.WriteString(strings.TrimRight(it.c.RootText(), "\n"))
			b.WriteString("\n")
		}
		if opts.PatchForHunk != nil {
			if patch := strings.TrimRight(opts.PatchForHunk(it.path, it.c), "\n"); patch != "" {
				b.WriteString("\n```diff\n")
				b.WriteString(patch)
				b.WriteString("\n```\n")
			}
		}
	}
	return strings.TrimRight(b.String(), "\n") + "\n", len(items)
}
