// Package comment holds the review-comment domain model: the Comment record,
// line anchors and ids, the mutually exclusive three-type counts, derived
// outdated state, and the export Markdown format. It depends only on the git
// and diff packages so the rules stay testable without terminal UI.
package comment

import (
	"crypto/rand"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Source records who performed a comment action.
type Source string

// Actor sources: human for TUI writes using the git identity, Claude for
// CLI writes carrying an explicit --as identity.
const (
	SourceHuman  Source = "human"
	SourceClaude Source = "claude"
)

// Message is one message in a comment thread. Seq 1 is the root comment body;
// later seq numbers are replies.
type Message struct {
	Seq       int
	Author    string
	Source    Source
	Body      string
	CreatedAt time.Time
}

// Comment is one inline review comment thread anchored to a diff line. ID is
// a globally unique, never reused identifier (8 lowercase base32 chars).
// Old/New are the source line numbers on either side (New is 0 for deleted
// lines, Old is 0 for added lines); Quote is the complete code line text when
// the comment was written; Messages holds the root body and replies in seq
// order. Resolved records the current resolved state and who resolved it and
// when; reopening clears those fields.
type Comment struct {
	ID    string `json:"id"`
	Path  string `json:"path,omitempty"`
	Old   int    `json:"old,omitempty"`
	New   int    `json:"new,omitempty"`
	Quote string `json:"quote,omitempty"`
	// Blob is the blob hash of the file on the comment's anchored side when
	// the comment was created or last reattached: the head side for
	// new-side comments, the baseline side for old-side comments. A comment
	// without a blob is outdated.
	Blob string `json:"blob,omitempty"`

	Resolved       bool       `json:"resolved"`
	ResolvedBy     string     `json:"resolvedBy,omitempty"`
	ResolvedSource Source     `json:"resolvedSource,omitempty"`
	ResolvedAt     *time.Time `json:"resolvedAt,omitempty"`

	Author    string    `json:"author,omitempty"`
	Source    Source    `json:"source,omitempty"`
	CreatedAt time.Time `json:"createdAt,omitempty"`
	UpdatedAt time.Time `json:"updatedAt,omitempty"`

	Messages []Message `json:"messages,omitempty"`
}

// RootText returns the root comment body (the first message), or "" when the
// thread has no messages.
func (c Comment) RootText() string {
	if len(c.Messages) == 0 {
		return ""
	}
	return c.Messages[0].Body
}

// RootAuthor returns the author of the root message, falling back to the
// thread's author field.
func (c Comment) RootAuthor() string {
	if len(c.Messages) > 0 && c.Messages[0].Author != "" {
		return c.Messages[0].Author
	}
	return c.Author
}

// AnchorKey identifies a comment's line: the new-side line number when it has
// one (context and added lines), otherwise the old-side number (deleted lines).
func AnchorKey(old, new int) string {
	if new > 0 {
		return "n:" + strconv.Itoa(new)
	}
	return "o:" + strconv.Itoa(old)
}

// idAlphabet is the lowercase base32 alphabet used by comment ids.
const idAlphabet = "abcdefghijklmnopqrstuvwxyz234567"

// ValidID reports whether id has the 8 lowercase base32 chars form.
func ValidID(id string) bool {
	if len(id) != 8 {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if c < 'a' || c > 'z' {
			if c < '2' || c > '7' {
				return false
			}
		}
	}
	return true
}

// NewID returns a new random comment id: 8 lowercase base32 characters
// (40 random bits from crypto/rand). Uniqueness is enforced by the store's
// primary key with retry on collision.
func NewID() string {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		// crypto/rand does not fail on supported platforms; fall back to the
		// clock so an id is still returned rather than panicking.
		v := uint64(time.Now().UnixNano())
		for i := range b {
			b[i] = byte(v >> (8 * i))
		}
	}
	var out [8]byte
	for i, v := range b {
		out[i] = idAlphabet[int(v)%len(idAlphabet)]
	}
	return string(out[:])
}

// SortedIDs returns ids in ascending order (stable ordering for ids with no
// numeric meaning).
func SortedIDs(ids []string) []string {
	out := append([]string(nil), ids...)
	sort.Strings(out)
	return out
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
// outdated processing card: "was new N" for head-side anchors, "was old N"
// for base-side (deleted-line) anchors.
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
	var b strings.Builder
	b.Grow(48)
	b.WriteString(strconv.Itoa(n))
	b.WriteByte(' ')
	b.WriteString(noun)
	b.WriteString(" (")
	sep := ""
	if c.Open > 0 {
		b.WriteString(strconv.Itoa(c.Open))
		b.WriteString(" open")
		sep = ", "
	}
	if c.Resolved > 0 {
		b.WriteString(sep)
		b.WriteString(strconv.Itoa(c.Resolved))
		b.WriteString(" resolved")
		sep = ", "
	}
	if c.Outdated > 0 {
		b.WriteString(sep)
		b.WriteString(strconv.Itoa(c.Outdated))
		b.WriteString(" outdated")
	}
	b.WriteByte(')')
	return b.String()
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
