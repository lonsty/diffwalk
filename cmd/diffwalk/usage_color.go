package main

import (
	"io"
	"os"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
)

// ANSI styles used by the help renderer: the same two-tone scheme as modern
// CLIs (clap/gh) — bold title, bold cyan section headings and definition keys,
// plain descriptions so long text stays readable, dim secondary notes.
const (
	usageBold     = "\x1b[1m"
	usageBoldCyan = "\x1b[1;36m"
	usageDim      = "\x1b[2m"
	usageReset    = "\x1b[0m"
)

// usageTextFor renders raw usage wrapped to the output width and, when w is a
// colour terminal, styles it (bold title, bold cyan headings and keys, plain
// descriptions). Pipes, files, tests and NO_COLOR keep the plain wrapped
// text, so scripts and greps see exactly the canonical text.
func usageTextFor(w io.Writer, raw string) string {
	return usageColorizePlain(formatUsage(raw, usageWidth()), w)
}

// usageColorizePlain styles already-rendered plain usage text for w when w is
// a colour terminal (char device, NO_COLOR unset, colour profile not Ascii).
func usageColorizePlain(plain string, w io.Writer) string {
	return usageColorizeWith(plain, w, colorizeUsage)
}

// usageColorizeKeymap styles the "help keys" key reference for w.
func usageColorizeKeymap(plain string, descCol int, w io.Writer) string {
	return usageColorizeWith(plain, w, func(s string) string {
		return colorizeKeymapUsage(s, descCol)
	})
}

// usageColorizeWith applies style only when w is a terminal that supports
// colour; every other writer keeps the plain text.
func usageColorizeWith(plain string, w io.Writer, style func(string) string) string {
	f, ok := w.(*os.File)
	if !ok {
		return plain
	}
	if fi, err := f.Stat(); err != nil || fi.Mode()&os.ModeCharDevice == 0 {
		return plain
	}
	if os.Getenv("NO_COLOR") != "" {
		return plain
	}
	term := strings.TrimSpace(os.Getenv("TERM"))
	if term == "" || term == "dumb" {
		return plain
	}
	if termenv.NewOutput(f).ColorProfile() == termenv.Ascii {
		return plain
	}
	return style(plain)
}

var reSectionHeading = regexp.MustCompile(`^[A-Z][A-Z0-9 -]{2,}$`)

// colorizeUsage styles plain usage text for a terminal. ANSI escapes add zero
// display width, so the wrapping and column alignment computed on the plain
// text still hold.
func colorizeUsage(plain string) string {
	lines := strings.Split(plain, "\n")
	var b strings.Builder
	for i, ln := range lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		switch {
		case i == 0 && strings.Contains(ln, " — "):
			b.WriteString(usageBold + ln + usageReset)
		case reSectionHeading.MatchString(ln):
			b.WriteString(usageBoldCyan + ln + usageReset)
		case isUsageSynopsisLine(ln):
			b.WriteString(styleUsageSynopsis(ln))
		case isUsageDefinitionLine(ln):
			b.WriteString(styleUsageDefinition(ln))
		default:
			b.WriteString(ln)
		}
	}
	return b.String()
}

// isUsageSynopsisLine reports whether ln is a USAGE synopsis row: a two-space
// indented "diffwalk ..." form or a four-space indented "[--flag ...]"
// continuation row produced by wrapUsageSynopsis.
func isUsageSynopsisLine(ln string) bool {
	return ln == "  diffwalk" || strings.HasPrefix(ln, "  diffwalk ") || strings.HasPrefix(ln, "    [")
}

// styleUsageSynopsis bolds the command words ("diffwalk" plus its lower-case
// subcommand names) and leaves the arguments and options plain.
func styleUsageSynopsis(ln string) string {
	end := usageSynopsisPrefixEnd(ln)
	if end <= 0 {
		return ln
	}
	return usageBold + ln[:end] + usageReset + ln[end:]
}

// usageSynopsisPrefixEnd returns the byte offset just past "diffwalk" and the
// lower-case command words that follow it, or -1 when ln does not start with
// an indented "diffwalk" synopsis.
func usageSynopsisPrefixEnd(ln string) int {
	i := usageLeadingSpaces(ln)
	if !strings.HasPrefix(ln[i:], "diffwalk") {
		return -1
	}
	i += len("diffwalk")
	for i < len(ln) && ln[i] == ' ' {
		j := i + 1
		if j >= len(ln) || ln[j] < 'a' || ln[j] > 'z' {
			break
		}
		k := j
		for k < len(ln) && ((ln[k] >= 'a' && ln[k] <= 'z') || (ln[k] >= '0' && ln[k] <= '9') || ln[k] == '-') {
			k++
		}
		if k < len(ln) && ln[k] != ' ' {
			break
		}
		i = k
	}
	return i
}

