package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

func TestCommentReviewMarkdownStructure(t *testing.T) {
	r := newReviewRepo(t)
	// a.txt: commented, with a Claude reply; mark a.txt reviewed.
	id := r.seedComment(t, "root note")
	if code, _, errs := r.run(t, "", "reply", id, "--as", "Claude", "--message", "fixed in b.txt"); code != 0 {
		t.Fatalf("reply: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := runMark(t, r.dir, "add", "a.txt"); code != 0 {
		t.Fatalf("mark add: code=%d stderr=%q", code, errs)
	}
	code, out, errs := r.run(t, "", "review", "--markdown")
	if code != 0 {
		t.Fatalf("review --markdown: code=%d stderr=%q", code, errs)
	}
	if !strings.HasPrefix(out, "# Review: ") {
		t.Fatalf("missing title: %q", out[:min(80, len(out))])
	}
	for _, want := range []string{
		"- base: `master`",
		"- head: `working tree`",
		"- compare: two-dot",
		"- marks: 1/3 reviewed (33%)",
		"- comments: 1 (open 1, resolved 0, outdated 0)",
		"## Files\n",
		"- [x] `a.txt` (+1 -1) — 1 open, 0 resolved, 0 outdated",
		"- [ ] `b.txt` (+1 -1)\n",
		"- [ ] `pkg/x_test.go` (+1 -0) (low)\n",
		"## Comments\n",
		"### `a.txt` new:2 — open",
		"**ann**",
		"> root note",
		"- reply by **Claude**",
		"fixed in b.txt",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("markdown missing %q:\n%s", want, out)
		}
	}
	// Sections appear in order: header, Files, Comments.
	iFiles := strings.Index(out, "## Files")
	iComments := strings.Index(out, "## Comments")
	if iFiles < 0 || iComments < iFiles {
		t.Fatalf("section order wrong: files=%d comments=%d", iFiles, iComments)
	}
	// A path in path order: a.txt before b.txt before pkg/x_test.go.
	if !(strings.Index(out, "`a.txt`") < strings.Index(out, "`b.txt`") && strings.Index(out, "`b.txt`") < strings.Index(out, "`pkg/x_test.go`")) {
		t.Fatalf("files not sorted:\n%s", out)
	}
}

