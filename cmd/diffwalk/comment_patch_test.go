package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/comment"
)

func TestCommentExportIncludePatchMarkdown(t *testing.T) {
	r := newReviewRepo(t) // a.txt: one -> one, TWO (new line 2); b.txt; pkg/x_test.go
	id := r.seedComment(t, "check this line")
	if code, _, errs := r.run(t, "", "reply", id, "--as", "Claude", "--message", "fixed"); code != 0 {
		t.Fatalf("reply: code=%d stderr=%q", code, errs)
	}
	// Default export is unchanged: no diff fence, no patch.
	code, plain, errs := r.run(t, "", "export")
	if code != 0 || strings.Contains(plain, "```diff") || strings.Contains(plain, "patch") {
		t.Fatalf("default export changed: code=%d stderr=%q\n%s", code, errs, plain)
	}
	// With --include-patch: the thread gets a ```diff block with its hunk.
	code, out, errs := r.run(t, "", "export", "--include-patch")
	if code != 0 {
		t.Fatalf("export --include-patch: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(out, "```diff\n") || !strings.Contains(out, "@@ ") || !strings.Contains(out, "+TWO") {
		t.Fatalf("missing patch hunk:\n%s", out)
	}
	if !strings.Contains(out, "fixed") || !strings.Contains(out, "check this line") {
		t.Fatalf("comment body missing:\n%s", out)
	}
	// The patch block renders after the thread messages.
	if strings.Index(out, "fixed") > strings.Index(out, "```diff") {
		t.Fatalf("patch block rendered before messages:\n%s", out)
	}
	// Default output without the flag stays byte-identical across runs.
	_, plain2, _ := r.run(t, "", "export")
	if plain != plain2 {
		t.Fatalf("default export not stable")
	}
}

func TestCommentExportIncludePatchJSON(t *testing.T) {
	r := newReviewRepo(t)
	r.seedComment(t, "json patch thread")
	code, out, errs := r.run(t, "", "export", "--json--bad")
	if code != 2 || !strings.Contains(errs, "unknown flag") {
		t.Fatalf("unknown flag: code=%d stderr=%q", code, errs)
	}
	code, out, errs = r.run(t, "", "export", "--json", "--include-patch")
	if code != 0 {
		t.Fatalf("export --json --include-patch: code=%d stderr=%q", code, errs)
	}
	var res cliExportResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	if len(res.Comments) != 1 || !strings.Contains(res.Comments[0].Patch, "@@ ") || !strings.Contains(res.Comments[0].Patch, "+TWO") {
		t.Fatalf("patch field = %q", res.Comments[0].Patch)
	}
	if !strings.Contains(res.Text, "```diff") {
		t.Fatalf("text field missing patch:\n%s", res.Text)
	}
	// Without the flag the JSON has no patch field at all.
	code, out, _ = r.run(t, "", "export", "--json")
	if code != 0 || strings.Contains(out, `"patch"`) {
		t.Fatalf("default json has patch field: code=%d\n%s", code, out)
	}
}

func TestCommentExportPatchTruncationAndMissingFile(t *testing.T) {
	r := newReviewRepo(t)
	// Make a.txt a large multi-hunk diff so the excerpt is truncated.
	var big strings.Builder
	big.WriteString("one\n")
	for i := 0; i < 80; i++ {
		big.WriteString("line\n")
	}
	big.WriteString("TWO\n")
	if err := os.WriteFile(filepath.Join(r.dir, "a.txt"), []byte(big.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	r.seedComment(t, "big change")
	if code, _, errs := runMark(t, r.dir, "add", "--all"); code != 0 {
		t.Fatalf("mark add: code=%d stderr=%q", code, errs)
	}
	// The file rewrite made the comment outdated; export includes it via
	// --status outdated so the patch block is rendered.
	code, out, errs := r.run(t, "", "export", "--status", "outdated", "--include-patch")
	if code != 0 {
		t.Fatalf("export: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(out, "... (truncated)") {
		t.Fatalf("expected truncation marker:\n%s", out)
	}
	// Count diff lines inside the fence: at most patchMaxLines.
	start := strings.Index(out, "```diff\n")
	if start < 0 {
		t.Fatalf("no diff fence:\n%s", out)
	}
	rest := out[start+len("```diff\n"):]
	end := strings.Index(rest, "\n```")
	if end < 0 {
		t.Fatalf("unterminated diff fence:\n%s", out)
	}
	block := strings.Split(rest[:end], "\n")
	// 60 lines of patch + the truncation marker line.
	if len(block) != patchMaxLines+1 || !strings.HasSuffix(block[len(block)-1], "(truncated)") {
		t.Fatalf("block lines = %d: %q", len(block), block[len(block)-1])
	}
	// A comment whose file left the change list (outdated in the derived
	// scope) is exported with --status outdated; it has no diff, so no patch
	// block is rendered but the export still succeeds.
	r2 := newReviewRepo(t)
	id := r2.seedComment(t, "stale file thread")
	cmd := exec.Command("git", "checkout", "master", "--", "a.txt")
	cmd.Dir = r2.dir
	if outb, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("revert: %v\n%s", err, outb)
	}
	code, out, errs = r2.run(t, "", "export", "--status", "outdated", "--include-patch")
	if code != 0 || !strings.Contains(out, id) {
		t.Fatalf("stale export: code=%d stderr=%q\n%s", code, errs, out)
	}
	if strings.Contains(out, "```diff") {
		t.Fatalf("stale file should have no patch block:\n%s", out)
	}
}

func TestCommentExportPatchExplicitScopeAndOut(t *testing.T) {
	r := newReviewRepo(t)
	r.seedComment(t, "scope thread")
	// Derive the scope key first.
	_, listOut, _ := r.run(t, "", "list", "--json")
	var items []cliComment
	if err := json.Unmarshal([]byte(listOut), &items); err != nil || len(items) == 0 {
		t.Fatalf("list json: %v\n%s", err, listOut)
	}
	key := items[0].Scope
	// Explicit --scope cannot derive a diff: warn on stderr, no fence, exit 0.
	code, out, errs := r.run(t, "", "export", "--scope", key, "--include-patch")
	if code != 0 || !strings.Contains(errs, "diff context is unavailable") {
		t.Fatalf("scope export: code=%d stderr=%q", code, errs)
	}
	if strings.Contains(out, "```diff") {
		t.Fatalf("explicit scope should have no patch:\n%s", out)
	}
	// --out writes the patched export atomically.
	outPath := filepath.Join(t.TempDir(), "nested", "export.md")
	code, stdout, errs := r.run(t, "", "export", "--include-patch", "--out", outPath)
	if code != 0 || !strings.Contains(stdout, "exported") {
		t.Fatalf("export --out: code=%d out=%q stderr=%q", code, stdout, errs)
	}
	data, err := os.ReadFile(outPath)
	if err != nil || !strings.Contains(string(data), "```diff") {
		t.Fatalf("written export missing patch: %v\n%s", err, data)
	}
}

func TestCommentExportPatchHunkSelection(t *testing.T) {
	// Two hunks far apart: a comment on the second hunk gets only that hunk.
	r := newReviewRepo(t)
	base := filepath.Join(r.dir, "a.txt")
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@t"}, args...)...)
		cmd.Dir = r.dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	var baseLines, headLines strings.Builder
	baseLines.WriteString("one\ntwo\n")
	for i := 0; i < 35; i++ {
		baseLines.WriteString("mid\n")
	}
	baseLines.WriteString("L38\nL39\n")
	headLines.WriteString("one\nTWO\n")
	for i := 0; i < 35; i++ {
		headLines.WriteString("mid\n")
	}
	headLines.WriteString("changed38\nL39\n")
	// Rewrite master's a.txt as baseLines (a commit), then return to
	// feature/x and write headLines as the working tree content.
	git("checkout", "master")
	if err := os.WriteFile(base, []byte(baseLines.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", "-A")
	git("commit", "-qm", "base a")
	git("checkout", "feature/x")
	if err := os.WriteFile(base, []byte(headLines.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	// Comment on the second hunk (new line 38 "changed38") through the CLI so
	// the quote and blob come from the real diff line.
	if code, _, errs := r.run(t, "", "add", "--path", "a.txt", "--new", "38", "--as", "ann", "--message", "second hunk thread"); code != 0 {
		t.Fatalf("add: code=%d stderr=%q", code, errs)
	}
	code, out, errs := r.run(t, "", "export", "--include-patch")
	if code != 0 {
		t.Fatalf("export: code=%d stderr=%q", code, errs)
	}
	hdrs := 0
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "@@ ") {
			hdrs++
		}
	}
	if hdrs != 1 {
		t.Fatalf("expected 1 hunk in excerpt, got %d:\n%s", hdrs, out)
	}
	if !strings.Contains(out, "changed38") {
		t.Fatalf("second hunk not selected:\n%s", out)
	}
	if strings.Contains(out, "TWO") {
		t.Fatalf("first hunk should not be included:\n%s", out)
	}
}

func TestParseHunksAndTruncate(t *testing.T) {
	diff := "diff --git a/x b/x\nindex 1..2 100644\n--- a/x\n+++ b/x\n@@ -1,2 +1,3 @@\n one\n-old\n+new\n+extra\n@@ -10,2 +11,2 @@\n ten\n-TEN\n+Ten\n"
	hunks := parseHunks(diff)
	if len(hunks) != 2 {
		t.Fatalf("hunks = %d", len(hunks))
	}
	if hunks[0].oldStart != 1 || hunks[0].oldCount != 2 || hunks[0].newStart != 1 || hunks[0].newCount != 3 {
		t.Fatalf("hunk0 range = %+v", hunks[0])
	}
	if hunks[1].oldStart != 10 || hunks[1].newStart != 11 {
		t.Fatalf("hunk1 range = %+v", hunks[1])
	}
	if !hunks[0].covers(3, 0) || hunks[0].covers(4, 0) {
		t.Fatalf("covers new line wrong")
	}
	if !hunks[1].covers(0, 11) || hunks[1].covers(0, 12) {
		t.Fatalf("covers old line wrong")
	}
	if got := truncatePatch([]string{"a", "b", "c"}, 2); got != "a\nb\n... (truncated)" {
		t.Fatalf("truncatePatch = %q", got)
	}
	// A hunk with exactly 60 real lines is not truncated and keeps its last line.
	lines := []string{"@@ -1,59 +1,59 @@"}
	for i := 0; i < 59; i++ {
		lines = append(lines, " line")
	}
	diff60 := strings.Join(lines, "\n") + "\n"
	h60 := parseHunks(diff60)
	if got := truncatePatch(h60[0].lines, patchMaxLines); got != strings.Join(lines, "\n") || strings.Contains(got, "truncated") {
		t.Fatalf("60-line hunk falsely truncated: %q", got)
	}
	if got := truncatePatch([]string{"a", "b"}, 2); got != "a\nb" {
		t.Fatalf("truncatePatch no-op = %q", got)
	}
}

func TestPatchProviderFallbackFirstHunks(t *testing.T) {
	// A comment whose anchor is not in any hunk falls back to the first
	// up-to-patchMaxHunks hunks.
	diff := "diff --git a/f b/f\n@@ -1,1 +1,1 @@\n-a\n+A\n@@ -20,1 +20,1 @@\n-b\n+B\n@@ -40,1 +40,1 @@\n-c\n+C\n@@ -60,1 +60,1 @@\n-d\n+D\n"
	got := patchFromDiff(diff, commentForLine(999))
	if !strings.Contains(got, "... (1 more hunks)") {
		t.Fatalf("expected more-hunks marker:\n%s", got)
	}
	if strings.Count(got, "@@ ") != 3 {
		t.Fatalf("expected 3 hunks, got:\n%s", got)
	}
}

// commentForLine returns a minimal comment anchored at new line n.
func commentForLine(n int) comment.Comment {
	return comment.Comment{Path: "f.txt", New: n}
}

func TestCommentExportPatchNewSidePreferredOverOld(t *testing.T) {
	// A comment with both anchors: a hunk covering only the old line must not
	// win over a hunk covering the new line.
	diff := "diff --git a/f b/f\n@@ -100,1 +100,1 @@\n-old\n+OLD\n@@ -5,1 +5,1 @@\n-x\n+X\n"
	got := patchFromDiff(diff, comment.Comment{Path: "f.txt", New: 5, Old: 100})
	if !strings.HasPrefix(got, "@@ -5,1 +5,1 @@") {
		t.Fatalf("expected new-side hunk, got:\n%s", got)
	}
}
