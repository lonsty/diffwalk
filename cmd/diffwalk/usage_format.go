package main

import (
	"os"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

// usageDefaultWidth is the output width used for --help/usage text when
// COLUMNS is unset: wide enough for a typical definition line, narrow enough
// to stay readable on an 80-120 column terminal.
const usageDefaultWidth = 100

// usageMinWidth and usageMaxWidth clamp COLUMNS so a tiny or huge value never
// makes the usage unreadable or lets lines run off a normal terminal.
const (
	usageMinWidth = 60
	usageMaxWidth = 120
)

// usageWidth returns the width usage text wraps to: the COLUMNS environment
// variable when it is a positive integer, clamped to [usageMinWidth,
// usageMaxWidth], otherwise usageDefaultWidth.
func usageWidth() int {
	raw := strings.TrimSpace(os.Getenv("COLUMNS"))
	if raw == "" {
		return usageDefaultWidth
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return usageDefaultWidth
	}
	if n < usageMinWidth {
		return usageMinWidth
	}
	if n > usageMaxWidth {
		return usageMaxWidth
	}
	return n
}

// usageText wraps the raw usage text constant to the current output width.
func usageText(raw string) string {
	return formatUsage(raw, usageWidth())
}

// formatUsage wraps every line of a raw usage text to width display columns.
// Lines that already fit are kept verbatim. A synopsis line ("  diffwalk ...")
// breaks only between top-level "[...]" option groups, with continuation rows
// indented four spaces, so no option group is split across rows. A definition
// line ("  --flag   description", or a continuation row whose text starts at a
// definition column) word-wraps its description with continuation rows
// aligned to the description column. Any other overlong line word-wraps with
// its leading indent preserved on continuation rows. Nothing is truncated.
func formatUsage(raw string, width int) string {
	lines := strings.Split(raw, "\n")
	out := make([]string, 0, len(lines)+8)
	// defDescCol tracks the description column of the most recent definition
	// line so its continuation rows wrap aligned there too; -1 when the
	// current line is not part of a definition block.
	defDescCol := -1
	for _, ln := range lines {
		lead := usageLeadingSpaces(ln)
		trimmed := strings.TrimLeft(ln, " ")
		if defDescCol > 0 && lead == defDescCol && trimmed != "" {
			// Continuation of a definition line: wrap aligned to the same
			// column regardless of how long this row is.
			out = append(out, wrapUsageAligned(trimmed, lead, width)...)
			continue
		}
		if vwUsage(ln) <= width {
			out = append(out, ln)
			defDescCol = usageDefDescCol(ln, width)
			continue
		}
		if col := usageDefDescCol(ln, width); col > 0 {
			// Definition line: keep the key column, wrap the description.
			out = append(out, wrapUsageDefinition(ln, lead, col, width)...)
			defDescCol = col
			continue
		}
		if isUsageSynopsis(ln) {
			out = append(out, wrapUsageSynopsis(ln, width)...)
			defDescCol = -1
			continue
		}
		defDescCol = -1
		out = append(out, wrapUsageAligned(trimmed, lead, width)...)
	}
	return strings.Join(out, "\n")
}

// vwUsage returns the display width of a plain (unstyled) usage line.
func vwUsage(s string) int { return ansi.StringWidth(s) }

// usageLeadingSpaces counts the leading ASCII spaces of s.
func usageLeadingSpaces(s string) int {
	n := 0
	for n < len(s) && s[n] == ' ' {
		n++
	}
	return n
}

// isUsageSynopsis reports whether a line is a command synopsis carrying at
// least one top-level "[...]" option group: a two-space-indented line that
// starts with "diffwalk " or with a "--flag" (e.g. the --debug-diff synopsis
// under diagnostics).
func isUsageSynopsis(ln string) bool {
	if !strings.HasPrefix(ln, "  ") || strings.HasPrefix(ln, "   ") {
		return false
	}
	body := ln[2:]
	if !strings.HasPrefix(body, "diffwalk ") && !strings.HasPrefix(body, "--") {
		return false
	}
	return hasUsageOptionGroup(usageSynopsisTokens(ln))
}

// hasUsageOptionGroup reports whether any token is a top-level "[--flag ...]"
// option group (a literal "[...]" metavariable in a description is not one).
func hasUsageOptionGroup(tokens []string) bool {
	for _, tok := range tokens[1:] {
		if strings.HasPrefix(tok, "[--") {
			return true
		}
	}
	return false
}

// isUsageVarKey reports whether rest starts with an environment-variable or
// file-path style key token (DIFFWALK_HOME, NO_COLOR, $DIFFWALK_HOME/diffwalk.db),
// which is the key column of ENVIRONMENT and FILES definition rows.
func isUsageVarKey(rest string) bool {
	i := 0
	for i < len(rest) && rest[i] != ' ' {
		i++
	}
	if i == 0 || i >= len(rest) {
		return false
	}
	tok := rest[:i]
	upper := false
	for j := 0; j < len(tok); j++ {
		c := tok[j]
		switch {
		case c >= 'A' && c <= 'Z':
			upper = true
		case c >= 'a' && c <= 'z':
		case c >= '0' && c <= '9':
		case c == '_' || c == '$' || c == '.' || c == '/' || c == '-':
		default:
			return false
		}
	}
	return upper
}

// isUsageCommandKey reports whether key is a COMMANDS/CHECKS table name: a
// single all-lower-case word like "comment" or a hyphenated name like
// "by-dir", matching the rows isUsageDefinitionLine styles in colour.
func isUsageCommandKey(key string) bool {
	// Setting-table keys are "key VALUE": a command word plus one metavariable
	// token (base REF, compare two-dot|three-dot, icons BOOL).
	if sp := strings.IndexByte(key, ' '); sp > 0 && !strings.Contains(key[sp+1:], " ") {
		val := key[sp+1:]
		if !isUsageCommandKey(key[:sp]) {
			return false
		}
		for i := 0; i < len(val); i++ {
			c := val[i]
			if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '|' || c == '_' || c == '.') {
				return false
			}
		}
		return true
	}
	if key == "(none)" {
		return true
	}
	if len(key) == 0 || key[0] < 'a' || key[0] > 'z' {
		return false
	}
	for i := 0; i < len(key); i++ {
		c := key[i]
		if !((c >= 'a' && c <= 'z') || c == '-') {
			return false
		}
	}
	return key[len(key)-1] != '-'
}

