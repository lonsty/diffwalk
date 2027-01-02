package main

import (
	"os"
	"strings"
	"testing"
)

// TestSubcommandHelpFlag: every comment/ignore/mark/config/stats subcommand
// accepts -h/--help anywhere and prints its group usage with exit 0, without
// touching a repository, store or config file.
func TestSubcommandHelpFlag(t *testing.T) {
	nonRepo := t.TempDir()
	home := t.TempDir()
	cfg := t.TempDir()
	t.Setenv("DIFFWALK_HOME", home)
	t.Setenv("XDG_CONFIG_HOME", cfg)
	t.Setenv("HOME", t.TempDir())

	commentSubs := []string{"list", "export", "sessions", "send", "scopes", "summary", "review", "show", "reply", "edit", "add", "move", "resolve", "reopen", "delete"}
	ignoreSubs := []string{"check", "rules", "path", "init"}
	markSubs := []string{"list", "add", "remove", "clear", "prune"}
	bookmarkSubs := []string{"list", "add", "remove", "clear", "checks", "prune"}
	configSubs := []string{"path", "show", "init", "set", "unset"}

	for _, flag := range []string{"-h", "--help"} {
		for _, sub := range commentSubs {
			var out, errb strings.Builder
			code := (&commentCLI{stdout: &out, stderr: &errb, dir: nonRepo}).run([]string{sub, flag})
			if code != 0 || errb.Len() != 0 || !strings.HasPrefix(out.String(), "usage:\n") || !strings.Contains(out.String(), "diffwalk comment") {
				t.Fatalf("comment %s %s: code=%d stderr=%q out=%.80q", sub, flag, code, errb.String(), out.String())
			}
		}
		for _, sub := range ignoreSubs {
			var out, errb strings.Builder
			code := (&ignoreCLI{stdout: &out, stderr: &errb, dir: nonRepo}).run([]string{sub, flag})
			if code != 0 || errb.Len() != 0 || !strings.Contains(out.String(), "diffwalk ignore") {
				t.Fatalf("ignore %s %s: code=%d stderr=%q out=%.80q", sub, flag, code, errb.String(), out.String())
			}
		}
		for _, sub := range markSubs {
			var out, errb strings.Builder
			code := (&markCLI{stdout: &out, stderr: &errb, dir: nonRepo}).run([]string{sub, flag})
			if code != 0 || errb.Len() != 0 || !strings.Contains(out.String(), "diffwalk mark") {
				t.Fatalf("mark %s %s: code=%d stderr=%q out=%.80q", sub, flag, code, errb.String(), out.String())
			}
		}
		for _, sub := range bookmarkSubs {
			var out, errb strings.Builder
			code := (&bookmarkCLI{stdout: &out, stderr: &errb, dir: nonRepo}).run([]string{sub, flag})
			if code != 0 || errb.Len() != 0 || !strings.Contains(out.String(), "diffwalk bookmark") {
				t.Fatalf("bookmark %s %s: code=%d stderr=%q out=%.80q", sub, flag, code, errb.String(), out.String())
			}
		}
		for _, sub := range configSubs {
			var out, errb strings.Builder
			code := (&configCLI{stdout: &out, stderr: &errb}).run([]string{sub, flag})
			if code != 0 || errb.Len() != 0 || !strings.Contains(out.String(), "diffwalk config") {
				t.Fatalf("config %s %s: code=%d stderr=%q out=%.80q", sub, flag, code, errb.String(), out.String())
			}
		}
		var out, errb strings.Builder
		code := (&statsCLI{stdout: &out, stderr: &errb, dir: nonRepo}).run([]string{flag})
		if code != 0 || errb.Len() != 0 || !strings.Contains(out.String(), "diffwalk stats") {
			t.Fatalf("stats %s: code=%d stderr=%q out=%.80q", flag, code, errb.String(), out.String())
		}
	}
	// No help run wrote anything to DIFFWALK_HOME or XDG_CONFIG_HOME.
	for _, dir := range []string{home, cfg} {
		if entries, _ := os.ReadDir(dir); len(entries) != 0 {
			t.Fatalf("help wrote into %s: %v", dir, entries)
		}
	}
}

