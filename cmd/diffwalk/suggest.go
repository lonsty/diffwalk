package main

import (
	"sort"
	"strings"
)

// suggestNearest returns the closest candidates to input (case-insensitive
// Damerau-Levenshtein distance, allowing adjacent transpositions), at most
// limit entries, sorted by distance then candidate. It returns nil when no
// candidate is within the threshold: distance <= 1 for names up to 4 chars,
// <= 2 otherwise; an empty/1-char input or an exact match never suggests.
func suggestNearest(input string, candidates []string, limit int) []string {
	in := strings.ToLower(strings.TrimSpace(input))
	if len(in) < 2 || len(candidates) == 0 || limit <= 0 {
		return nil
	}
	type cand struct {
		name string
		dist int
		pref bool
	}
	seen := map[string]bool{}
	var hits []cand
	for _, c := range candidates {
		key := strings.ToLower(c)
		if key == "" || seen[key] || c == input {
			continue
		}
		// An exact case-insensitive match is the intended name: suggest the
		// canonical spelling when the case differs (e.g. --JSON -> --json)
		// and skip it when identical.
		d := damerauLevenshtein(in, key)
		th := 2
		if len([]rune(key)) <= 4 {
			th = 1
		}
		if d > th {
			continue
		}
		seen[key] = true
		hits = append(hits, cand{name: c, dist: d, pref: strings.HasPrefix(key, in) || strings.HasPrefix(in, key)})
	}
	sort.SliceStable(hits, func(i, j int) bool {
		if hits[i].dist != hits[j].dist {
			return hits[i].dist < hits[j].dist
		}
		if hits[i].pref != hits[j].pref {
			return hits[i].pref
		}
		return hits[i].name < hits[j].name
	})
	if len(hits) > limit {
		hits = hits[:limit]
	}
	out := make([]string, len(hits))
	for i, h := range hits {
		out[i] = h.name
	}
	return out
}

// damerauLevenshtein computes the optimal-string-alignment distance between a
// and b: insertions, deletions, substitutions and adjacent transpositions each
// cost 1.
func damerauLevenshtein(a, b string) int {
	ar, br := []rune(a), []rune(b)
	la, lb := len(ar), len(br)
	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}
	d := make([][]int, la+1)
	for i := range d {
		d[i] = make([]int, lb+1)
		d[i][0] = i
	}
	for j := 0; j <= lb; j++ {
		d[0][j] = j
	}
	for i := 1; i <= la; i++ {
		for j := 1; j <= lb; j++ {
			cost := 1
			if ar[i-1] == br[j-1] {
				cost = 0
			}
			v := min(d[i-1][j]+1, min(d[i][j-1]+1, d[i-1][j-1]+cost))
			if i > 1 && j > 1 && ar[i-1] == br[j-2] && ar[i-2] == br[j-1] {
				if t := d[i-2][j-2] + 1; t < v {
					v = t
				}
			}
			d[i][j] = v
		}
	}
	return d[la][lb]
}

// suggestNote formats a " (did you mean ...?)" suffix for err messages, or
// "" when there is no close candidate.
func suggestNote(input string, candidates []string) string {
	hits := suggestNearest(input, candidates, 2)
	if len(hits) == 0 {
		return ""
	}
	for i, h := range hits {
		hits[i] = "\"" + h + "\""
	}
	return " (did you mean " + strings.Join(hits, " or ") + "?)"
}

// suggestFlagNote is suggestNote for flag names: candidates are bare names
// (e.g. "json"), input is the bare flag name; the result renders "--name".
func suggestFlagNote(input string, candidates []string) string {
	hits := suggestNearest(input, candidates, 2)
	if len(hits) == 0 {
		return ""
	}
	for i, h := range hits {
		hits[i] = "--" + h
	}
	return " (did you mean " + strings.Join(hits, " or ") + "?)"
}

// knownFlags collects the union of value, bool and multi flag names for the
// suggestion candidates of parseFlagsMulti.
func knownFlags(valueFlags, boolFlags, multiFlags []string) []string {
	out := make([]string, 0, len(valueFlags)+len(boolFlags)+len(multiFlags))
	out = append(out, valueFlags...)
	out = append(out, boolFlags...)
	out = append(out, multiFlags...)
	return out
}
