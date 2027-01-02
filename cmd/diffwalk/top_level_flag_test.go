package main

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/git"
)

func TestParseTopLevelFlagsUnknownOption(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want []string
	}{
		{[]string{"-V"}, []string{"unknown option: -V", "-v or --version"}},
		{[]string{"-version"}, []string{"unknown option: -version", "--version"}},
		{[]string{"--versoin"}, []string{"unknown option: --versoin", "--version"}},
		{[]string{"--debg-diff"}, []string{"unknown option: --debg-diff", "--debug-diff"}},
		{[]string{"--json"}, []string{"--json requires --debug-diff"}},
	} {
		pos, cmp, err := parseCompareFlag(tc.args)
		if err == nil {
			t.Fatalf("%v: expected error, got positionals=%v compare=%q", tc.args, pos, cmp)
		}
		msg := err.Error()
		for _, w := range tc.want {
			if !strings.Contains(msg, w) {
				t.Fatalf("%v: error %q missing %q", tc.args, msg, w)
			}
		}
		if strings.Contains(msg, "usage: git") || strings.Contains(msg, "git diff") {
			t.Fatalf("%v: error leaked git usage: %q", tc.args, msg)
		}
	}
	if _, _, err := parseCompareFlag([]string{"-V"}); err == nil || !strings.Contains(err.Error(), "Run \"diffwalk --help\" for usage.") {
		t.Fatalf("-V error missing help hint: %v", err)
	}
}

func TestParseTopLevelFlagsDashDashAndCompare(t *testing.T) {
	pos, cmp, err := parseCompareFlag([]string{"--", "-weird-ref", "head"})
	if err != nil || cmp != "" || len(pos) != 2 || pos[0] != "-weird-ref" || pos[1] != "head" {
		t.Fatalf("-- handling: pos=%v cmp=%q err=%v", pos, cmp, err)
	}
	pos, cmp, err = parseCompareFlag([]string{"--compare", "three-dot", "main", "feat"})
	if err != nil || cmp != "three-dot" || len(pos) != 2 || pos[0] != "main" || pos[1] != "feat" {
		t.Fatalf("--compare handling: pos=%v cmp=%q err=%v", pos, cmp, err)
	}
	pos, cmp, err = parseCompareFlag([]string{"--compare=two-dot", "main"})
	if err != nil || cmp != "two-dot" || len(pos) != 1 || pos[0] != "main" {
		t.Fatalf("--compare= handling: pos=%v cmp=%q err=%v", pos, cmp, err)
	}
	// Known top-level flags are ignored by the parser (handled earlier).
	pos, cmp, err = parseCompareFlag([]string{"--debug-diff", "main"})
	if err != nil || cmp != "" || len(pos) != 1 || pos[0] != "main" {
		t.Fatalf("known flag handling: pos=%v cmp=%q err=%v", pos, cmp, err)
	}
}

// TestDebugDiffUnknownOptionExitCodeAndOutsideRepo guards that the debug-diff
// branch rejects unknown options with exit 2 both inside and outside a repo,
// and that --json after -- stays a positional.
func TestDebugDiffUnknownOptionExitCodeAndOutsideRepo(t *testing.T) {
	dir := newDebugRepo(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	code, out, errs := runDebugIn(dir, "--versoin")
	if code != 2 || !strings.Contains(errs, "unknown option: --versoin") || !strings.Contains(errs, "--version") {
		t.Fatalf("inside repo: code=%d out=%q errs=%q", code, out, errs)
	}
	// Outside a git repo the same option is still rejected (before discovery).
	outside := t.TempDir()
	var ob, eb bytes.Buffer
	code = runDebugDiff([]string{"--versoin"}, &ob, &eb,
		func() (string, error) { return outside, nil },
		func() (*git.Repository, error) { return nil, os.ErrNotExist },
	)
	if code != 2 || !strings.Contains(eb.String(), "unknown option: --versoin") {
		t.Fatalf("outside repo: code=%d out=%q errs=%q", code, ob.String(), eb.String())
	}
	// -- ends options: a ref named like an option is a positional, and --json
	// after -- is not treated as the JSON output flag.
	code, out, errs = runDebugIn(dir, "--", "--json")
	if strings.Contains(out, "{\"repoRoot\"") {
		t.Fatalf("--json after -- must not enable JSON output: %q", out)
	}
	_ = errs
}

// TestParseTopLevelDashDashBeforeKnownFlags stays at the parser level: after
// -- every argument is positional, including known option names.
func TestParseTopLevelDashDashBeforeKnownFlags(t *testing.T) {
	pos, _, err := parseCompareFlag([]string{"--", "-h", "--debug-diff", "--version"})
	if err != nil || len(pos) != 3 || pos[0] != "-h" || pos[1] != "--debug-diff" || pos[2] != "--version" {
		t.Fatalf("pos=%v err=%v", pos, err)
	}
	if _, _, err := parseCompareFlag([]string{"--compare=", "main"}); err == nil {
		t.Fatal("empty --compare= should be a usage error")
	}
}
