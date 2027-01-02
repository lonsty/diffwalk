package main

import (
	"bytes"
	"strings"
	"testing"
)

// TestGroupHelpStructured: every command group's --help now uses the shared
// structured layout (title line, USAGE, COMMANDS for the groups with
// subcommands) and never prints the old bare "usage:" header.
func TestGroupHelpStructured(t *testing.T) {
	t.Setenv("COLUMNS", "100")
	cases := []struct {
		name string
		want []string
		run  func(out, errb *bytes.Buffer, args ...string) int
	}{
		{"comment", []string{"diffwalk comment —", "COMMANDS", "list", "export", "sessions", "send", "scopes", "summary", "review", "show", "reply", "edit", "add", "move", "resolve", "reopen", "delete", "OPTIONS", "WRITE COMMANDS"}, func(o, e *bytes.Buffer, a ...string) int {
			return (&commentCLI{stdout: o, stderr: e, dir: t.TempDir()}).run(a)
		}},
		{"mark", []string{"diffwalk mark —", "USAGE", "COMMANDS", "OPTIONS", "NOTES", "list", "add", "remove", "clear", "prune", "--dry-run"}, func(o, e *bytes.Buffer, a ...string) int {
			return (&markCLI{stdout: o, stderr: e, dir: t.TempDir()}).run(a)
		}},
		{"bookmark", []string{"diffwalk bookmark —", "USAGE", "COMMANDS", "OPTIONS", "NOTES", "list", "add", "remove", "clear", "checks", "prune", "--dry-run"}, func(o, e *bytes.Buffer, a ...string) int {
			return (&bookmarkCLI{stdout: o, stderr: e, dir: t.TempDir()}).run(a)
		}},
		{"ignore", []string{"diffwalk ignore —", "USAGE", "COMMANDS", "OPTIONS", "NOTES", "check", "rules", "path", "init", "--stdin", "--source", "--repo"}, func(o, e *bytes.Buffer, a ...string) int {
			return (&ignoreCLI{stdout: o, stderr: e, dir: t.TempDir()}).run(a)
		}},
		{"config", []string{"diffwalk config —", "USAGE", "COMMANDS", "OPTIONS", "NOTES", "path", "show", "init", "set", "unset", "--dry-run"}, func(o, e *bytes.Buffer, a ...string) int {
			return (&configCLI{stdout: o, stderr: e}).run(a)
		}},
		{"stats", []string{"diffwalk stats —", "USAGE", "OPTIONS", "NOTES", "--by-dir", "--sort KEY", "--jsonl"}, func(o, e *bytes.Buffer, a ...string) int {
			return (&statsCLI{stdout: o, stderr: e, dir: t.TempDir()}).run(a)
		}},
		{"doctor", []string{"diffwalk doctor —", "USAGE", "OPTIONS", "CHECKS", "NOTES", "--json", "--jsonl", "version", "history"}, func(o, e *bytes.Buffer, a ...string) int {
			return (&doctorCLI{stdout: o, stderr: e, dir: t.TempDir()}).run(a)
		}},
		{"completion", []string{"diffwalk completion —", "USAGE", "COMMANDS", "bash", "zsh", "fish"}, func(o, e *bytes.Buffer, a ...string) int {
			return (&completionCLI{stdout: o, stderr: e}).run(a)
		}},
	}
	for _, tc := range cases {
		var out, errb bytes.Buffer
		code := tc.run(&out, &errb, "--help")
		if code != 0 || errb.Len() != 0 {
			t.Fatalf("%s --help: code=%d stderr=%q", tc.name, code, errb.String())
		}
		got := out.String()
		if strings.HasPrefix(got, "usage:\n") {
			t.Fatalf("%s --help still uses the bare usage: header", tc.name)
		}
		for _, w := range tc.want {
			if !strings.Contains(got, w) {
				t.Fatalf("%s --help missing %q:\n%s", tc.name, w, got)
			}
		}
		for _, ln := range strings.Split(got, "\n") {
			if vwUsage(ln) > 100 {
				t.Fatalf("%s --help line overflows 100 cols: %q", tc.name, ln)
			}
		}
	}
}

