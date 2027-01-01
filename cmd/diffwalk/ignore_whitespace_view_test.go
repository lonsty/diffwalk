package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

// newIgnoreWhitespaceRepo builds a repo on feature/x with:
//   - a.txt: real change (one -> TWO)
//   - b.txt: whitespace-only change (spacing)
//   - sub/c.txt: real change
//
// so git -w hides only b.txt.
func newIgnoreWhitespaceRepo(t *testing.T) cliRepo {
	t.Helper()
	home := t.TempDir()
	cfg := t.TempDir()
	t.Setenv("DIFFWALK_HOME", home)
	t.Setenv("XDG_CONFIG_HOME", cfg)
	t.Setenv("DIFFWALK_BASE", "")
	t.Setenv("DIFFWALK_COMPARE", "")
	t.Setenv("DIFFWALK_WHITESPACE", "")
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	write := func(name, body string) {
		t.Helper()
		full := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	run("init", "-q", "-b", "master")
	write("a.txt", "one\ntwo\n")
	write("b.txt", "alpha beta\n")
	write("sub/c.txt", "one\ntwo\n")
	run("add", "-A")
	run("commit", "-qm", "base")
	run("checkout", "-qb", "feature/x")
	write("a.txt", "one\nTWO\n")
	write("b.txt", "alpha   beta\n") // whitespace only
	write("sub/c.txt", "one\nCHANGED\n")
	run("add", "-A")
	run("commit", "-qm", "feature")
	return cliRepo{dir: dir, home: home}
}

func TestStatsIgnoreWhitespaceView(t *testing.T) {
	r := newIgnoreWhitespaceRepo(t)
	// Default full view: 3 files, no ignoreWhitespace key.
	code, out, errs := runStats(t, r.dir, "--json")
	if code != 0 {
		t.Fatalf("stats json: code=%d stderr=%q", code, errs)
	}
	var res statsResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("stats json: %v\n%s", err, out)
	}
	if res.Files.Total != 3 || res.IgnoreWhitespace || strings.Contains(out, "ignoreWhitespace") {
		t.Fatalf("full view = %+v", res)
	}
	// Flag hides the whitespace-only file.
	code, out, errs = runStats(t, r.dir, "--json", "--ignore-whitespace")
	if code != 0 {
		t.Fatalf("stats --ignore-whitespace: code=%d stderr=%q", code, errs)
	}
	res = statsResult{}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("stats json: %v\n%s", err, out)
	}
	if res.Files.Total != 2 || !res.IgnoreWhitespace || !strings.Contains(out, `"ignoreWhitespace": true`) {
		t.Fatalf("ignore-ws view = %+v\n%s", res, out)
	}
	// Text summary follows the filtered set.
	code, out, _ = runStats(t, r.dir, "--ignore-whitespace")
	if code != 0 || !strings.Contains(out, "files     : 2") {
		t.Fatalf("stats text = %q", out)
	}
	// Environment default enables the view.
	t.Setenv("DIFFWALK_WHITESPACE", "1")
	code, out, _ = runStats(t, r.dir, "--json")
	if code != 0 {
		t.Fatalf("stats env: code=%d", code)
	}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	if res.Files.Total != 2 || !res.IgnoreWhitespace {
		t.Fatalf("env default = %+v", res)
	}
	// --no-ignore-whitespace overrides the environment.
	code, out, _ = runStats(t, r.dir, "--json", "--no-ignore-whitespace")
	if code != 0 {
		t.Fatalf("stats --no-ignore: code=%d", code)
	}
	res = statsResult{}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	if res.Files.Total != 3 || res.IgnoreWhitespace || strings.Contains(out, "ignoreWhitespace") {
		t.Fatalf("override = %+v", res)
	}
	// Grouping and sorting use the filtered set.
	code, out, _ = runStats(t, r.dir, "--ignore-whitespace", "--by-dir", "--json")
	if code != 0 {
		t.Fatalf("stats by-dir: code=%d", code)
	}
	res = statsResult{}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	if res.Dirs == nil || len(*res.Dirs) != 2 {
		t.Fatalf("dirs = %+v", res.Dirs)
	}
	for _, d := range *res.Dirs {
		if d.Dir == "." && d.Files != 1 {
			t.Fatalf("root dir should only have a.txt: %+v", d)
		}
	}
	// Mutual exclusion.
	code, _, errs = runStats(t, r.dir, "--ignore-whitespace", "--no-ignore-whitespace")
	if code != 2 || !strings.Contains(errs, "--ignore-whitespace cannot be combined with --no-ignore-whitespace") {
		t.Fatalf("mutex: code=%d stderr=%q", code, errs)
	}
}

