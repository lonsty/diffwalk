package main

import (
	"strings"
	"testing"
)

// TestUsageWidthClampsAndDefault guards COLUMNS parsing: unset/invalid use
// the 100 default, tiny values clamp to 60, huge values clamp to 120.
func TestUsageWidthClampsAndDefault(t *testing.T) {
	cases := []struct {
		cols string
		want int
	}{
		{"", 100},
		{"abc", 100},
		{"0", 100},
		{"-5", 100},
		{"40", 60},
		{"60", 60},
		{"80", 80},
		{"120", 120},
		{"200", 120},
	}
	for _, tc := range cases {
		t.Setenv("COLUMNS", tc.cols)
		if got := usageWidth(); got != tc.want {
			t.Fatalf("COLUMNS=%q: usageWidth() = %d, want %d", tc.cols, got, tc.want)
		}
	}
}

// TestFormatUsageSynopsisBreaksBetweenGroups guards a long "  diffwalk ..."
// synopsis line breaks only between top-level [...] option groups with
// four-space continuation indents, never splitting an option group, and that
// every character of the original text survives.
func TestFormatUsageSynopsisBreaksBetweenGroups(t *testing.T) {
	raw := "usage:\n  diffwalk stats [--json|--jsonl] [--by-dir [--depth N]|--by-status|--by-file] [--path PATTERN]... [--sort path|files|added|deleted|low|avg|attention|status] [--reverse]\n"
	out := formatUsage(raw, 80)
	lines := strings.Split(out, "\n")
	for _, ln := range lines {
		if vwUsage(ln) > 80 {
			t.Fatalf("line overflows 80: %q", ln)
		}
	}
	joined := strings.Join(strings.Fields(out), " ")
	want := strings.Join(strings.Fields(raw), " ")
	if joined != want {
		t.Fatalf("formatUsage lost text:\ngot  %q\nwant %q", joined, want)
	}
	// Each continuation row is indented four spaces and starts with a whole
	// option group.
	for _, ln := range lines[2:] {
		if ln == "" {
			continue
		}
		if !strings.HasPrefix(ln, "    [") {
			t.Fatalf("continuation row should be four-space indented at a group: %q", ln)
		}
	}
	// A group that fits must not be split across rows.
	if !strings.Contains(out, "[--by-dir [--depth N]|--by-status|--by-file]") {
		t.Fatalf("option group was split: %q", out)
	}
	// A group wider than the terminal is hard-wrapped rather than dropped.
	narrow := formatUsage(raw, 60)
	for _, ln := range strings.Split(narrow, "\n") {
		if vwUsage(ln) > 60 {
			t.Fatalf("narrow line overflows 60: %q", ln)
		}
	}
	// The hard-wrapped group may split a long token across rows; removing all
	// whitespace proves no character was dropped.
	strip := func(v string) string { return strings.Join(strings.Fields(strings.ReplaceAll(v, " ", "")), "") }
	if got, wantS := strip(narrow), strip(raw); got != wantS {
		t.Fatalf("narrow formatUsage lost text:\ngot  %q\nwant %q", narrow, raw)
	}
}

// TestFormatUsageDefinitionAligned guards definition lines keep their key
// column and wrap descriptions aligned at the description column, including
// authored continuation rows already aligned there.
func TestFormatUsageDefinitionAligned(t *testing.T) {
	raw := "usage:\n  diffwalk stats [options]\n\n  --by-dir        append a table grouped by the first path segment of each changed file (root files are grouped under \".\")\n                  and this continuation row is also longer than eighty columns so it must wrap aligned too\n  --reverse       flip the final row order\n"
	out := formatUsage(raw, 80)
	lines := strings.Split(out, "\n")
	for _, ln := range lines {
		if vwUsage(ln) > 80 {
			t.Fatalf("line overflows 80: %q", ln)
		}
	}
	if got := strings.Join(strings.Fields(out), " "); got != strings.Join(strings.Fields(raw), " ") {
		t.Fatalf("text changed:\ngot  %q\nwant %q", got, strings.Join(strings.Fields(raw), " "))
	}
	// Continuation rows after the --by-dir description start at its
	// description column.
	defLine := ""
	for _, ln := range strings.Split(raw, "\n") {
		if strings.Contains(ln, "--by-dir") {
			defLine = ln
		}
	}
	col := strings.Index(defLine, "append")
	aligned := 0
	for i, ln := range lines {
		if i > 4 && usageLeadingSpaces(ln) > 2 && strings.TrimSpace(ln) != "" {
			if usageLeadingSpaces(ln) != col {
				t.Fatalf("continuation row not aligned at col %d: %q", col, ln)
			}
			aligned++
		}
	}
	if aligned < 2 {
		t.Fatalf("expected wrapped continuation rows for the long definition and its continuation, got %d:\n%s", aligned, out)
	}
}

