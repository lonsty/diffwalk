package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestExportOutDashStreamsToStdout: `comment export --out -` writes the same
// text stdout would get without the "exported ..." confirmation line and
// never creates a file named "-".
func TestExportOutDashStreamsToStdout(t *testing.T) {
	r := newCLIRepo(t)
	r.seedComment(t, "note")
	code, plain, errs := r.run(t, "", "export")
	if code != 0 {
		t.Fatalf("export: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(plain, "note") {
		t.Fatalf("export text missing comment:\n%s", plain)
	}
	code, dash, errs := r.run(t, "", "export", "--out", "-")
	if code != 0 {
		t.Fatalf("export --out -: code=%d stderr=%q", code, errs)
	}
	if dash != plain {
		t.Fatalf("--out - text differs from plain export:\n got %q\nwant %q", dash, plain)
	}
	if strings.Contains(dash, "exported ") {
		t.Fatalf("--out - printed confirmation line:\n%s", dash)
	}
	// --out - with --json streams the JSON export to stdout too.
	code, js, errs := r.run(t, "", "export", "--json", "--out", "-")
	if code != 0 || !strings.HasPrefix(strings.TrimSpace(js), "{") {
		t.Fatalf("export --json --out -: code=%d stderr=%q out=%q", code, errs, js)
	}
	// --out - stays rejected with --jsonl and --diff.
	if code, _, _ := r.run(t, "", "export", "--jsonl", "--out", "-"); code != 2 {
		t.Fatalf("--jsonl --out - should exit 2, got %d", code)
	}
	if code, _, _ := r.run(t, "", "export", "--diff", "--out", "-"); code != 2 {
		t.Fatalf("--diff --out - should exit 2, got %d", code)
	}
	// No stray file named "-" was created anywhere in the test dirs.
	for _, dir := range []string{r.dir, r.home} {
		if _, err := os.Stat(filepath.Join(dir, "-")); !os.IsNotExist(err) {
			t.Fatalf("--out - created a file named - in %s", dir)
		}
	}
}

// TestReviewMarkdownOutDashStreamsToStdout: `comment review --markdown --out -`
// streams the report without the confirmation line; a real --out path still
// writes the file and prints the confirmation.
func TestReviewMarkdownOutDashStreamsToStdout(t *testing.T) {
	r := newReviewRepo(t)
	r.seedComment(t, "note")
	code, plain, errs := r.run(t, "", "review", "--markdown")
	if code != 0 {
		t.Fatalf("review --markdown: code=%d stderr=%q", code, errs)
	}
	code, dash, errs := r.run(t, "", "review", "--markdown", "--out", "-")
	if code != 0 {
		t.Fatalf("review --out -: code=%d stderr=%q", code, errs)
	}
	if dash != plain {
		t.Fatalf("--out - report differs from plain --markdown:\n got %q\nwant %q", dash, plain)
	}
	if strings.Contains(dash, "exported review to -") {
		t.Fatalf("--out - printed confirmation line:\n%s", dash)
	}
	// --out - preserves the --check exit code while streaming the report.
	code, dashCheck, _ := r.run(t, "", "review", "--markdown", "--out", "-", "--check")
	if code != 1 || !strings.Contains(dashCheck, "# Review: ") {
		t.Fatalf("review --out - --check: code=%d head=%q", code, dashCheck[:min(60, len(dashCheck))])
	}
}