// TestSubcommandHelpPosition: --help works after positional arguments and
// alongside other flags; unknown flags still exit 2.
func TestSubcommandHelpPosition(t *testing.T) {
	nonRepo := t.TempDir()
	var out, errb strings.Builder
	c := &commentCLI{stdout: &out, stderr: &errb, dir: nonRepo}
	if code := c.run([]string{"show", "abc12345", "--json", "--help"}); code != 0 || !strings.Contains(out.String(), "diffwalk comment show") {
		t.Fatalf("show id --help: code=%d out=%.80q", code, out.String())
	}
	out.Reset()
	errb.Reset()
	if code := c.run([]string{"list", "--bogus"}); code != 2 || !strings.Contains(errb.String(), "unknown flag") {
		t.Fatalf("list --bogus: code=%d stderr=%q", code, errb.String())
	}
	// Help wins next to a value flag missing its value, an unknown flag, or
	// any other option, for every group.
	for _, tc := range []struct {
		args []string
		run  func(stdout, stderr *strings.Builder, args []string) int
		want string
	}{
		{[]string{"list", "--path", "--help"}, func(o, e *strings.Builder, a []string) int {
			return (&commentCLI{stdout: o, stderr: e, dir: nonRepo}).run(a)
		}, "diffwalk comment"},
		{[]string{"list", "--author", "-h"}, func(o, e *strings.Builder, a []string) int {
			return (&commentCLI{stdout: o, stderr: e, dir: nonRepo}).run(a)
		}, "diffwalk comment"},
		{[]string{"list", "--bogus", "--help"}, func(o, e *strings.Builder, a []string) int {
			return (&commentCLI{stdout: o, stderr: e, dir: nonRepo}).run(a)
		}, "diffwalk comment"},
		{[]string{"add", "--path", "--help"}, func(o, e *strings.Builder, a []string) int {
			return (&commentCLI{stdout: o, stderr: e, dir: nonRepo}).run(a)
		}, "diffwalk comment add"},
		{[]string{"rules", "--source", "--help"}, func(o, e *strings.Builder, a []string) int {
			return (&ignoreCLI{stdout: o, stderr: e, dir: nonRepo}).run(a)
		}, "diffwalk ignore"},
		{[]string{"list", "--sort", "--help"}, func(o, e *strings.Builder, a []string) int {
			return (&markCLI{stdout: o, stderr: e, dir: nonRepo}).run(a)
		}, "diffwalk mark"},
		{[]string{"add", "--path", "--help"}, func(o, e *strings.Builder, a []string) int {
			return (&markCLI{stdout: o, stderr: e, dir: nonRepo}).run(a)
		}, "diffwalk mark add"},
	} {
		var o, e strings.Builder
		if code := tc.run(&o, &e, tc.args); code != 0 || e.Len() != 0 || !strings.Contains(o.String(), tc.want) {
			t.Fatalf("%v: code=%d stderr=%q out=%.80q", tc.args, code, e.String(), o.String())
		}
	}
	// After "--", --help is a positional argument, not a help request.
	var po, pe strings.Builder
	if code := (&commentCLI{stdout: &po, stderr: &pe, dir: nonRepo}).run([]string{"list", "--", "--help"}); code != 2 {
		t.Fatalf("comment list -- --help: code=%d stderr=%q", code, pe.String())
	}
}

// TestSubcommandHelpTextMatchesGroup: subcommand help prints the full group
// usage (the same text `<group> --help` prints).
func TestSubcommandHelpTextMatchesGroup(t *testing.T) {
	var want, got, errb strings.Builder
	if code := (&commentCLI{stdout: &want, stderr: &errb}).run([]string{"--help"}); code != 0 {
		t.Fatalf("comment --help: code=%d", code)
	}
	_ = (&commentCLI{stdout: &got, stderr: &errb}).run([]string{"summary", "--help"})
	if got.String() != want.String() {
		t.Fatalf("comment summary --help text differs from group usage")
	}
}