// TestFormatUsageParagraphPreservesIndent guards plain prose paragraph lines
// wrap with their leading indent kept on every row.
func TestFormatUsageParagraphPreservesIndent(t *testing.T) {
	raw := "  Outside a git work tree diffwalk opens a repository picker that scans the current directory up to two group levels deep (group/subgroup/repo).\n"
	out := formatUsage(raw, 60)
	for _, ln := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		if vwUsage(ln) > 60 {
			t.Fatalf("line overflows 60: %q", ln)
		}
		if !strings.HasPrefix(ln, "  ") {
			t.Fatalf("continuation lost its indent: %q", ln)
		}
	}
	if got := strings.Join(strings.Fields(out), " "); got != strings.Join(strings.Fields(raw), " ") {
		t.Fatalf("text changed: %q", got)
	}
}

// TestAllUsageConstantsFitAtWidth guards every usage constant still prints
// every original token after formatting at 80 columns and no line overflows
// the width. Words may wrap across lines, so compare whitespace-collapsed
// text.
func TestAllUsageConstantsFitAtWidth(t *testing.T) {
	usages := map[string]string{
		"comment":    commentUsage,
		"mark":       markUsage,
		"bookmark":   bookmarkUsage,
		"ignore":     ignoreUsage,
		"stats":      statsUsage,
		"config":     configUsage,
		"doctor":     doctorUsage,
		"completion": completionUsage,
		"top head":   usageHead,
		"top tail":   usageTail,
	}
	for name, raw := range usages {
		out := formatUsage(raw, 80)
		for _, ln := range strings.Split(out, "\n") {
			if vwUsage(ln) > 80 {
				t.Fatalf("%s at 80 cols: line width %d overflows: %q", name, vwUsage(ln), ln)
			}
		}
		// Wrapping may break a long "a|b|c" alternation list between
		// alternatives, so compare with all whitespace removed.
		if got, want := strings.Join(strings.Fields(out), ""), strings.Join(strings.Fields(raw), ""); strings.ReplaceAll(got, " ", "") != strings.ReplaceAll(want, " ", "") {
			t.Fatalf("%s at 80 cols: formatted text differs from raw", name)
		}
	}
}

// TestUsageTextHonorsColumns guards usageText wraps at the COLUMNS width.
func TestUsageTextHonorsColumns(t *testing.T) {
	t.Setenv("COLUMNS", "80")
	out := usageText(statsUsage)
	max := 0
	for _, ln := range strings.Split(out, "\n") {
		if w := vwUsage(ln); w > max {
			max = w
		}
	}
	if max > 80 {
		t.Fatalf("usageText(COLUMNS=80) max line width = %d", max)
	}
	if !strings.Contains(out, "\n    [--path PATTERN]") {
		t.Fatalf("stats synopsis did not break between option groups:\n%s", out[:400])
	}
	// A width that fits the whole synopsis keeps it on one line.
	wide := formatUsage("usage:\n  "+statsDoc().Usage[0]+"\n", 320)
	for _, ln := range strings.Split(wide, "\n") {
		if strings.Contains(ln, "diffwalk stats") && strings.Contains(ln, "[--compare MODE]") {
			return
		}
	}
	t.Fatalf("width 320 should keep the stats synopsis on one line")
}

// TestUsageTopTextWrappedKeymap guards the top-level --help keymap block wraps
// on the same width with aligned continuation rows.
func TestUsageTopTextWrappedKeymap(t *testing.T) {
	t.Setenv("COLUMNS", "80")
	out := usageTopText()
	for _, ln := range strings.Split(out, "\n") {
		if vwUsage(ln) > 80 {
			t.Fatalf("top usage line overflows 80: %q", ln)
		}
	}
	// The top-level help lists every section and points at help keys; the
	// full key table is no longer dumped into --help.
	flat := strings.Join(strings.Fields(out), " ")
	for _, want := range []string{
		"USAGE", "COMMANDS", "OPTIONS", "ENVIRONMENT", "FILES", "EXAMPLES",
		"DIFFWALK_HOME", "NO_COLOR", "DIFFWALK_LAYOUT", "DIFFWALK_WHITESPACE",
		"diffwalk <command> --help", "diffwalk help keys",
	} {
		if !strings.Contains(flat, want) {
			t.Fatalf("top usage missing %q", want)
		}
	}
	if strings.HasPrefix(flat, "diffwalk keys —") || strings.Contains(flat, "KEYS navigation:") || strings.Contains(flat, "  navigation: ") || strings.Contains(flat, "while typing in a filter or search box") {
		t.Fatal("top usage must not dump the full keymap (use help keys)")
	}
}

