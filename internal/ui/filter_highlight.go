package ui

import (
	"strings"

	"github.com/rivo/uniseg"
)

// filter_highlight.go computes the rune ranges of a filter query's matches in
// a displayed row label and writes text with those ranges emphasised. Each
// list page keeps its own matching semantics (case-insensitive substring for
// tree/repo/Claude filters, ordered fuzzy match for the ref picker); the
// highlight only marks where the existing matcher hit.

// substringMatchSpans returns the rune ranges [start,end) of every
// non-overlapping case-insensitive substring match of query in s. An empty
// query, no match, a string containing an escape sequence (styling text that
// already carries ANSI would split its sequences), a match that cuts a
// multi-rune grapheme cluster (splitting an emoji or combining mark would
// change the rendered width), or a query whose lowercasing changes the rune
// count (indices would misalign) returns nil.
func substringMatchSpans(s, query string) [][2]int {
	q := []rune(strings.ToLower(query))
	if len(q) == 0 || s == "" || strings.IndexByte(s, '\033') >= 0 {
		return nil
	}
	if r := []rune(s); len(r) == 0 {
		return nil
	}
	low := []rune(strings.ToLower(s))
	if len(low) != len([]rune(s)) {
		return nil
	}
	var spans [][2]int
	for i := 0; i+len(q) <= len(low); {
		if runesEqualAt(low, q, i) {
			spans = append(spans, [2]int{i, i + len(q)})
			i += len(q)
			continue
		}
		i++
	}
	for _, sp := range spans {
		if cutsGraphemeCluster(s, sp[0]) || cutsGraphemeCluster(s, sp[1]) {
			return nil
		}
	}
	return spans
}

// cutsGraphemeCluster reports whether rune index idx falls strictly inside a
// multi-rune grapheme cluster of s (so styling at that boundary would split
// it). idx 0 and len(runes) are always boundaries.
func cutsGraphemeCluster(s string, idx int) bool {
	if idx <= 0 || strings.IndexByte(s, '\033') >= 0 {
		return false
	}
	runes := 0
	rest := s
	for len(rest) > 0 {
		cluster, next, _, _ := uniseg.FirstGraphemeClusterInString(rest, -1)
		clusterRunes := len([]rune(cluster))
		if runes < idx && idx < runes+clusterRunes {
			return true
		}
		runes += clusterRunes
		rest = next
	}
	return false
}

func runesEqualAt(low, q []rune, i int) bool {
	for k := range q {
		if low[i+k] != q[k] {
			return false
		}
	}
	return true
}

// fuzzyMatchSpans returns the rune ranges of the match fuzzyScore finds:
// every query rune appears in s in order, case-insensitively, and adjacent
// matched runes are merged into one span. The positions follow the same scan
// as fuzzyScore so the highlight agrees with branch filtering.
func fuzzyMatchSpans(s, query string) [][2]int {
	if query == "" || s == "" || strings.IndexByte(s, '\033') >= 0 {
		return nil
	}
	low := []rune(strings.ToLower(s))
	q := []rune(strings.ToLower(query))
	if len(low) != len([]rune(s)) {
		return nil
	}
	var spans [][2]int
	pos := 0
	for _, qr := range q {
		found := -1
		for i := pos; i < len(low); i++ {
			if low[i] == qr {
				found = i
				break
			}
		}
		if found < 0 {
			return nil
		}
		if n := len(spans); n > 0 && spans[n-1][1] == found {
			spans[n-1][1] = found + 1
		} else {
			spans = append(spans, [2]int{found, found + 1})
		}
		pos = found + 1
	}
	for _, sp := range spans {
		if cutsGraphemeCluster(s, sp[0]) || cutsGraphemeCluster(s, sp[1]) {
			return nil
		}
	}
	return spans
}

// writeMatchText writes text into b, styling spans with matchColor in bold
// and the rest with baseColor. With no spans it writes exactly what
// addColored(baseColor, text) (or addBoldColored when boldBase is true) would.
func (l *lineBuilder) writeMatchText(baseColor string, boldBase bool, matchColor, text string, spans [][2]int) {
	if len(spans) == 0 {
		if boldBase {
			l.addBoldColored(baseColor, text)
		} else {
			l.addColored(baseColor, text)
		}
		return
	}
	runes := []rune(text)
	at := 0
	writeSeg := func(start, end int, match bool) {
		if start >= end || start >= len(runes) {
			return
		}
		if end > len(runes) {
			end = len(runes)
		}
		seg := string(runes[start:end])
		switch {
		case match:
			l.addBoldColored(matchColor, seg)
		case boldBase:
			l.addBoldColored(baseColor, seg)
		default:
			l.addColored(baseColor, seg)
		}
	}
	for _, sp := range spans {
		if sp[0] > at {
			writeSeg(at, sp[0], false)
		}
		writeSeg(sp[0], sp[1], true)
		if sp[1] > at {
			at = sp[1]
		}
	}
	writeSeg(at, len(runes), false)
}
