package main

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// TestMarkHelpStructured guards the mark group and each subcommand use the
// structured layout and that subcommand help only describes its own command.
func TestMarkHelpStructured(t *testing.T) {
	t.Setenv("COLUMNS", "100")
	var out, errb bytes.Buffer
	if code := (&markCLI{stdout: &out, stderr: &errb, dir: t.TempDir()}).run([]string{"--help"}); code != 0 || errb.Len() != 0 {
		t.Fatalf("mark --help: code=%d stderr=%q", code, errb.String())
	}
	got := out.String()
	if !strings.HasPrefix(got, "diffwalk mark — manage reviewed marks\n\nUSAGE\n") {
		t.Fatalf("mark --help header wrong:\n%s", got[:min(200, len(got))])
	}
	for _, sec := range []string{"\nCOMMANDS\n", "\nOPTIONS\n", "\nNOTES\n"} {
		if !strings.Contains(got, sec) {
			t.Fatalf("mark --help missing %s:\n%s", sec, got)
		}
	}
	optFlat := strings.Join(strings.Fields(got[strings.Index(got, "\nOPTIONS\n"):strings.Index(got, "\nNOTES\n")]), " ")
	for _, want := range []string{"--json", "--jsonl", "--count", "--reviewed", "--unreviewed", "--low-attention", "--path PATTERN", "--sort KEY", "--reverse", "--limit N", "--offset N", "--ignore-whitespace", "--no-ignore-whitespace", "--stale", "--scope KEY", "--all", "--stdin", "--null", "--dry-run", "--base REF", "--head REF", "--compare MODE"} {
		if !strings.Contains(optFlat, want) {
			t.Fatalf("mark OPTIONS missing %q", want)
		}
	}
	// Definition rows align their descriptions and wrapped continuations.
	for _, name := range []string{"group", "list", "add", "clear"} {
		var o, e bytes.Buffer
		args := []string{"--help"}
		if name != "group" {
			args = []string{name, "--help"}
		}
		(&markCLI{stdout: &o, stderr: &e, dir: t.TempDir()}).run(args)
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
		"list":   {"--json", "--jsonl", "--count", "--reviewed", "--unreviewed", "--low-attention", "--path PATTERN", "--sort KEY", "--reverse", "--limit N", "--offset N", "--ignore-whitespace", "--no-ignore-whitespace", "--stale", "--scope KEY", "--base REF", "--head REF", "--compare MODE"},
		"add":    {"--all", "--path PATTERN", "--stdin", "--null", "--dry-run", "--json", "--base REF", "--head REF", "--compare MODE"},
		"remove": {"--all", "--path PATTERN", "--stdin", "--null", "--dry-run", "--json", "--base REF", "--head REF", "--compare MODE"},
		"clear":  {"--dry-run", "--json", "--base REF", "--head REF", "--compare MODE"},
		"prune":  {"--dry-run", "--json", "--base REF", "--head REF", "--compare MODE"},
	}
	for sub, wants := range subs {
		var o, e bytes.Buffer
		code := (&markCLI{stdout: &o, stderr: &e, dir: t.TempDir()}).run([]string{sub, "--help"})
		if code != 0 || e.Len() != 0 {
			t.Fatalf("mark %s --help: code=%d stderr=%q", sub, code, e.String())
		}
		doc := o.String()
		flat := strings.Join(strings.Fields(doc), " ")
		if !strings.HasPrefix(doc, "diffwalk mark "+sub+" — ") {
			t.Fatalf("mark %s --help title wrong:\n%s", sub, doc)
		}
		if !strings.Contains(doc, "\nUSAGE\n") || !strings.Contains(doc, "\nOPTIONS\n") || !strings.Contains(doc, "\nNOTES\n") {
			t.Fatalf("mark %s --help missing section:\n%s", sub, doc)
		}
		for _, want := range wants {
			if !strings.Contains(flat, want) {
				t.Fatalf("mark %s OPTIONS missing %q:\n%s", sub, want, doc)
			}
		}
		for other := range subs {
			if other == sub {
				continue
			}
			if strings.Contains(flat, "diffwalk mark "+other+" ") || strings.Contains(flat, "diffwalk mark "+other+" [") {
				t.Fatalf("mark %s help leaked %s synopsis:\n%s", sub, other, doc)
			}
		}
		if sub == "clear" || sub == "prune" {
			if strings.Contains(flat, "--all") || strings.Contains(flat, "--stdin") || strings.Contains(flat, "--limit N") {
				t.Fatalf("mark %s help leaked add/list options:\n%s", sub, doc)
			}
		}
		if sub == "list" && strings.Contains(flat, "--dry-run") {
			t.Fatalf("mark list help mentions --dry-run:\n%s", doc)
		}
		if sub != "list" && strings.Contains(flat, "--limit N") {
			t.Fatalf("mark %s help leaked --limit:\n%s", sub, doc)
		}
		for _, ln := range strings.Split(doc, "\n") {
			if vwUsage(ln) > 100 {
				t.Fatalf("mark %s line overflows 100 cols: %q", sub, ln)
			}
		}
		// The same document is reachable through diffwalk help mark <sub>.
		var hout, herr bytes.Buffer
		if code := (&helpCLI{stdout: &hout, stderr: &herr}).run([]string{"mark", sub}); code != 0 || herr.Len() != 0 || hout.String() != doc {
			t.Fatalf("help mark %s differs from mark %s --help (code=%d)", sub, sub, code)
		}
	}
}

// TestMarkHelpHonorsColumns guards that the group and subcommand help wrap to
// COLUMNS and stay within it.
func TestMarkHelpHonorsColumns(t *testing.T) {
	for _, cols := range []string{"60", "80", "120"} {
		t.Setenv("COLUMNS", cols)
		limit := 0
		fmt.Sscanf(cols, "%d", &limit)
		for _, args := range [][]string{{"--help"}, {"list", "--help"}, {"add", "--help"}, {"clear", "--help"}} {
			var o, e bytes.Buffer
			if code := (&markCLI{stdout: &o, stderr: &e, dir: t.TempDir()}).run(args); code != 0 || e.Len() != 0 {
				t.Fatalf("COLUMNS=%s mark %v: code=%d stderr=%q", cols, args, code, e.String())
			}
			for _, ln := range strings.Split(strings.TrimRight(o.String(), "\n"), "\n") {
				if vwUsage(ln) > limit {
					t.Fatalf("COLUMNS=%s mark %v line (%d) overflows: %q", cols, args, vwUsage(ln), ln)
				}
			}
		}
	}
}