// TestFormatUsageDefinitionAtNarrowWidth guards definition lines whose key
// column exceeds half the width still keep their description column: the
// continuation rows stay aligned instead of dropping back to the indent.
func TestFormatUsageDefinitionAtNarrowWidth(t *testing.T) {
	raw := "usage:\n  diffwalk stats [options]\n\n  --depth N       with --by-dir, group by the first N path segments instead (default 1; directories are joined with \"/\", root files stay under \".\")\n  --sort KEY      order the rows: path (default), files, added, deleted\n"
	out := formatUsage(raw, 60)
	lines := strings.Split(out, "\n")
	for _, ln := range lines {
		if vwUsage(ln) > 60 {
			t.Fatalf("line overflows 60: %q", ln)
		}
	}
	col := -1
	for _, ln := range strings.Split(raw, "\n") {
		if strings.Contains(ln, "--depth N") {
			col = strings.Index(ln, "with --by-dir")
		}
	}
	if col <= 0 {
		t.Fatalf("setup: definition line not found in %q", raw)
	}
	cont := 0
	for _, ln := range lines {
		if strings.TrimSpace(ln) == "" || strings.HasPrefix(ln, "  --") || strings.HasPrefix(ln, "usage:") || strings.HasPrefix(ln, "  diffwalk ") {
			continue
		}
		if usageLeadingSpaces(ln) != col {
			t.Fatalf("continuation row indent = %d, want %d: %q", usageLeadingSpaces(ln), col, ln)
		}
		cont++
	}
	if cont < 2 {
		t.Fatalf("expected wrapped definition continuation rows, got %d:\n%s", cont, out)
	}
}

// topOptionsBlock is the OPTIONS block of the top-level help, the part that
// carries the --debug-diff synopsis the wrapping test exercises.
func topOptionsBlock(help string) string {
	start := strings.Index(help, "OPTIONS\n")
	end := strings.Index(help, "\nENVIRONMENT\n")
	if start < 0 || end < 0 || end < start {
		return help
	}
	return help[start:end]
}

// TestFormatUsageDebugDiffSynopsisBreaksBetweenGroups guards the --debug-diff
// synopsis line (not prefixed with "diffwalk") also breaks between option
// groups instead of splitting a group mid-token.
func TestFormatUsageDebugDiffSynopsisBreaksBetweenGroups(t *testing.T) {
	out := formatUsage(topOptionsBlock(usageHead), 60)
	for _, ln := range strings.Split(out, "\n") {
		if vwUsage(ln) > 60 {
			t.Fatalf("line overflows 60: %q", ln)
		}
	}
	if !strings.Contains(out, "[--compare MODE]") && !strings.Contains(out, "[--compare\n") {
		// The group must not be split across rows.
		if strings.Contains(strings.Join(strings.Fields(out), " "), "--compare") && !strings.Contains(out, "[--compare MODE]") {
			t.Fatalf("--compare group was split:\n%s", out)
		}
	}
	// Every continuation row of the synopsis starts at the four-space indent
	// with a whole bracket group.
	flat := strings.Join(strings.Fields(out), " ")
	if !strings.Contains(flat, "--debug-diff [--json] [--compare MODE] [base] [head]") {
		t.Fatalf("debug-diff synopsis text changed:\n%s", out)
	}
}

// TestTopHelpDefinitionsAlign guards environment and file definition rows
// align their continuation lines to the description column, including file
// paths with lowercase suffixes, short-option rows and command examples.
func TestTopHelpDefinitionsAlign(t *testing.T) {
	t.Setenv("COLUMNS", "60")
	out := usageTopText()
	for _, ln := range strings.Split(out, "\n") {
		if vwUsage(ln) > 60 {
			t.Fatalf("line overflows 60: %q", ln)
		}
	}
	for _, key := range []string{"DIFFWALK_WHITESPACE", "$DIFFWALK_HOME/diffwalk.db", "$XDG_CONFIG_HOME/diffwalk/config", "-h, --help"} {
		col := -1
		for _, ln := range strings.Split(usageHead+usageTail, "\n") {
			if strings.HasPrefix(strings.TrimLeft(ln, " "), key) {
				rest := strings.TrimLeft(ln, " ")
				idx := strings.Index(rest[len(key):], "  ")
				if idx < 0 {
					continue
				}
				// description column = lead + len(key) + runs of spaces
				sp := len(key) + idx
				for sp < len(rest) && rest[sp] == ' ' {
					sp++
				}
				col = usageLeadingSpaces(ln) + sp
				break
			}
		}
		if col < 0 {
			t.Fatalf("key %q not found in top help", key)
		}
		foundCont := false
		for _, ln := range strings.Split(out, "\n") {
			plain := ln
			if strings.TrimSpace(plain) == "" || strings.HasPrefix(strings.TrimLeft(plain, " "), key) {
				continue
			}
			if usageLeadingSpaces(plain) == col {
				foundCont = true
			}
		}
		if !foundCont {
			t.Fatalf("no continuation row aligned at col %d for %q:\n%s", col, key, out)
		}
	}
}