func TestMarkListIgnoreWhitespaceView(t *testing.T) {
	r := newIgnoreWhitespaceRepo(t)
	// Default full view lists 3 files.
	code, out, errs := runMark(t, r.dir, "list", "--json")
	if code != 0 {
		t.Fatalf("mark list: code=%d stderr=%q", code, errs)
	}
	var res markListResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("mark list json: %v\n%s", err, out)
	}
	if res.Total != 3 || res.IgnoreWhitespace || strings.Contains(out, "ignoreWhitespace") {
		t.Fatalf("full list = %+v", res)
	}
	// --ignore-whitespace hides b.txt.
	code, out, errs = runMark(t, r.dir, "list", "--json", "--ignore-whitespace")
	if code != 0 {
		t.Fatalf("mark list --ignore-whitespace: code=%d stderr=%q", code, errs)
	}
	res = markListResult{}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	if res.Total != 2 || !res.IgnoreWhitespace || !strings.Contains(out, `"ignoreWhitespace": true`) {
		t.Fatalf("ignored list = %+v\n%s", res, out)
	}
	for _, f := range res.Files {
		if f.Path == "b.txt" {
			t.Fatalf("b.txt should be hidden: %+v", res.Files)
		}
	}
	// Text rows and --jsonl follow the filtered set.
	code, out, _ = runMark(t, r.dir, "list", "--ignore-whitespace")
	if code != 0 || strings.Contains(out, "b.txt") || strings.Count(strings.TrimSpace(out), "\n") != 1 {
		t.Fatalf("text list = %q", out)
	}
	code, out, _ = runMark(t, r.dir, "list", "--ignore-whitespace", "--jsonl")
	if code != 0 || strings.Contains(out, "b.txt") || strings.Count(strings.TrimSpace(out), "\n") != 1 {
		t.Fatalf("jsonl list = %q", out)
	}
	// Environment default and override.
	t.Setenv("DIFFWALK_WHITESPACE", "true")
	code, out, _ = runMark(t, r.dir, "list", "--json")
	if code != 0 {
		t.Fatalf("mark list env: code=%d", code)
	}
	res = markListResult{}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	if res.Total != 2 || !res.IgnoreWhitespace {
		t.Fatalf("env default = %+v", res)
	}
	code, out, _ = runMark(t, r.dir, "list", "--json", "--no-ignore-whitespace")
	if code != 0 {
		t.Fatalf("mark list --no-ignore: code=%d", code)
	}
	res = markListResult{}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	if res.Total != 3 || res.IgnoreWhitespace {
		t.Fatalf("override = %+v", res)
	}
	// Mutual exclusion.
	code, _, errs = runMark(t, r.dir, "list", "--ignore-whitespace", "--no-ignore-whitespace")
	if code != 2 || !strings.Contains(errs, "cannot be combined") {
		t.Fatalf("mutex: code=%d stderr=%q", code, errs)
	}
	// --stale / --scope reject the flags.
	code, _, errs = runMark(t, r.dir, "list", "--stale", "--ignore-whitespace")
	if code != 2 || !strings.Contains(errs, "cannot be combined with --stale") {
		t.Fatalf("stale flag: code=%d stderr=%q", code, errs)
	}
	code, _, errs = runMark(t, r.dir, "list", "--scope", "master...feature/x", "--no-ignore-whitespace")
	if code != 2 || !strings.Contains(errs, "cannot be combined with --scope") {
		t.Fatalf("scope flag: code=%d stderr=%q", code, errs)
	}
	// Write commands do not accept the flags and ignore the environment: with
	// DIFFWALK_WHITESPACE=true still set, add/remove/clear/prune cover all 3
	// files including the whitespace-only b.txt.
	code, out, _ = runMark(t, r.dir, "add", "--all")
	if code != 0 || strings.Count(strings.TrimSpace(out), "\n") != 2 || !strings.Contains(out, "b.txt reviewed") {
		t.Fatalf("mark add --all with env: code=%d out=%q", code, out)
	}
	// --stale and --scope ignore the environment default as well: with every
	// file marked, a shifted b.txt still ignores the env; clear drops all 3
	// marks.
	code, out, errs = runMark(t, r.dir, "clear", "--dry-run", "--json")
	if code != 0 || !strings.Contains(out, `"count": 3`) {
		t.Fatalf("mark clear --dry-run with env: code=%d out=%q stderr=%q", code, out, errs)
	}
	code, out, errs = runMark(t, r.dir, "clear", "--json")
	if code != 0 || !strings.Contains(out, `"count": 3`) {
		t.Fatalf("mark clear with env: code=%d out=%q stderr=%q", code, out, errs)
	}
	// Re-mark all 3, then remove --all with env set must drop all 3.
	if code, out, errs := runMark(t, r.dir, "add", "--all", "--json"); code != 0 || !strings.Contains(out, `"count": 3`) {
		t.Fatalf("mark add --all json with env: code=%d out=%q stderr=%q", code, out, errs)
	}
	code, out, errs = runMark(t, r.dir, "remove", "--all", "--json")
	if code != 0 || !strings.Contains(out, `"count": 3`) {
		t.Fatalf("mark remove --all with env: code=%d out=%q stderr=%q", code, out, errs)
	}
	// --scope lists every stored mark regardless of the env default.
	if code, out, _ := runMark(t, r.dir, "add", "--all"); code != 0 || !strings.Contains(out, "b.txt reviewed") {
		t.Fatalf("re-mark all: code=%d out=%q", code, out)
	}
	code, out, errs = runMark(t, r.dir, "list", "--scope", "master...feature/x", "--json")
	if code != 0 || !strings.Contains(out, `"b.txt"`) || !strings.Contains(out, `"a.txt"`) {
		t.Fatalf("mark list --scope with env: code=%d out=%q stderr=%q", code, out, errs)
	}
	// --stale still classifies against the full change set under the env.
	code, out, errs = runMark(t, r.dir, "list", "--stale", "--json")
	if code != 0 || strings.Contains(out, `"b.txt"`) {
		t.Fatalf("mark list --stale with env: code=%d out=%q stderr=%q", code, out, errs)
	}
	code, _, errs = runMark(t, r.dir, "clear", "--ignore-whitespace")
	if code != 2 || !strings.Contains(errs, "unknown flag") {
		t.Fatalf("clear flag: code=%d stderr=%q", code, errs)
	}
}

