// Package comment holds the review-comment domain model: the Comment record,
// line anchors and ids, the mutually exclusive three-type counts, derived
// outdated state, and the export Markdown format. It depends only on the git
// and diff packages so the rules stay testable without terminal UI.
package comment

import (
	"sort"
	"strconv"
	"strings"
)

// Comment is one inline review comment anchored to a diff line. ID is a
// repository-wide stable identifier (c<N>). Old/New are the source line
// numbers on either side (New is 0 for deleted lines, Old is 0 for added
// lines); Quote is the complete code line text when the comment was written;
// Text is the comment body (may be multi-line).
type Comment struct {
	ID       string `json:"id"`
	Old      int    `json:"old,omitempty"`
	New      int    `json:"new,omitempty"`
	Quote    string `json:"quote,omitempty"`
	Text     string `json:"text"`
	Resolved bool   `json:"resolved,omitempty"`
	// Blob is the blob hash of the file on the comment's anchored side when
	// the comment was created or last reattached: the target side for
	// new-side comments, the baseline side for old-side comments. A comment
	// without a blob is outdated.
	Blob string `json:"blob,omitempty"`
}

// AnchorKey identifies a comment's line: the new-side line number when it has
// one (context and added lines), otherwise the old-side number (deleted lines).
func AnchorKey(old, new int) string {
	if new > 0 {
		return "n:" + strconv.Itoa(new)
	}
	return "o:" + strconv.Itoa(old)
}

// ValidID reports whether id has the c<N> form with N >= 1.
func ValidID(id string) bool {
	if len(id) < 2 || id[0] != 'c' {
		return false
	}
	n := 0
	for _, r := range id[1:] {
		if r < '0' || r > '9' {
			return false
		}
		n = n*10 + int(r-'0')
	}
	return n > 0
}

// IDNum extracts N from a valid c<N> id (0 when invalid).
func IDNum(id string) int {
	if !ValidID(id) {
		return 0
	}
	n := 0
	for _, r := range id[1:] {
		n = n*10 + int(r-'0')
	}
	return n
}

// NormalizeQuote compares line text ignoring a trailing carriage return, so
// Windows-style checkouts and raw diff output match consistently.
func NormalizeQuote(s string) string {
	return strings.TrimSuffix(s, "\r")
}

// Line returns the comment's effective line number: the new-side line when
// available, otherwise the old-side line.
func Line(c Comment) int {
	if c.New > 0 {
		return c.New
	}
	return c.Old
}

// LocationShort returns the compact line label for card/editor headers:
// "new 42" when available, otherwise "old 40".
func LocationShort(c *Comment) string {
	if c.New > 0 {
		return "new " + strconv.Itoa(c.New)
	}
	if c.Old > 0 {
		return "old " + strconv.Itoa(c.Old)
	}
	return ""
}

// OutdatedLocationLabel renders the original anchor of a comment for the
// outdated processing card: "was new N" for target-side anchors, "was old N"
// for source-side (deleted-line) anchors.
func OutdatedLocationLabel(c Comment) string {
	if c.New > 0 {
		return "was new " + strconv.Itoa(c.New)
	}
	if c.Old > 0 {
		return "was old " + strconv.Itoa(c.Old)
	}
	return ""
}

// Counts is the mutually exclusive three-type view of comments: every comment
// is exactly one of open, resolved or outdated, so
// Total == Open + Resolved + Outdated. Outdated comments always count as
// Outdated, even when they are also marked resolved; resolved only counts
// non-outdated resolved comments.
type Counts struct {
	Open     int
	Resolved int
	Outdated int
}

// Total returns the number of comments across the three types.
func (c Counts) Total() int { return c.Open + c.Resolved + c.Outdated }

// Count classifies one file's comments relative to its outdated state.
// byFile maps comment id to Comment; outdated maps comment id to true for
// comments that are currently outdated.
func Count(byFile map[string]Comment, outdated map[string]bool) Counts {
	var c Counts
	for id, cm := range byFile {
		switch {
		case outdated[id]:
			c.Outdated++
		case cm.Resolved:
			c.Resolved++
		default:
			c.Open++
		}
	}
	return c
}

// FormatCounts renders a three-type summary: "N comments" when every comment
// is open, otherwise "N comments (X open, Y resolved, Z outdated)" with zero
// types omitted. An empty count renders "".
func FormatCounts(c Counts) string {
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

// SortedIDs returns ids in ascending numeric id order.
func SortedIDs(ids []string) []string {
	out := append([]string(nil), ids...)
	sort.Slice(out, func(i, j int) bool { return IDNum(out[i]) < IDNum(out[j]) })
	return out
}

// AnchorLocations returns the location labels for a comment's anchors.
func AnchorLocations(c Comment) []string {
	var loc []string
	if c.New > 0 {
		loc = append(loc, "new:"+strconv.Itoa(c.New))
	}
	if c.Old > 0 {
		loc = append(loc, "old:"+strconv.Itoa(c.Old))
	}
	return loc
}