// usageDefDescCol reports the 0-based display column where a definition
// line's description starts: leading spaces, then a key column, then at
// least two spaces. The key column is a flag list ("--compare MODE",
// "-h, --help"), an environment/file key ("DIFFWALK_HOME",
// "$DIFFWALK_HOME/diffwalk.db") or a command example ("diffwalk origin/master").
// It returns 0 when the line is not a definition line or its key column
// would leave fewer than 8 columns for the description.
func usageDefDescCol(ln string, width int) int {
	lead := usageLeadingSpaces(ln)
	if lead < 2 || lead >= len(ln) {
		return 0
	}
	rest := ln[lead:]
	// Find the first run of two or more spaces separating key and description.
	k := -1
	for i := 0; i+1 < len(rest); i++ {
		if rest[i] == ' ' && rest[i+1] == ' ' {
			k = i
			break
		}
	}
	if k <= 0 {
		return 0
	}
	key := rest[:k]
	if !strings.HasPrefix(key, "-") && !isUsageVarKey(rest) && !strings.HasPrefix(key, "diffwalk ") && key != "diffwalk" && !isUsageCommandKey(key) {
		return 0
	}
	j := k
	for j < len(rest) && rest[j] == ' ' {
		j++
	}
	if j >= len(rest) {
		return 0
	}
	col := lead + j
	// Keep at least a few columns for the description; a key column wider
	// than that is not treated as a definition line.
	if col > width-8 {
		return 0
	}
	return col
}

// wrapUsageDefinition wraps a definition line whose description starts at
// column col: the first row keeps the line verbatim up to its first word
// boundary that fits, and continuation rows are indented to col.
func wrapUsageDefinition(ln string, lead, col, width int) []string {
	head := ln[:col]
	desc := ln[col:]
	avail := width - col
	if avail < 8 {
		avail = 8
	}
	words := wrapUsageWords(desc, avail)
	if len(words) == 0 {
		return []string{ln}
	}
	out := make([]string, 0, len(words))
	indent := strings.Repeat(" ", col)
	for i, wl := range words {
		if i == 0 {
			out = append(out, head+wl)
		} else {
			out = append(out, indent+wl)
		}
	}
	return out
}

// wrapUsageAligned word-wraps text to width - lead columns and indents every
// row by lead spaces.
func wrapUsageAligned(text string, lead, width int) []string {
	avail := width - lead
	if avail < 8 {
		avail = 8
	}
	words := wrapUsageWords(text, avail)
	indent := strings.Repeat(" ", lead)
	out := make([]string, 0, len(words))
	for _, wl := range words {
		out = append(out, indent+wl)
	}
	return out
}

// wrapUsageSynopsis breaks a "  diffwalk ..." synopsis line between
// top-level "[...]" option groups so a group is never split across rows:
// continuation rows are indented four spaces and each group's text (with its
// leading space separator) is kept whole. A single group wider than the
// terminal is hard-wrapped as a last resort.
func wrapUsageSynopsis(ln string, width int) []string {
	const cont = "    "
	tokens := usageSynopsisTokens(ln)
	if len(tokens) == 0 {
		return []string{ln}
	}
	lead := strings.Repeat(" ", usageLeadingSpaces(ln))
	rows := []string{lead + tokens[0]}
	for _, tok := range tokens[1:] {
		last := rows[len(rows)-1]
		if vwUsage(last)+1+vwUsage(tok) <= width {
			rows[len(rows)-1] = last + " " + tok
			continue
		}
		// Start a new continuation row; a single group too wide to fit on
		// any row is hard-wrapped to the available width.
		avail := width - len(cont)
		if avail < 8 {
			avail = 8
		}
		// A group wider than a continuation row breaks between its "|"
		// alternation values instead of mid-word.
		for _, piece := range wrapUsagePieces(wrapUsageBreakable(tok), avail) {
			rows = append(rows, cont+piece)
		}
	}
	return rows
}

