package main

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// TestDoctorHelpStructuredLayout guards doctor --help uses the structured
// layout: title, USAGE, OPTIONS, the ordered CHECKS table and NOTES prose.
func TestDoctorHelpStructuredLayout(t *testing.T) {
	t.Setenv("COLUMNS", "100")
	var out, errb bytes.Buffer
	if code := (&doctorCLI{stdout: &out, stderr: &errb, dir: t.TempDir()}).run([]string{"--help"}); code != 0 || errb.Len() != 0 {
		t.Fatalf("doctor --help: code=%d stderr=%q", code, errb.String())
	}
	got := out.String()
	if !strings.HasPrefix(got, "diffwalk doctor — check the runtime environment (read-only)\n\nUSAGE\n") {
		t.Fatalf("doctor --help header wrong:\n%s", got[:min(200, len(got))])
	}
	for _, sec := range []string{"\nOPTIONS\n", "\nCHECKS\n", "\nNOTES\n"} {
		if !strings.Contains(got, sec) {
			t.Fatalf("doctor --help missing %s:\n%s", sec, got)
		}
	}
	optStart := strings.Index(got, "\nOPTIONS\n")
	chkStart := strings.Index(got, "\nCHECKS\n")
	noteStart := strings.Index(got, "\nNOTES\n")
	if !(optStart >= 0 && chkStart > optStart && noteStart > chkStart) {
		t.Fatalf("doctor --help section order wrong")
	}
	optsFlat := strings.Join(strings.Fields(got[optStart:chkStart]), " ")
	for _, want := range []string{"--json", "--jsonl"} {
		if !strings.Contains(optsFlat, want) {
			t.Fatalf("OPTIONS missing %q", want)
		}
	}
	checksFlat := strings.Join(strings.Fields(got[chkStart:noteStart]), " ")
	order := []string{"version", "git", "delta", "repo", "ignore", "store", "bookmarks", "claude", "env", "config", "history"}
	pos := 0
	for _, name := range order {
		at := strings.Index(checksFlat[pos:], name+" ")
		if at < 0 {
			t.Fatalf("CHECKS missing or out of order %q:\n%s", name, checksFlat)
		}
		pos += at
	}
	notesFlat := strings.Join(strings.Fields(got[noteStart:]), " ")
	for _, want := range []string{"read-only", "Exit code 0", `"<name> <status> <detail>"`, "never creates the database"} {
		if !strings.Contains(notesFlat, want) {
			t.Fatalf("NOTES missing %q:\n%s", want, notesFlat)
		}
	}
	// help doctor matches doctor --help.
	var hout, herr bytes.Buffer
	if code := (&helpCLI{stdout: &hout, stderr: &herr}).run([]string{"doctor"}); code != 0 || herr.Len() != 0 || hout.String() != got {
		t.Fatalf("help doctor differs from doctor --help (code=%d)", code)
	}
}

// TestDoctorHelpHonorsColumns guards doctor --help wraps at the COLUMNS in
// effect at print time.
func TestDoctorHelpHonorsColumns(t *testing.T) {
	for _, w := range []string{"60", "80", "120"} {
		t.Setenv("COLUMNS", w)
		var out, errb bytes.Buffer
		if code := (&doctorCLI{stdout: &out, stderr: &errb, dir: t.TempDir()}).run([]string{"--help"}); code != 0 || errb.Len() != 0 {
			t.Fatalf("doctor --help COLUMNS=%s: code=%d stderr=%q", w, code, errb.String())
		}
		limit := 0
		fmt.Sscanf(w, "%d", &limit)
		for _, ln := range strings.Split(out.String(), "\n") {
			if vwUsage(ln) > limit {
				t.Fatalf("COLUMNS=%s line overflows (%d): %q", w, vwUsage(ln), ln)
			}
		}
		if !strings.Contains(out.String(), "\nCHECKS\n") {
			t.Fatalf("COLUMNS=%s missing CHECKS", w)
		}
	}
}

// TestTableRowContinuationAligned guards a wrapped COMMANDS/CHECKS table row
// indents its continuation under the description column (not column 2).
func TestTableRowContinuationAligned(t *testing.T) {
	t.Setenv("COLUMNS", "80")
	out := usageText(doctorDoc().render())
	descCol := -1
	for _, ln := range strings.Split(out, "\n") {
		if strings.HasPrefix(ln, "  bookmarks") {
			descCol = strings.Index(ln, "the current repository")
			break
		}
	}
	if descCol <= 2 {
		t.Fatalf("bookmarks row not found/wrapped unexpectedly:\n%s", out)
	}
	found := false
	for _, ln := range strings.Split(out, "\n") {
		if strings.TrimSpace(ln) == "database)" {
			if strings.Count(ln[:len(ln)-len(strings.TrimLeft(ln, " "))], " ") != descCol {
				t.Fatalf("continuation indent = %d, want %d: %q", len(ln)-len(strings.TrimLeft(ln, " ")), descCol, ln)
			}
			found = true
		}
	}
	if !found {
		t.Fatalf("wrapped continuation row missing:\n%s", out)
	}
}

func TestUsageCommandKeyTight(t *testing.T) {
	for _, bad := range []string{"-", "--", "x-", "OK", ""} {
		if isUsageCommandKey(bad) {
			t.Fatalf("isUsageCommandKey(%q) = true, want false", bad)
		}
	}
	for _, good := range []string{"comment", "by-dir", "(none)"} {
		if !isUsageCommandKey(good) {
			t.Fatalf("isUsageCommandKey(%q) = false, want true", good)
		}
	}
	// A prose row whose first word is upper case (an env-style key without
	// a valid shape) is not a definition row.
	if col := usageDefDescCol("  ok    something", 80); col == 0 {
		t.Fatalf("command-key row should be a definition row")
	}
	if col := usageDefDescCol("  x-    something", 80); col != 0 {
		t.Fatalf("dash-ending prose row treated as definition col=%d", col)
	}
}
