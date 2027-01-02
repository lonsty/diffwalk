package main

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// TestStatsHelpStructuredLayout guards stats --help uses the shared structured
// layout: title, USAGE, an aligned OPTIONS table with every flag, and NOTES
// holding only behaviour prose.
func TestStatsHelpStructuredLayout(t *testing.T) {
	t.Setenv("COLUMNS", "100")
	var out, errb bytes.Buffer
	if code := (&statsCLI{stdout: &out, stderr: &errb, dir: t.TempDir()}).run([]string{"--help"}); code != 0 || errb.Len() != 0 {
		t.Fatalf("stats --help: code=%d stderr=%q", code, errb.String())
	}
	got := out.String()
	if !strings.HasPrefix(got, "diffwalk stats — read-only size summary of the change set\n\nUSAGE\n") {
		t.Fatalf("stats --help header wrong:\n%s", got[:min(200, len(got))])
	}
	if !strings.Contains(got, "\nOPTIONS\n") || !strings.Contains(got, "\nNOTES\n") {
		t.Fatalf("stats --help missing OPTIONS/NOTES sections:\n%s", got)
	}
	optsStart := strings.Index(got, "\nOPTIONS\n")
	notesStart := strings.Index(got, "\nNOTES\n")
	if optsStart < 0 || notesStart < 0 || notesStart <= optsStart {
		t.Fatalf("stats --help section order wrong")
	}
	options := got[optsStart:notesStart]
	optionsFlat := strings.Join(strings.Fields(options), " ")
	for _, flag := range []string{
		"--by-dir", "--by-status", "--by-file", "--depth N", "--path PATTERN",
		"--sort KEY", "--reverse", "--limit N", "--offset N", "--json", "--jsonl",
		"--base REF", "--head REF", "--compare MODE", "--ignore-whitespace", "--no-ignore-whitespace",
	} {
		if !strings.Contains(optionsFlat, flag) {
			t.Fatalf("OPTIONS missing %q:\n%s", flag, options)
		}
	}
	notes := got[notesStart:]
	if strings.Contains(notes, "  --by-dir") || strings.Contains(notes, "  --json") {
		t.Fatalf("NOTES still contains indented option rows:\n%s", notes)
	}
	notesFlat := strings.Join(strings.Fields(notes), " ")
	for _, want := range []string{"read-only", "no files", "zero added/deleted lines"} {
		if !strings.Contains(notesFlat, want) {
			t.Fatalf("NOTES missing %q:\n%s", want, notes)
		}
	}
	for _, ln := range strings.Split(got, "\n") {
		if vwUsage(ln) > 100 {
			t.Fatalf("stats --help line overflows 100 cols: %q", ln)
		}
	}
	// diffwalk help stats matches stats --help.
	var hout, herr bytes.Buffer
	if code := (&helpCLI{stdout: &hout, stderr: &herr}).run([]string{"stats"}); code != 0 || herr.Len() != 0 || hout.String() != got {
		t.Fatalf("help stats differs from stats --help (code=%d)", code)
	}
}

// TestStatsHelpHonorsColumns guards stats --help wraps at the COLUMNS set at
// print time (not at package init).
func TestStatsHelpHonorsColumns(t *testing.T) {
	for _, w := range []string{"60", "80", "120"} {
		t.Setenv("COLUMNS", w)
		var out, errb bytes.Buffer
		if code := (&statsCLI{stdout: &out, stderr: &errb, dir: t.TempDir()}).run([]string{"--help"}); code != 0 || errb.Len() != 0 {
			t.Fatalf("stats --help COLUMNS=%s: code=%d stderr=%q", w, code, errb.String())
		}
		limit := 0
		fmt.Sscanf(w, "%d", &limit)
		for _, ln := range strings.Split(out.String(), "\n") {
			if vwUsage(ln) > limit {
				t.Fatalf("COLUMNS=%s line overflows (%d): %q", w, vwUsage(ln), ln)
			}
		}
		if !strings.Contains(out.String(), "\nOPTIONS\n") {
			t.Fatalf("COLUMNS=%s missing OPTIONS", w)
		}
	}
}