// usageSynopsisTokens splits a synopsis line into the command prefix and each
// top-level "[...]" option group (a group keeps its surrounding brackets and
// any trailing "..." or "|..." suffix attached to it). Plain words outside
// brackets join the current token.
func usageSynopsisTokens(ln string) []string {
	var tokens []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			tokens = append(tokens, cur.String())
			cur.Reset()
		}
	}
	depth := 0
	inGroup := false
	runes := []rune(ln)
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		switch {
		case r == '[' && !inGroup:
			if cur.Len() > 0 {
				// A '[' inside an existing word (e.g. a shell parameter
				// expansion) is not an option group: keep it in the word.
				cur.WriteRune(r)
				continue
			}
			inGroup = true
			depth = 1
			cur.WriteRune(r)
		case r == '[' && inGroup:
			depth++
			cur.WriteRune(r)
		case r == ']' && inGroup:
			depth--
			cur.WriteRune(r)
			if depth == 0 {
				inGroup = false
				// Attach an immediately following suffix ("...", "|x") to the
				// same option group token.
				for i+1 < len(runes) && runes[i+1] != ' ' && runes[i+1] != '[' {
					i++
					cur.WriteRune(runes[i])
				}
				flush()
			}
		case r == ' ' && !inGroup:
			flush()
		default:
			cur.WriteRune(r)
		}
	}
	flush()
	return tokens
}

// wrapUsageBreakable splits text into wrap units at spaces and after "|"
// (an inlined alternation list inside an option group), so a long
// "flag(a|b|...)" group wraps between alternatives instead of mid-word.
func wrapUsageBreakable(text string) []string {
	var units []string
	var cur strings.Builder
	for _, r := range text {
		if r == ' ' {
			if cur.Len() > 0 {
				units = append(units, cur.String())
				cur.Reset()
			}
			units = append(units, " ")
			continue
		}
		cur.WriteRune(r)
		if r == '|' {
			units = append(units, cur.String())
			cur.Reset()
		}
	}
	if cur.Len() > 0 {
		units = append(units, cur.String())
	}
	return units
}

// wrapUsagePieces wraps pre-split units (from wrapUsageBreakable) into rows of
// at most width columns. Units are never split unless a single unit is wider
// than width, in which case it is hard-wrapped.
func wrapUsagePieces(units []string, width int) []string {
	if width < 1 {
		width = 1
	}
	if len(units) == 0 {
		return []string{""}
	}
	var rows []string
	var cur strings.Builder
	curW := 0
	for _, u := range units {
		if u == " " {
			if curW == 0 {
				continue
			}
			if curW+1 > width {
				rows = append(rows, cur.String())
				cur.Reset()
				curW = 0
				continue
			}
			cur.WriteByte(' ')
			curW++
			continue
		}
		uw := vwUsage(u)
		if curW+uw <= width {
			cur.WriteString(u)
			curW += uw
			continue
		}
		if curW > 0 {
			rows = append(rows, strings.TrimRight(cur.String(), " "))
			cur.Reset()
			curW = 0
		}
		if uw <= width {
			cur.WriteString(u)
			curW = uw
			continue
		}
		pieces := wrapUsageHard(u, width)
		for i, piece := range pieces {
			if i < len(pieces)-1 {
				rows = append(rows, piece)
			} else {
				cur.WriteString(piece)
				curW = vwUsage(piece)
			}
		}
	}
	if cur.Len() > 0 {
		rows = append(rows, strings.TrimRight(cur.String(), " "))
	}
	if len(rows) == 0 {
		rows = []string{""}
	}
	return rows
}

// wrapUsageWords word-wraps text to width columns at spaces and rune
// boundaries; a word wider than width is broken at the last rune that fits.
// The returned rows keep the text's words in order with single spaces.
func wrapUsageWords(text string, width int) []string {
	if width < 1 {
		width = 1
	}
	if vwUsage(text) <= width {
		return []string{text}
	}
	// Leading whitespace is handled by the caller (definition column or
	// paragraph indent), so wrap the trimmed text and keep interior spacing.
	return wrapUsagePieces(wrapUsageBreakable(strings.TrimRight(text, " ")), width)
}

// wrapUsageHard breaks a single overlong word into pieces of at most width
// display columns on rune boundaries (never splitting a UTF-8 sequence).
func wrapUsageHard(word string, width int) []string {
	if width < 1 {
		width = 1
	}
	var out []string
	var cur strings.Builder
	curW := 0
	for len(word) > 0 {
		r, size := utf8.DecodeRuneInString(word)
		rw := ansi.StringWidth(string(r))
		if rw == 0 && unicode.IsControl(r) {
			rw = 0
		}
		if curW+rw > width && cur.Len() > 0 {
			out = append(out, cur.String())
			cur.Reset()
			curW = 0
		}
		cur.WriteString(word[:size])
		curW += rw
		word = word[size:]
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	if len(out) == 0 {
		out = []string{""}
	}
	return out
}
