package main

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// TestIgnoreHelpStructured guards the ignore group and each subcommand use the
// structured layout and that subcommand help only describes its own command.
func TestIgnoreHelpStructured(t *testing.T) {
	t.Setenv("COLUMNS", "100")
	var out, errb bytes.Buffer
	if code := (&ignoreCLI{stdout: &out, stderr: &errb, dir: t.TempDir()}).run([]string{"--help"}); code != 0 || errb.Len() != 0 {
		t.Fatalf("ignore --help: code=%d stderr=%q", code, errb.String())
	}
	got := out.String()
	if !strings.HasPrefix(got, "diffwalk ignore — inspect low-attention ignore rules\n\nUSAGE\n") {
		t.Fatalf("ignore --help header wrong:\n%s", got[:min(200, len(got))])
	}
	for _, sec := range []string{"\nCOMMANDS\n", "\nOPTIONS\n", "\nNOTES\n"} {
		if !strings.Contains(got, sec) {
			t.Fatalf("ignore --help missing %s:\n%s", sec, got)
		}
	}
	optFlat := strings.Join(strings.Fields(got[strings.Index(got, "\nOPTIONS\n"):strings.Index(got, "\nNOTES\n")]), " ")
	for _, flag := range []string{"--json", "--jsonl", "--stdin", "--null", "--quiet", "--source default|global|repo", "--count", "--repo"} {
		if !strings.Contains(optFlat, flag) {
			t.Fatalf("ignore OPTIONS missing %q", flag)
		}
	}
	subs := map[string][]string{
		"check": {"--stdin", "--null", "--json", "--jsonl", "--quiet"},
		"rules": {"--source default|global|repo", "--count", "--json", "--jsonl"},
		"path":  {"--json", "--jsonl"},
		"init":  {"--repo"},
	}
	for sub, flags := range subs {
		var o, e bytes.Buffer
		if code := (&ignoreCLI{stdout: &o, stderr: &e, dir: t.TempDir()}).run([]string{sub, "--help"}); code != 0 || e.Len() != 0 {
			t.Fatalf("ignore %s --help: code=%d stderr=%q", sub, code, e.String())
		}
		doc := o.String()
		if !strings.HasPrefix(doc, "diffwalk ignore "+sub+" — ") || !strings.Contains(doc, "\nUSAGE\n  diffwalk ignore "+sub) {
			t.Fatalf("ignore %s help header wrong:\n%s", sub, doc)
		}
		if !strings.Contains(doc, "\nOPTIONS\n") || !strings.Contains(doc, "\nNOTES\n") {
			t.Fatalf("ignore %s help missing OPTIONS/NOTES:\n%s", sub, doc)
		}
		flat := strings.Join(strings.Fields(doc), " ")
		for _, f := range flags {
			if !strings.Contains(flat, f) {
				t.Fatalf("ignore %s OPTIONS missing %q:\n%s", sub, f, doc)
			}
		}
		// No other subcommand's synopsis leaks into this document (check the
		// flattened text so a wrap cannot split the synopsis).
		for other := range subs {
			if other == sub {
				continue
			}
			if strings.Contains(flat, "diffwalk ignore "+other+" [") || strings.Contains(flat, "diffwalk ignore "+other+" —") {
				t.Fatalf("ignore %s help leaked %s synopsis:\n%s", sub, other, doc)
			}
		}
		for _, ln := range strings.Split(doc, "\n") {
			if vwUsage(ln) > 100 {
				t.Fatalf("ignore %s help line overflows 100: %q", sub, ln)
			}
		}
		// help ignore <sub> matches ignore <sub> --help.
		var ho, he bytes.Buffer
		if code := (&helpCLI{stdout: &ho, stderr: &he}).run([]string{"ignore", sub}); code != 0 || he.Len() != 0 || ho.String() != doc {
			t.Fatalf("help ignore %s differs from ignore %s --help (code=%d)", sub, sub, code)
		}
	}
}

func TestIgnoreHelpHonorsColumns(t *testing.T) {
	for _, w := range []string{"60", "80", "120"} {
		t.Setenv("COLUMNS", w)
		limit := 0
		fmt.Sscanf(w, "%d", &limit)
		for _, args := range [][]string{{"--help"}, {"check", "--help"}, {"rules", "--help"}, {"path", "--help"}, {"init", "--help"}} {
			var out, errb bytes.Buffer
			if code := (&ignoreCLI{stdout: &out, stderr: &errb, dir: t.TempDir()}).run(args); code != 0 || errb.Len() != 0 {
				t.Fatalf("ignore %v COLUMNS=%s: code=%d stderr=%q", args, w, code, errb.String())
			}
			for _, ln := range strings.Split(out.String(), "\n") {
				if vwUsage(ln) > limit {
					t.Fatalf("COLUMNS=%s %v line overflows (%d): %q", w, args, vwUsage(ln), ln)
				}
			}
		}
	}
}