// TestCommentSubcommandHelpIsScoped: each comment subcommand --help prints
// only its own document (USAGE + OPTIONS + NOTES) and never another
// subcommand's synopsis.
func TestCommentSubcommandHelpIsScoped(t *testing.T) {
	t.Setenv("COLUMNS", "100")
	subs := []string{"list", "export", "summary", "scopes", "review", "show", "reply", "edit", "add", "move", "resolve", "reopen", "delete", "sessions", "send"}
	for _, sub := range subs {
		var out, errb bytes.Buffer
		code := (&commentCLI{stdout: &out, stderr: &errb, dir: t.TempDir()}).run([]string{sub, "--help"})
		if code != 0 || errb.Len() != 0 {
			t.Fatalf("comment %s --help: code=%d stderr=%q", sub, code, errb.String())
		}
		got := out.String()
		if !strings.Contains(got, "USAGE\n  diffwalk comment "+sub) {
			t.Fatalf("comment %s --help missing its usage block:\n%s", sub, got)
		}
		if !strings.Contains(got, "OPTIONS") {
			t.Fatalf("comment %s --help missing OPTIONS:\n%s", sub, got)
		}
		if strings.Contains(got, "diffwalk comment —") {
			t.Fatalf("comment %s --help printed the group overview", sub)
		}
		for _, other := range subs {
			if other == sub {
				continue
			}
			if strings.Contains(got, "\n  diffwalk comment "+other+" ") || strings.Contains(got, "\n  diffwalk comment "+other+" [") {
				t.Fatalf("comment %s --help leaked %s synopsis:\n%s", sub, other, got)
			}
		}
		for _, ln := range strings.Split(got, "\n") {
			if vwUsage(ln) > 100 {
				t.Fatalf("comment %s --help line overflows 100 cols: %q", sub, ln)
			}
		}
		// The same document is reachable through diffwalk help comment <sub>.
		var hout, herr bytes.Buffer
		if code := (&helpCLI{stdout: &hout, stderr: &herr}).run([]string{"comment", sub}); code != 0 || herr.Len() != 0 || hout.String() != got {
			t.Fatalf("help comment %s differs from comment %s --help (code=%d)", sub, sub, code)
		}
	}
}

// TestLegacyGroupSubcommandHelpIsScoped: the non-comment groups also answer
// "<group> <sub> --help" with a document scoped to that subcommand (its own
// USAGE forms and a NOTES section pointing at the group overview), not the
// whole group usage.
func TestLegacyGroupSubcommandHelpIsScoped(t *testing.T) {
	t.Setenv("COLUMNS", "100")
	groups := map[string][]string{
		"mark":       {"list", "add", "remove", "clear", "prune"},
		"bookmark":   {"list", "add", "remove", "clear", "checks", "prune"},
		"ignore":     {"check", "rules", "path", "init"},
		"config":     {"path", "show", "init", "set", "unset"},
		"completion": {"bash", "zsh", "fish"},
	}
	docs := map[string]func(string) usageDoc{
		"mark": markSubDoc, "bookmark": bookmarkSubDoc, "ignore": ignoreSubDoc,
		"config": configSubDoc, "completion": completionSubDoc,
	}
	for group, subs := range groups {
		for _, sub := range subs {
			got := usageDocText(docs[group](sub))
			if !strings.Contains(got, "diffwalk "+group+" "+sub) {
				t.Fatalf("%s %s doc missing its usage:\n%s", group, sub, got)
			}
			if !strings.Contains(got, "NOTES") {
				t.Fatalf("%s %s doc missing NOTES:\n%s", group, sub, got)
			}
			if !strings.Contains(got, "diffwalk "+group+" --help") {
				t.Fatalf("%s %s doc missing pointer to the group overview:\n%s", group, sub, got)
			}
			for _, other := range subs {
				if other == sub || group == "completion" {
					// The completion docs show one usage example per shell.
					continue
				}
				if strings.Contains(got, "diffwalk "+group+" "+other+" ") {
					t.Fatalf("%s %s doc leaked %s form:\n%s", group, sub, other, got)
				}
			}
			for _, ln := range strings.Split(got, "\n") {
				if vwUsage(ln) > 100 {
					t.Fatalf("%s %s line overflows 100 cols: %q", group, sub, ln)
				}
			}
		}
	}
}