func TestCommentReviewMarkdownNoCommentsAndFilters(t *testing.T) {
	r := newReviewRepo(t)
	// No comments: Comments section is omitted, Files present.
	code, out, errs := r.run(t, "", "review", "--markdown")
	if code != 0 {
		t.Fatalf("review --markdown: code=%d stderr=%q", code, errs)
	}
	if strings.Contains(out, "## Comments") {
		t.Fatalf("empty review printed ## Comments:\n%s", out)
	}
	if !strings.Contains(out, "## Files") || !strings.Contains(out, "- [ ] `a.txt` (+1 -1)") {
		t.Fatalf("empty review files:\n%s", out)
	}
	// Seed comments on a.txt and b.txt; --path a.txt filters counts and
	// Comments section but keeps all file rows.
	r.seedComment(t, "thread on a")
	r.seedCommentAt(t, "b.txt", 1, "thread on b")
	code, out, errs = r.run(t, "", "review", "--markdown", "--path", "a.txt")
	if code != 0 {
		t.Fatalf("review --path: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(out, "- comments: 1 (open 1, resolved 0, outdated 0)") {
		t.Fatalf("path filter counts:\n%s", out)
	}
	if !strings.Contains(out, "- [ ] `b.txt` (+1 -1)\n") || strings.Contains(out, "`b.txt` (+1 -1) —") {
		t.Fatalf("b.txt should stay without comment counts:\n%s", out)
	}
	if !strings.Contains(out, "thread on a") || strings.Contains(out, "thread on b") {
		t.Fatalf("comments section filter wrong:\n%s", out)
	}
	// --status resolved --path b.txt: no matching comment -> no Comments
	// section, counts zero.
	code, out, _ = r.run(t, "", "review", "--markdown", "--status", "resolved")
	if code != 0 || strings.Contains(out, "## Comments") || !strings.Contains(out, "- comments: 0 (open 0, resolved 0, outdated 0)") {
		t.Fatalf("status filter: code=%d\n%s", code, out)
	}
}

func TestCommentReviewMarkdownOutAndErrors(t *testing.T) {
	r := newReviewRepo(t)
	outPath := filepath.Join(t.TempDir(), "nested", "dir", "review.md")
	code, out, errs := r.run(t, "", "review", "--markdown", "--out", outPath)
	if code != 0 {
		t.Fatalf("review --out: code=%d stderr=%q", code, errs)
	}
	if strings.TrimSpace(out) != "exported review to "+outPath {
		t.Fatalf("stdout = %q", out)
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read export: %v", err)
	}
	if !strings.HasPrefix(string(data), "# Review: ") || !strings.Contains(string(data), "## Files") {
		t.Fatalf("exported file wrong:\n%s", data)
	}
	// No stray temp files beside the target.
	entries, _ := os.ReadDir(filepath.Dir(outPath))
	if len(entries) != 1 {
		t.Fatalf("unexpected files in out dir: %v", entries)
	}
	// Mutual exclusions and usage errors exit 2.
	for _, args := range [][]string{
		{"review", "--markdown", "--json"},
		{"review", "--out", outPath},
		{"review", "--markdown", "--scope", "x"},
		{"review", "--markdown", "--status", "bogus"},
		{"review", "--markdown", "extra"},
	} {
		if code, _, errs := r.run(t, "", args...); code != 2 || errs == "" {
			t.Fatalf("%v: code=%d stderr=%q", args, code, errs)
		}
	}
	// --out without --markdown must not create the file.
	badPath := filepath.Join(t.TempDir(), "bad.md")
	if code, _, _ := r.run(t, "", "review", "--out", badPath); code != 2 {
		t.Fatalf("--out without --markdown accepted: code=%d", code)
	}
	if _, err := os.Stat(badPath); !os.IsNotExist(err) {
		t.Fatalf("--out without --markdown created %s", badPath)
	}
	// Write failure: target is a directory -> exit 1, no success line.
	dirTarget := t.TempDir()
	code, out, errs = r.run(t, "", "review", "--markdown", "--out", dirTarget)
	if code != 1 || out != "" || errs == "" {
		t.Fatalf("out to dir: code=%d out=%q stderr=%q", code, out, errs)
	}
	// Markdown is read-only: no database created on a fresh home.
	r2 := newReviewRepo(t)
	code, out, errs = r2.run(t, "", "review", "--markdown")
	if code != 0 || !strings.Contains(out, "# Review: ") {
		t.Fatalf("fresh markdown: code=%d stderr=%q", code, errs)
	}
	if _, err := os.Stat(filepath.Join(r2.home, "diffwalk.db")); !os.IsNotExist(err) {
		t.Fatalf("review --markdown created the database: %v", err)
	}
}

func TestCommentReviewMarkdownDoesNotChangeOtherModes(t *testing.T) {
	r := newReviewRepo(t)
	// --markdown must not change the default text or --json output.
	code, text, _ := r.run(t, "", "review")
	if code != 0 || !strings.Contains(text, "scope   :") || strings.Contains(text, "# Review:") {
		t.Fatalf("default review text changed: %q", text)
	}
	code, js, _ := r.run(t, "", "review", "--json")
	if code != 0 {
		t.Fatalf("review --json failed")
	}
	var res reviewResult
	if err := json.Unmarshal([]byte(js), &res); err != nil {
		t.Fatalf("json: %v", err)
	}
}

func TestCommentReviewMarkdownSideHeadingAndMultilineReply(t *testing.T) {
	r := newReviewRepo(t)
	// Comment anchored to old line 2 (a deleted line side) and one to the
	// same number on the new side: headings must tell the sides apart.
	idNew := r.seedComment(t, "new side thread")
	if code, _, errs := r.run(t, "", "reply", idNew, "--as", "Claude", "--message", "line one\nline two"); code != 0 {
		t.Fatalf("reply: code=%d stderr=%q", code, errs)
	}
	// Old-side comment on the deleted "two" line (old line 2).
	repo, err := discoverIn(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	spec, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.CreateComment(store.NewComment{
		Scope: spec.key, Mode: "two-dot", Kind: spec.kind, Base: spec.base,
		Path: "a.txt", Old: 2, Quote: "two", Blob: repo.Fingerprint(spec.base, "a.txt"), Body: "old side thread",
	}, store.Actor{Name: "ann", Source: comment.SourceHuman}); err != nil {
		t.Fatal(err)
	}
	db.Close()
	code, out, errs := r.run(t, "", "review", "--markdown")
	if code != 0 {
		t.Fatalf("review --markdown: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(out, "### `a.txt` new:2 — open") || !strings.Contains(out, "### `a.txt` old:2 — open") {
		t.Fatalf("side labels missing:\n%s", out)
	}
	if !strings.Contains(out, "line one ↵ line two") {
		t.Fatalf("multi-line reply flattened without break marker:\n%s", out)
	}
	// JSON now includes added/deleted per file.
	code, js, _ := r.run(t, "", "review", "--json")
	if code != 0 {
		t.Fatalf("review --json failed")
	}
	var raw struct {
		Files []map[string]any `json:"files"`
	}
	if err := json.Unmarshal([]byte(js), &raw); err != nil {
		t.Fatal(err)
	}
	if len(raw.Files) != 3 {
		t.Fatalf("files = %d", len(raw.Files))
	}
	for _, f := range raw.Files {
		if _, ok := f["added"]; !ok {
			t.Fatalf("file missing added: %v", f)
		}
		if _, ok := f["deleted"]; !ok {
			t.Fatalf("file missing deleted: %v", f)
		}
	}
}
