package main

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// TestBookmarkHelpStructured guards the bookmark group and each subcommand use
// the structured layout and that subcommand help only describes its own command.
func TestBookmarkHelpStructured(t *testing.T) {
	t.Setenv("COLUMNS", "100")
	var out, errb bytes.Buffer
	if code := (&bookmarkCLI{stdout: &out, stderr: &errb, dir: t.TempDir()}).run([]string{"--help"}); code != 0 || errb.Len() != 0 {
		t.Fatalf("bookmark --help: code=%d stderr=%q", code, errb.String())
	}
	got := out.String()
	if !strings.HasPrefix(got, "diffwalk bookmark — manage line bookmarks\n\nUSAGE\n") {
		t.Fatalf("bookmark --help header wrong:\n%s", got[:min(200, len(got))])
	}
	for _, sec := range []string{"\nCOMMANDS\n", "\nOPTIONS\n", "\nNOTES\n"} {
		if !strings.Contains(got, sec) {
			t.Fatalf("bookmark --help missing %s:\n%s", sec, got)
		}
	}
	optFlat := strings.Join(strings.Fields(got[strings.Index(got, "\nOPTIONS\n"):strings.Index(got, "\nNOTES\n")]), " ")
	for _, want := range []string{"--json", "--jsonl", "--path PATTERN", "--scope KEY", "--side new|old", "--sort path|line", "--reverse", "--new N", "--old M", "--stdin", "--dry-run", "--base REF", "--head REF", "--compare MODE"} {
		if !strings.Contains(optFlat, want) {
			t.Fatalf("bookmark OPTIONS missing %q", want)
		}
	}
	// Definition rows align their descriptions and wrapped continuations.
	for _, name := range []string{"group", "list", "add", "remove", "checks", "clear", "prune"} {
		var o, e bytes.Buffer
		args := []string{"--help"}
		if name != "group" {
			args = []string{name, "--help"}
		}
		(&bookmarkCLI{stdout: &o, stderr: &e, dir: t.TempDir()}).run(args)
		doc := o.String()
		start := strings.Index(doc, "\nOPTIONS\n")
		if start < 0 {
			t.Fatalf("%s help has no OPTIONS section:\n%s", name, doc)
		}
		end := strings.Index(doc[start+1:], "\n\n")
		opts := doc[start+1 : start+1+end]
		col := -1
		for _, ln := range strings.Split(opts, "\n")[1:] {
			if !strings.HasPrefix(ln, "  ") {
				continue
			}
			if strings.HasPrefix(ln, "   ") {
				lead := len(ln) - len(strings.TrimLeft(ln, " "))
				if col >= 0 && lead != col {
					t.Fatalf("%s OPTIONS continuation at col %d, want %d: %q\n%s", name, lead, col, ln, opts)
				}
				continue
			}
			at := strings.Index(ln[2:], "  ")
			if at < 0 {
				t.Fatalf("%s OPTIONS row has no description gap: %q", name, ln)
			}
			rest := ln[2+at:]
			desc := 2 + at + len(rest) - len(strings.TrimLeft(rest, " "))
			if col < 0 {
				col = desc
			} else if desc != col {
				t.Fatalf("%s OPTIONS description at col %d, want %d: %q\n%s", name, desc, col, ln, opts)
			}
		}
		if col < 0 {
			t.Fatalf("%s OPTIONS has no rows:\n%s", name, opts)
		}
	}
	subs := map[string][]string{
		"list":   {"--json", "--jsonl", "--scope KEY", "--path PATTERN", "--side new|old", "--sort path|line", "--reverse", "--base REF", "--head REF", "--compare MODE"},
		"add":    {"--path PATH", "--new N", "--old M", "--stdin", "--dry-run", "--json", "--base REF", "--head REF", "--compare MODE"},
		"remove": {"--path PATH", "--new N", "--old M", "--stdin", "--dry-run", "--json", "--base REF", "--head REF", "--compare MODE"},
		"clear":  {"--dry-run", "--json", "--base REF", "--head REF", "--compare MODE"},
		"checks": {"--json", "--jsonl", "--scope KEY", "--path PATTERN", "--sort path|line", "--reverse", "--base REF", "--head REF", "--compare MODE"},
		"prune":  {"--dry-run", "--json", "--base REF", "--head REF", "--compare MODE"},
	}
	for sub, wants := range subs {
		var o, e bytes.Buffer
		code := (&bookmarkCLI{stdout: &o, stderr: &e, dir: t.TempDir()}).run([]string{sub, "--help"})
		if code != 0 || e.Len() != 0 {
			t.Fatalf("bookmark %s --help: code=%d stderr=%q", sub, code, e.String())
		}
		doc := o.String()
		flat := strings.Join(strings.Fields(doc), " ")
		if !strings.HasPrefix(doc, "diffwalk bookmark "+sub+" — ") {
			t.Fatalf("bookmark %s --help title wrong:\n%s", sub, doc)
		}
		if !strings.Contains(doc, "\nUSAGE\n") || !strings.Contains(doc, "\nOPTIONS\n") || !strings.Contains(doc, "\nNOTES\n") {
			t.Fatalf("bookmark %s --help missing section:\n%s", sub, doc)
		}
		for _, want := range wants {
			if !strings.Contains(flat, want) {
				t.Fatalf("bookmark %s OPTIONS missing %q:\n%s", sub, want, doc)
			}
		}
		for other := range subs {
			if other == sub {
				continue
			}
			if strings.Contains(flat, "diffwalk bookmark "+other+" ") || strings.Contains(flat, "diffwalk bookmark "+other+" [") || strings.Contains(flat, "diffwalk bookmark "+other+" (") {
				t.Fatalf("bookmark %s help leaked %s synopsis:\n%s", sub, other, doc)
			}
		}
		optSec := doc[strings.Index(doc, "\nOPTIONS\n"):strings.Index(doc, "\nNOTES\n")]
		optFlat := strings.Join(strings.Fields(optSec), " ")
		if sub == "clear" || sub == "prune" {
			if strings.Contains(optFlat, "--stdin") || strings.Contains(optFlat, "--side") || strings.Contains(optFlat, "--sort") || strings.Contains(optFlat, "--scope") {
				t.Fatalf("bookmark %s OPTIONS leaked list/add options:\n%s", sub, doc)
			}
		}
		if sub == "list" || sub == "checks" {
			if strings.Contains(optFlat, "--stdin") || strings.Contains(optFlat, "--new N") {
				t.Fatalf("bookmark %s OPTIONS leaked add options:\n%s", sub, doc)
			}
		}
		if (sub == "add" || sub == "remove") && strings.Contains(optFlat, "--sort") {
			t.Fatalf("bookmark %s OPTIONS leaked --sort:\n%s", sub, doc)
		}
		for _, ln := range strings.Split(doc, "\n") {
			if vwUsage(ln) > 100 {
				t.Fatalf("bookmark %s line overflows 100 cols: %q", sub, ln)
			}
		}
		// The same document is reachable through diffwalk help bookmark <sub>.
		var hout, herr bytes.Buffer
		if code := (&helpCLI{stdout: &hout, stderr: &herr}).run([]string{"bookmark", sub}); code != 0 || herr.Len() != 0 || hout.String() != doc {
			t.Fatalf("help bookmark %s differs from bookmark %s --help (code=%d)", sub, sub, code)
		}
	}
}

// TestBookmarkHelpHonorsColumns guards that the group and subcommand help wrap
// to COLUMNS and stay within it.
func TestBookmarkHelpHonorsColumns(t *testing.T) {
	for _, cols := range []string{"60", "80", "120"} {
		t.Setenv("COLUMNS", cols)
		limit := 0
		fmt.Sscanf(cols, "%d", &limit)
		for _, args := range [][]string{{"--help"}, {"list", "--help"}, {"add", "--help"}, {"remove", "--help"}, {"checks", "--help"}, {"clear", "--help"}, {"prune", "--help"}} {
			var o, e bytes.Buffer
			if code := (&bookmarkCLI{stdout: &o, stderr: &e, dir: t.TempDir()}).run(args); code != 0 || e.Len() != 0 {
				t.Fatalf("COLUMNS=%s bookmark %v: code=%d stderr=%q", cols, args, code, e.String())
			}
			for _, ln := range strings.Split(strings.TrimRight(o.String(), "\n"), "\n") {
				if vwUsage(ln) > limit {
					t.Fatalf("COLUMNS=%s bookmark %v line (%d) overflows: %q", cols, args, vwUsage(ln), ln)
				}
			}
		}
	}
}
