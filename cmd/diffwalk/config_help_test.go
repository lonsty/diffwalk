package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"testing"
)

// TestConfigHelpStructured guards the config group and each subcommand use the
// structured layout and that subcommand help only describes its own command.
func TestConfigHelpStructured(t *testing.T) {
	t.Setenv("COLUMNS", "100")
	var out, errb bytes.Buffer
	if code := (&configCLI{stdout: &out, stderr: &errb}).run([]string{"--help"}); code != 0 || errb.Len() != 0 {
		t.Fatalf("config --help: code=%d stderr=%q", code, errb.String())
	}
	got := out.String()
	if !strings.HasPrefix(got, "diffwalk config — show, init, set or unset settings\n\nUSAGE\n") {
		t.Fatalf("config --help header wrong:\n%s", got[:min(200, len(got))])
	}
	for _, sec := range []string{"\nCOMMANDS\n", "\nOPTIONS\n", "\nNOTES\n"} {
		if !strings.Contains(got, sec) {
			t.Fatalf("config --help missing %s:\n%s", sec, got)
		}
	}
	optFlat := strings.Join(strings.Fields(got[strings.Index(got, "\nOPTIONS\n"):strings.Index(got, "\nNOTES\n")]), " ")
	for _, want := range []string{"--json", "--jsonl", "--dry-run", "base REF", "compare MODE", "layout MODE", "theme NAME", "icons BOOL", "whitespace BOOL"} {
		if !strings.Contains(optFlat, want) {
			t.Fatalf("config OPTIONS missing %q", want)
		}
	}
	// Definition rows align their descriptions: every OPTIONS row in the group
	// and in set starts its description at the same column, and wrapped
	// continuations start at that column too.
	for _, name := range []string{"group", "set"} {
		var o, e bytes.Buffer
		args := []string{"--help"}
		if name == "set" {
			args = []string{"set", "--help"}
		}
		(&configCLI{stdout: &o, stderr: &e}).run(args)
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
		"path":  {"--json", "--jsonl"},
		"show":  {"--json", "--jsonl"},
		"init":  nil,
		"set":   {"--dry-run", "--json", "--jsonl"},
		"unset": {"--dry-run", "--json", "--jsonl"},
	}
	for sub, flags := range subs {
		var o, e bytes.Buffer
		if code := (&configCLI{stdout: &o, stderr: &e}).run([]string{sub, "--help"}); code != 0 || e.Len() != 0 {
			t.Fatalf("config %s --help: code=%d stderr=%q", sub, code, e.String())
		}
		doc := o.String()
		if !strings.HasPrefix(doc, "diffwalk config "+sub+" — ") || !strings.Contains(doc, "\nUSAGE\n  diffwalk config "+sub) {
			t.Fatalf("config %s help header wrong:\n%s", sub, doc)
		}
		if !strings.Contains(doc, "\nNOTES\n") {
			t.Fatalf("config %s help missing NOTES:\n%s", sub, doc)
		}
		flat := strings.Join(strings.Fields(doc), " ")
		if len(flags) > 0 && !strings.Contains(doc, "\nOPTIONS\n") {
			t.Fatalf("config %s help missing OPTIONS:\n%s", sub, doc)
		}
		for _, f := range flags {
			if !strings.Contains(flat, f) {
				t.Fatalf("config %s OPTIONS missing %q:\n%s", sub, f, doc)
			}
		}
		if sub == "show" && strings.Contains(flat, "--dry-run") {
			t.Fatalf("config show help mentions --dry-run:\n%s", doc)
		}
		for other := range subs {
			if other == sub {
				continue
			}
			if strings.Contains(flat, "diffwalk config "+other+" [") || strings.Contains(flat, "diffwalk config "+other+" —") {
				t.Fatalf("config %s help leaked %s synopsis:\n%s", sub, other, doc)
			}
		}
		for _, ln := range strings.Split(doc, "\n") {
			if vwUsage(ln) > 100 {
				t.Fatalf("config %s help line overflows 100: %q", sub, ln)
			}
		}
		// help config <sub> matches config <sub> --help.
		var ho, he bytes.Buffer
		if code := (&helpCLI{stdout: &ho, stderr: &he}).run([]string{"config", sub}); code != 0 || he.Len() != 0 || ho.String() != doc {
			t.Fatalf("help config %s differs from config %s --help (code=%d)", sub, sub, code)
		}
	}
}

func TestConfigHelpHonorsColumns(t *testing.T) {
	for _, w := range []string{"60", "80", "120"} {
		t.Setenv("COLUMNS", w)
		limit := 0
		fmt.Sscanf(w, "%d", &limit)
		for _, args := range [][]string{{"--help"}, {"path", "--help"}, {"show", "--help"}, {"init", "--help"}, {"set", "--help"}, {"unset", "--help"}} {
			var out, errb bytes.Buffer
			if code := (&configCLI{stdout: &out, stderr: &errb}).run(args); code != 0 || errb.Len() != 0 {
				t.Fatalf("config %v COLUMNS=%s: code=%d stderr=%q", args, w, code, errb.String())
			}
			for _, ln := range strings.Split(out.String(), "\n") {
				if vwUsage(ln) > limit {
					t.Fatalf("COLUMNS=%s %v line overflows (%d): %q", w, args, vwUsage(ln), ln)
				}
			}
		}
	}
}

// TestConfigHelpPositionalHelpValue guards that a bare "help" is a setting
// value, not a help request, and that a -? / --help style flag is only a help
// request before the "--" terminator.
func TestConfigHelpPositionalHelpValue(t *testing.T) {
	path := configEnv(t)
	var o, e bytes.Buffer
	cl := &configCLI{stdout: &o, stderr: &e}
	if code := cl.run([]string{"set", "base", "help"}); code != 0 || strings.Contains(o.String(), "USAGE") {
		t.Fatalf("config set base help: code=%d stdout=%q stderr=%q", code, o.String(), e.String())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("config file: %v", err)
	}
	if !strings.Contains(string(data), "base = help") {
		t.Fatalf("config file missing base = help:\n%s", data)
	}
	// A help flag after "--" is not a help request.
	o.Reset()
	if code := cl.run([]string{"set", "--", "theme", "dark"}); code != 0 || strings.Contains(o.String(), "USAGE") {
		t.Fatalf("config set -- theme dark: code=%d stdout=%q stderr=%q", code, o.String(), e.String())
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("config file: %v", err)
	}
	// A real help flag still prints the subcommand document.
	o.Reset()
	if code := cl.run([]string{"show", "--help"}); code != 0 || !strings.Contains(o.String(), "diffwalk config show") {
		t.Fatalf("config show --help: code=%d stdout=%q", code, o.String())
	}
}
