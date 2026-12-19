package comment

import (
	"fmt"
	"sort"
	"strings"

	"github.com/lonsty/diffwalk/internal/git"
)

// Format renders the given comments as compact Markdown for LLM-based fixes.
// Comments are ordered by path and then by line number, grouped under one
// heading per file so the path is not repeated for each comment. Each entry
// carries its stable comment id alongside the line anchors (new and/or old),
// the quoted source line and the comment body; resolved comments are skipped.
func Format(repoName string, source, target git.Ref, mode git.CompareMode, comments map[string]map[string]Comment) string {
	type item struct {
		path string
		c    Comment
	}
	var items []item
	for path, byID := range comments {
		for _, c := range byID {
			if c.Resolved {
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
		return IDNum(items[i].c.ID) < IDNum(items[j].c.ID)
	})
	var b strings.Builder
	fmt.Fprintf(&b, "# diffwalk review comments\n")
	fmt.Fprintf(&b, "repo: %s | source: %s | target: %s | compare: %s | comments: %d\n",
		repoName, source.Label(), target.Label(), mode, len(items))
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
		b.WriteString(strings.TrimRight(it.c.Text, "\n"))
		b.WriteString("\n")
	}
	return b.String()
}