// styleUsageDefinition styles one definition row: the key column (flag,
// environment/file key or subcommand name) bold cyan, the description plain.
func styleUsageDefinition(ln string) string {
	end := -1
	for j := 2; j+1 < len(ln); j++ {
		if ln[j] == ' ' && ln[j+1] == ' ' {
			end = j
			break
		}
	}
	if end < 0 {
		if strings.HasPrefix(ln[2:], "diffwalk") {
			// Example command with no description column: style only the
			// command words like a synopsis row.
			return styleUsageSynopsis(ln)
		}
		return ln[:2] + usageBoldCyan + ln[2:] + usageReset
	}
	return ln[:2] + usageBoldCyan + ln[2:end] + usageReset + ln[end:]
}

// colorizeKeymapUsage styles the "help keys" reference: the title line bold,
// the "KEYS" block heading and "  section:" headings bold cyan, the key column
// bold cyan, descriptions plain and indented notes dim. descCol is the display
// column where descriptions start (four-space indent plus the key column).
func colorizeKeymapUsage(plain string, descCol int) string {
	lines := strings.Split(plain, "\n")
	var b strings.Builder
	for i, ln := range lines {
		if i > 0 {
			b.WriteByte('\n')
		}
		lead := usageLeadingSpaces(ln)
		switch {
		case i == 0 && strings.Contains(ln, " — "):
			b.WriteString(usageBold + ln + usageReset)
		case ln == "KEYS" || ln == "keys:" || (lead == 2 && strings.HasSuffix(ln, ":")):
			b.WriteString(usageBoldCyan + ln + usageReset)
		case descCol > 0 && lead == 4 && len(ln) > 4:
			keyEnd := usageColumnOffset(ln, 4, descCol)
			key := ln[4:keyEnd]
			trim := len(key)
			for trim > 0 && key[trim-1] == ' ' {
				trim--
			}
			b.WriteString(ln[:4] + usageBoldCyan + key[:trim] + usageReset + key[trim:])
			if keyEnd < len(ln) {
				b.WriteString(ln[keyEnd:])
			}
		case descCol > 0 && lead > descCol:
			b.WriteString(usageDim + ln + usageReset)
		default:
			b.WriteString(ln)
		}
	}
	return b.String()
}

// usageColumnOffset returns the byte offset in ln where display column target
// starts, starting the scan at byte offset from. Multi-byte key glyphs are
// measured by display width so the key column is never sliced inside a rune.
func usageColumnOffset(ln string, from, target int) int {
	col := from
	i := from
	for i < len(ln) && col < target {
		r, size := utf8.DecodeRuneInString(ln[i:])
		w := ansi.StringWidth(string(r))
		if col+w > target {
			break
		}
		col += w
		i += size
	}
	return i
}

// isUsageDefinitionLine reports whether ln is a definition row: indented two
// spaces and starting with a flag, an environment/file key or a command.
func isUsageDefinitionLine(ln string) bool {
	if len(ln) < 3 || ln[0] != ' ' || ln[1] != ' ' || ln[2] == ' ' {
		return false
	}
	rest := ln[2:]
	if strings.HasPrefix(rest, "diffwalk ") {
		return true
	}
	if strings.HasPrefix(rest, "-") {
		for i := 1; i+1 < len(rest); i++ {
			if rest[i] == ' ' && rest[i+1] == ' ' {
				return true
			}
		}
		// A bare flag row with no description token is still a definition.
		return !strings.Contains(rest, " ")
	}
	if isUsageKeyWord(rest) {
		// A real definition row has a two-space gap after its key; wrapped
		// prose continuation rows do not.
		sp := strings.IndexByte(rest, ' ')
		if sp <= 0 || sp+1 >= len(rest) || rest[sp+1] != ' ' {
			return false
		}
		return strings.TrimSpace(rest[sp:]) != ""
	}
	// COMMANDS rows: a lower-case subcommand name followed by two spaces.
	sp := strings.Index(rest, "  ")
	if sp <= 0 {
		return false
	}
	name := rest[:sp]
	for i := 0; i < len(name); i++ {
		c := name[i]
		if !((c >= 'a' && c <= 'z') || c == '-') && name != "(none)" {
			return false
		}
	}
	return true
}

// isUsageKeyWord reports whether rest starts with an environment/file key
// token (an all-upper-case name like DIFFWALK_HOME or NO_COLOR, or a $-rooted
// path like $DIFFWALK_HOME/diffwalk.db), so prose rows that merely start with
// a capitalised word are never mistaken for definition rows.
func isUsageKeyWord(rest string) bool {
	i := 0
	for i < len(rest) && rest[i] != ' ' {
		i++
	}
	if i == 0 || i >= len(rest) {
		return false
	}
	tok := rest[:i]
	if strings.HasPrefix(tok, "$") {
		return true
	}
	upper := 0
	for j := 0; j < len(tok); j++ {
		c := tok[j]
		switch {
		case c >= 'A' && c <= 'Z':
			upper++
		case c >= '0' && c <= '9', c == '_', c == '-', c == '.':
		default:
			return false
		}
	}
	return upper >= 2
}
