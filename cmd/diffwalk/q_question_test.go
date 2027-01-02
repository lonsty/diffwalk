package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestHelpQuestionTopic(t *testing.T) {
	t.Setenv("COLUMNS", "100")
	code, out, errs := runHelp(t, "?")
	if code != 0 || errs != "" || !strings.HasPrefix(out, "diffwalk — review a change set file by file in the terminal") {
		t.Fatalf("help ?: code=%d errs=%q out=%.80q", code, errs, out)
	}
	if code, out, errs := runHelp(t, "--", "?"); code != 0 || errs != "" || !strings.HasPrefix(out, "diffwalk —") {
		t.Fatalf("help -- ?: code=%d errs=%q out=%.80q", code, errs, out)
	}
	if code, _, errs := runHelp(t, "?", "extra"); code != 2 || !strings.Contains(errs, "unexpected argument") {
		t.Fatalf("help ? extra: code=%d errs=%q", code, errs)
	}
	if code, out, errs := runHelp(t, "-?"); code != 0 || errs != "" || !strings.Contains(out, "diffwalk help [COMMAND...]") {
		t.Fatalf("help -?: code=%d errs=%q out=%.60q", code, errs, out)
	}
	// The help usage documents the ? entry, and unknown-topic errors list it.
	if _, out, _ := runHelp(t, "-h"); !strings.Contains(out, "\"diffwalk ?\" / \"diffwalk -?\"") {
		t.Fatalf("help -h missing ? note: %q", out)
	}
	if code, _, errs := runHelp(t, "nosuch"); code != 2 || !strings.Contains(errs, "version, help, ?") {
		t.Fatalf("unknown topic try list missing ?: code=%d errs=%q", code, errs)
	}
}

// TestQuestionMarkHelpBinary guards `diffwalk ?`, `diffwalk -?` and the
// help-usage text against the built binary: both print the top-level help and
// exit 0, while an unknown subcommand still exits 2.
func TestQuestionMarkHelpBinary(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "diffwalk")
	build := exec.Command("go", "build", "-o", bin, ".")
	build.Dir = "."
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	env := append(os.Environ(), "NO_COLOR=1", "COLUMNS=100")
	for _, args := range [][]string{{"?"}, {"-?"}, {"help", "?"}} {
		cmd := exec.Command(bin, args...)
		cmd.Env = env
		var out, errb bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &errb
		if err := cmd.Run(); err != nil {
			t.Fatalf("%v: %v errs=%q", args, err, errb.String())
		}
		if !strings.HasPrefix(out.String(), "diffwalk — review a change set file by file in the terminal") {
			t.Fatalf("%v: stdout %.80q", args, out.String())
		}
		if errb.Len() != 0 {
			t.Fatalf("%v: stderr %q", args, errb.String())
		}
	}
	cmd := exec.Command(bin, "zzzzzz")
	cmd.Env = env
	if err := cmd.Run(); err == nil {
		t.Fatal("unknown subcommand should fail")
	} else if ee, ok := err.(*exec.ExitError); !ok || ee.ExitCode() != 2 {
		t.Fatalf("unknown subcommand exit = %v", err)
	}
}