func seedIgnoreWhiteComment(t *testing.T, r cliRepo, path string, newLine int, quote string) string {
	t.Helper()
	t.Setenv("DIFFWALK_HOME", r.home)
	repo, err := discoverIn(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	spec, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	c, err := db.CreateComment(store.NewComment{
		Scope: spec.key, Mode: "two-dot", Kind: spec.kind, Base: spec.base,
		Path: path, New: newLine, Quote: quote, Blob: repo.Fingerprint("", path), Body: "note",
	}, store.Actor{Name: "ann", Source: comment.SourceHuman})
	if err != nil {
		t.Fatal(err)
	}
	return c.ID
}

func TestCommentReviewIgnoreWhitespaceView(t *testing.T) {
	r := newIgnoreWhitespaceRepo(t)
	r.seedComment(t, "note on a.txt")
	bID := seedIgnoreWhiteComment(t, r, "b.txt", 1, "alpha   beta")
	// Full review has 3 files and 2 open comments.
	code, out, errs := r.run(t, "", "review", "--json")
	if code != 0 {
		t.Fatalf("review: code=%d stderr=%q", code, errs)
	}
	var res reviewResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("review json: %v\n%s", err, out)
	}
	if len(res.Files) != 3 || res.IgnoreWhitespace || strings.Contains(out, "ignoreWhitespace") {
		t.Fatalf("full review = %+v", res)
	}
	// --ignore-whitespace hides b.txt: files/marks count only visible files
	// and only comments on visible files are counted.
	code, out, errs = r.run(t, "", "review", "--json", "--ignore-whitespace")
	if code != 0 {
		t.Fatalf("review --ignore-whitespace: code=%d stderr=%q", code, errs)
	}
	res = reviewResult{}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	if len(res.Files) != 2 || res.Marks.Files != 2 || !res.IgnoreWhitespace || !strings.Contains(out, `"ignoreWhitespace": true`) {
		t.Fatalf("ignored review = %+v", res)
	}
	for _, f := range res.Files {
		if f.Path == "b.txt" {
			t.Fatalf("b.txt should be hidden: %+v", res.Files)
		}
	}
	if res.Comments.Total != 1 || res.Comments.Open != 1 || res.Comments.Outdated != 0 {
		t.Fatalf("comments = %+v", res.Comments)
	}
	// --jsonl header carries ignoreWhitespace and omits the hidden file row.
	code, out, _ = r.run(t, "", "review", "--jsonl", "--ignore-whitespace")
	if code != 0 {
		t.Fatalf("review jsonl: code=%d", code)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 3 {
		t.Fatalf("jsonl lines = %d: %q", len(lines), out)
	}
	if !strings.Contains(lines[0], `"ignoreWhitespace":true`) || strings.Contains(out, `"path":"b.txt"`) {
		t.Fatalf("jsonl output = %q", out)
	}
	// --markdown Files checklist only lists visible files.
	code, out, _ = r.run(t, "", "review", "--markdown", "--ignore-whitespace")
	if code != 0 || strings.Contains(out, "b.txt") {
		t.Fatalf("markdown = %q", out)
	}
	// --markdown --check names the hidden file that keeps the gate pending and
	// shows its pending thread so the report matches the exit code.
	code, out, _ = r.run(t, "", "review", "--markdown", "--check", "--ignore-whitespace")
	if code != 1 || !strings.Contains(out, "- pending on hidden files: b.txt") {
		t.Fatalf("markdown check = code %d\n%s", code, out)
	}
	if !strings.Contains(out, "### `b.txt`") {
		t.Fatalf("markdown check missing hidden thread:\n%s", out)
	}
	// Without --check the hidden file and its thread stay out of the report.
	code, out, _ = r.run(t, "", "review", "--markdown", "--ignore-whitespace")
	if code != 0 || strings.Contains(out, "pending on hidden files") || strings.Contains(out, "### `b.txt`") {
		t.Fatalf("markdown without check leaked hidden pending:\n%s", out)
	}
	// --check still counts the hidden file's open comment as pending: the
	// visible comment plus the hidden one.
	code, out, _ = r.run(t, "", "review", "--ignore-whitespace", "--check", "--json")
	var checked reviewResult
	if err := json.Unmarshal([]byte(out), &checked); err != nil {
		t.Fatalf("check json: %v\n%s", err, out)
	}
	if code != 1 || checked.Check == nil || checked.Check.Open != 2 || checked.Check.OK {
		t.Fatalf("check = code %d, %+v", code, checked.Check)
	}
	// Resolving the hidden comment clears the gate (with visible marks done).
	if code, _, errs := r.run(t, "", "resolve", bID, "--as", "claude"); code != 0 {
		t.Fatalf("resolve: code=%d stderr=%q", code, errs)
	}
	code, out, _ = r.run(t, "", "review", "--ignore-whitespace", "--check", "--json")
	checked = reviewResult{}
	if err := json.Unmarshal([]byte(out), &checked); err != nil {
		t.Fatal(err)
	}
	// a.txt still has its open comment, so the gate stays pending with open 1.
	if code != 1 || checked.Check == nil || checked.Check.Open != 1 {
		t.Fatalf("check after resolving hidden = code %d %+v", code, checked.Check)
	}
	// Environment default enables the view; --no-ignore-whitespace overrides.
	t.Setenv("DIFFWALK_WHITESPACE", "ignore")
	code, out, _ = r.run(t, "", "review", "--json")
	res = reviewResult{}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 || len(res.Files) != 2 || !res.IgnoreWhitespace {
		t.Fatalf("env review: code=%d res=%+v err=%v", code, res, err)
	}
	code, out, _ = r.run(t, "", "review", "--json", "--no-ignore-whitespace")
	res = reviewResult{}
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 || len(res.Files) != 3 || res.IgnoreWhitespace {
		t.Fatalf("override review: code=%d res=%+v err=%v", code, res, err)
	}
	// Mutual exclusion.
	code, _, errs = r.run(t, "", "review", "--ignore-whitespace", "--no-ignore-whitespace")
	if code != 2 || !strings.Contains(errs, "cannot be combined") {
		t.Fatalf("mutex: code=%d stderr=%q", code, errs)
	}
}

func TestIgnoreWhitespaceCompletion(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		_, out, _ := runCompletion(t, shell)
		for _, flag := range []string{"--ignore-whitespace", "--no-ignore-whitespace"} {
			if !strings.Contains(out, flag) {
				t.Fatalf("%s completion missing %s", shell, flag)
			}
		}
		// The stats block and the review/mark list flag lines must carry both
		// flags (not just the top-level or other commands).
		foundStats, foundReview, foundMarkList := false, false, false
		for _, line := range strings.Split(out, "\n") {
			if strings.Contains(line, "stats") && strings.Contains(line, "--ignore-whitespace") && strings.Contains(line, "--no-ignore-whitespace") {
				foundStats = true
			}
			if (shell == "bash" || shell == "zsh") && strings.Contains(line, "--by-status") &&
				!strings.Contains(line, "comment") && strings.Contains(line, "--ignore-whitespace") && strings.Contains(line, "--no-ignore-whitespace") {
				foundStats = true
			}
			isReview := strings.Contains(line, "comment:review") || strings.Contains(line, "comment review") ||
				(strings.Contains(line, "seen_subcommand_from comment") && strings.Contains(line, "seen_subcommand_from review"))
			if isReview && strings.Contains(line, "--ignore-whitespace") && strings.Contains(line, "--no-ignore-whitespace") {
				foundReview = true
			}
			isMarkList := strings.Contains(line, "mark:list") || strings.Contains(line, "mark list") ||
				(strings.Contains(line, "seen_subcommand_from mark") && strings.Contains(line, "seen_subcommand_from list"))
			if isMarkList && strings.Contains(line, "--ignore-whitespace") && strings.Contains(line, "--no-ignore-whitespace") {
				foundMarkList = true
			}
		}
		if !foundStats || !foundReview || !foundMarkList {
			t.Fatalf("%s completion blocks: stats=%v review=%v markList=%v", shell, foundStats, foundReview, foundMarkList)
		}
	}
}
