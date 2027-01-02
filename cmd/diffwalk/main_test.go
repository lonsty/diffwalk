package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/git"
	"github.com/lonsty/diffwalk/internal/store"
)

// newDebugRepo creates a temporary repository with a master branch, a feature
// branch and a change set that includes a modified file, a rename and a
// low-attention lock file.
func newDebugRepo(t *testing.T) string {
	t.Helper()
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
	run("init", "-q", "-b", "master")
	os.MkdirAll(filepath.Join(dir, "docs"), 0o755)
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\ntwo\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "docs/old.md"), []byte("doc\n"), 0o644)
	run("add", "-A")
	run("commit", "-qm", "base")
	run("checkout", "-qb", "feature/x")
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\nTWO\nthree\n"), 0o644)
	run("mv", "docs/old.md", "docs/new.md")
	os.WriteFile(filepath.Join(dir, "yarn.lock"), []byte("lock\n"), 0o644)
	run("add", "-A")
	run("commit", "-qm", "feature")
	return dir
}

func runDebugIn(dir string, args ...string) (int, string, string) {
	var out, errb bytes.Buffer
	code := runDebugDiff(args, &out, &errb,
		func() (string, error) { return dir, nil },
		func() (*git.Repository, error) { return git.Open(dir), nil },
	)
	return code, out.String(), errb.String()
}

func TestDebugDiffRepoOutput(t *testing.T) {
	dir := newDebugRepo(t)
	// Isolate ignore config so the built-in low-attention defaults apply,
	// and keep the comment store away from the developer's real database.
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	t.Setenv("DIFFWALK_BASE", "")
	t.Setenv("DIFFWALK_COMPARE", "")
	code, out, errs := runDebugIn(dir)
	if code != 0 {
		t.Fatalf("debug-diff: code=%d stderr=%q", code, errs)
	}
	for _, want := range []string{
		"repo root : " + dir,
		"compare   : two-dot",
		"merge-base: ",
		"base      : ",
		"head      : ",
		"git diff  :",
		"ignore    : ",
		"files     : 3 (1 low-attention)",
		"  h A yarn.lock +1 -0",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("debug-diff output missing %q:\n%s", want, out)
		}
	}
	// The rename shows its old path.
	if !strings.Contains(out, "R docs/new.md <- docs/old.md") {
		t.Fatalf("rename line missing:\n%s", out)
	}
	if !strings.Contains(out, "M a.txt +2 -1") {
		t.Fatalf("modified line missing:\n%s", out)
	}
}

func TestDebugDiffCompareModesAndErrors(t *testing.T) {
	dir := newDebugRepo(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	t.Setenv("DIFFWALK_COMPARE", "")
	code, out, errs := runDebugIn(dir, "--compare", "three-dot")
	if code != 0 || !strings.Contains(out, "compare   : three-dot") {
		t.Fatalf("three-dot: code=%d out=%q errs=%q", code, out, errs)
	}
	// Unknown compare mode: exit 1 on stderr, stdout keeps the structural
	// header absent.
	code, out, errs = runDebugIn(dir, "--compare", "bogus")
	if code != 1 || !strings.Contains(errs, "unknown compare mode") {
		t.Fatalf("bogus compare: code=%d errs=%q", code, errs)
	}
	if strings.Contains(out, "unknown compare mode") {
		t.Fatalf("compare error must not go to stdout: %q", out)
	}
	// Missing base ref: a diffwalk-owned unknown-ref error, exit 2, no git
	// ambiguous-argument leak on stdout or stderr.
	code, out, errs = runDebugIn(dir, "nosuchref")
	if code != 2 || !strings.Contains(errs, "unknown subcommand or ref") || !strings.Contains(errs, "diffwalk:") {
		t.Fatalf("missing base: code=%d out=%q errs=%q", code, out, errs)
	}
	if strings.Contains(out, "ambiguous argument") || strings.Contains(errs, "ambiguous argument") || strings.Contains(out, "listChanged: error:") {
		t.Fatalf("missing base leaked git error: out=%q errs=%q", out, errs)
	}
	// Missing --compare value.
	code, _, errs = runDebugIn(dir, "--compare")
	if code != 2 || !strings.Contains(errs, "unknown compare mode") && !strings.Contains(errs, "needs a mode") {
		t.Fatalf("--compare without mode: code=%d errs=%q", code, errs)
	}
}

func TestDebugDiffOutsideRepo(t *testing.T) {
	dir := t.TempDir()
	var out, errb bytes.Buffer
	code := runDebugDiff(nil, &out, &errb,
		func() (string, error) { return dir, nil },
		func() (*git.Repository, error) { return nil, os.ErrNotExist },
	)
	if code != 0 {
		t.Fatalf("outside repo: code=%d stderr=%q", code, errb.String())
	}
	if !strings.Contains(out.String(), "repo root : (none — "+dir+" is not a git work tree)") || !strings.Contains(out.String(), "repos     : 0") {
		t.Fatalf("outside repo output = %q", out.String())
	}
	// getwd failure returns 1 and writes the error.
	var errb2 bytes.Buffer
	code = runDebugDiff(nil, &out, &errb2,
		func() (string, error) { return "", os.ErrPermission },
		func() (*git.Repository, error) { return nil, os.ErrNotExist },
	)
	if code != 1 || !strings.Contains(errb2.String(), "permission denied") {
		t.Fatalf("getwd failure: code=%d stderr=%q", code, errb2.String())
	}
}

func TestDebugDiffEnvAndExplicitBase(t *testing.T) {
	dir := newDebugRepo(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	t.Setenv("DIFFWALK_COMPARE", "")
	// DIFFWALK_BASE is used when no positional base is given.
	t.Setenv("DIFFWALK_BASE", "master")
	code, out, errs := runDebugIn(dir)
	if code != 0 || !strings.Contains(out, "base      : master") {
		t.Fatalf("DIFFWALK_BASE: code=%d errs=%q out=%q", code, errs, out)
	}
	// An explicit positional base overrides it: compare an older commit.
	cmd := exec.Command("git", "rev-parse", "master~0")
	cmd.Dir = dir
	revOut, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	rev := strings.TrimSpace(string(revOut))
	code, out, errs = runDebugIn(dir, rev)
	if code != 0 || !strings.Contains(out, "base      : "+rev) {
		t.Fatalf("explicit base: code=%d errs=%q out=%q", code, errs, out)
	}
}

func TestDebugDiffScopeAndComments(t *testing.T) {
	dir := newDebugRepo(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	home := t.TempDir()
	t.Setenv("DIFFWALK_HOME", home)
	t.Setenv("DIFFWALK_BASE", "")
	t.Setenv("DIFFWALK_COMPARE", "")
	repo := git.Open(dir)

	// Seed two comments in the current scope: one open on a.txt, one resolved
	// on the renamed file's new path, plus a comment thread for another scope
	// that must not be counted.
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	scope, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	blob := repo.Fingerprint("", "a.txt")
	c1, err := db.CreateComment(store.NewComment{
		Scope: scope.key, Mode: "two-dot", Kind: scope.kind, Base: scope.base,
		Path: "a.txt", New: 2, Quote: "TWO", Blob: blob, Body: "open note",
	}, store.Actor{Name: "ann", Source: comment.SourceHuman})
	if err != nil {
		t.Fatal(err)
	}
	c2, err := db.CreateComment(store.NewComment{
		Scope: scope.key, Mode: "two-dot", Kind: scope.kind, Base: scope.base,
		Path: "docs/new.md", New: 1, Quote: "doc", Blob: repo.Fingerprint("", "docs/new.md"), Body: "resolved note",
	}, store.Actor{Name: "ann", Source: comment.SourceHuman})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.SetResolved(c2.ID, true, store.Actor{Name: "Claude", Source: comment.SourceClaude}); err != nil {
		t.Fatal(err)
	}
	other, err := db.CreateComment(store.NewComment{
		Scope: "3dot:" + scope.key, Mode: "three-dot", Kind: scope.kind, Base: scope.base,
		Path: "a.txt", New: 2, Quote: "TWO", Blob: blob, Body: "other scope",
	}, store.Actor{Name: "ann", Source: comment.SourceHuman})
	if err != nil {
		t.Fatal(err)
	}
	_ = other
	db.Close()

	code, out, errs := runDebugIn(dir)
	if code != 0 {
		t.Fatalf("debug-diff: code=%d errs=%q", code, errs)
	}
	for _, want := range []string{
		"scope     : " + scope.key + " (" + scope.kind + ")",
		"store     : " + filepath.Join(home, "diffwalk.db"),
		"comments  : 2 (open 1, resolved 1)",
		"  a.txt  total 1 · open 1 · resolved 0 · outdated 0",
		"  docs/new.md  total 1 · open 0 · resolved 1 · outdated 0",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("debug-diff missing %q:\n%s", want, out)
		}
	}
	// Files precede the scope summary; other-scope comments are excluded.
	if strings.Index(out, "files     :") > strings.Index(out, "scope     :") {
		t.Fatalf("scope summary must come after files:\n%s", out)
	}
	if strings.Contains(out, "other scope") || strings.Contains(out, "3dot:") {
		t.Fatalf("other-scope data leaked into summary:\n%s", out)
	}
	// The open comment later becomes outdated: the summary reports it.
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\nCHANGED\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errs = runDebugIn(dir)
	if code != 0 {
		t.Fatalf("debug-diff outdated: code=%d errs=%q", code, errs)
	}
	if !strings.Contains(out, "comments  : 2 (open 0, resolved 1, outdated 1)") ||
		!strings.Contains(out, "  a.txt  total 1 · open 0 · resolved 0 · outdated 1") {
		t.Fatalf("outdated summary wrong:\n%s", out)
	}
	if c1.ID == "" || c2.ID == "" {
		t.Fatal("ids must exist")
	}
}

func TestDebugDiffNoCommentsAndStoreUnavailable(t *testing.T) {
	dir := newDebugRepo(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	t.Setenv("DIFFWALK_BASE", "")
	t.Setenv("DIFFWALK_COMPARE", "")
	code, out, errs := runDebugIn(dir)
	if code != 0 {
		t.Fatalf("debug-diff: code=%d errs=%q", code, errs)
	}
	if !strings.Contains(out, "scope     : master...feature/x (mr)") {
		t.Fatalf("scope line wrong:\n%s", out)
	}
	if !strings.Contains(out, "comments  : 0") {
		t.Fatalf("no-comment line wrong:\n%s", out)
	}
	if strings.Contains(out, "total ") {
		t.Fatalf("no-comment output should have no per-file lines:\n%s", out)
	}

	// A store that cannot open (DIFFWALK_HOME is a regular file) is reported
	// in the output while the command still exits 0.
	homeFile := filepath.Join(t.TempDir(), "notadir")
	if err := os.WriteFile(homeFile, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DIFFWALK_HOME", homeFile)
	code, out, errs = runDebugIn(dir)
	if code != 0 {
		t.Fatalf("store unavailable must keep exit 0: code=%d errs=%q", code, errs)
	}
	if !strings.Contains(out, "store     : unavailable:") {
		t.Fatalf("store unavailable line missing:\n%s", out)
	}
	if strings.Contains(out, "comments  :") {
		t.Fatalf("comments line must be omitted when the store is unavailable:\n%s", out)
	}
}

func TestDebugDiffRespectsCompareEnvAndTagScope(t *testing.T) {
	dir := newDebugRepo(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	t.Setenv("DIFFWALK_BASE", "")
	// DIFFWALK_COMPARE selects the mode the same way the TUI and comment CLI
	// do; the scope summary follows.
	t.Setenv("DIFFWALK_COMPARE", "three-dot")
	code, out, errs := runDebugIn(dir)
	if code != 0 || !strings.Contains(out, "compare   : three-dot") || !strings.Contains(out, "scope     : 3dot:master...feature/x (mr)") {
		t.Fatalf("DIFFWALK_COMPARE: code=%d errs=%q out=%q", code, errs, out)
	}
	t.Setenv("DIFFWALK_COMPARE", "")
	// A tag position resolves as a pinned commit scope, matching the comment
	// CLI's --base <tag> scope (<sha>..WT), not a branch MR key.
	cmd := exec.Command("git", "tag", "v1", "master")
	cmd.Dir = dir
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("tag: %v %s", err, b)
	}
	revOut, err := exec.Command("git", "-C", dir, "rev-parse", "master^{commit}").Output()
	if err != nil {
		t.Fatal(err)
	}
	sha := strings.TrimSpace(string(revOut))
	code, out, errs = runDebugIn(dir, "v1")
	if code != 0 {
		t.Fatalf("tag base: code=%d errs=%q", code, errs)
	}
	if !strings.Contains(out, "scope     : "+sha+"..WT (range)") {
		t.Fatalf("tag base scope wrong:\n%s", out)
	}
}

func decodeDebugJSON(t *testing.T, out string) map[string]any {
	t.Helper()
	var v map[string]any
	if err := json.Unmarshal([]byte(out), &v); err != nil {
		t.Fatalf("invalid JSON output: %v\n%s", err, out)
	}
	return v
}

func TestDebugDiffJSONRepoOutput(t *testing.T) {
	dir := newDebugRepo(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	t.Setenv("DIFFWALK_BASE", "")
	t.Setenv("DIFFWALK_COMPARE", "")
	code, out, errs := runDebugIn(dir, "--json")
	if code != 0 {
		t.Fatalf("debug-diff --json: code=%d stderr=%q", code, errs)
	}
	rep := decodeDebugJSON(t, out)
	if rep["repoRoot"] != dir {
		t.Fatalf("repoRoot = %v, want %s", rep["repoRoot"], dir)
	}
	if rep["compare"] != "two-dot" {
		t.Fatalf("compare = %v", rep["compare"])
	}
	base, _ := rep["base"].(map[string]any)
	head, _ := rep["head"].(map[string]any)
	if base == nil || base["label"] == "" || base["rev"] == nil {
		t.Fatalf("base = %v", rep["base"])
	}
	if head == nil || head["label"] == nil {
		t.Fatalf("head = %v", rep["head"])
	}
	scope, _ := rep["scope"].(map[string]any)
	if scope == nil || scope["kind"] != "mr" || scope["key"] != "master...feature/x" {
		t.Fatalf("scope = %v", rep["scope"])
	}
	store, _ := rep["store"].(map[string]any)
	if store == nil || store["available"] != true || store["path"] == "" {
		t.Fatalf("store = %v", rep["store"])
	}
	files, _ := rep["files"].([]any)
	if len(files) != 3 {
		t.Fatalf("files = %v", files)
	}
	byPath := map[string]map[string]any{}
	for _, f := range files {
		fm := f.(map[string]any)
		byPath[fm["path"].(string)] = fm
	}
	if a := byPath["a.txt"]; a == nil || a["status"] != "M" || a["added"] != float64(2) || a["deleted"] != float64(1) {
		t.Fatalf("a.txt entry = %v", byPath["a.txt"])
	}
	if r := byPath["docs/new.md"]; r == nil || r["status"] != "R" || r["oldPath"] != "docs/old.md" {
		t.Fatalf("rename entry = %v", byPath["docs/new.md"])
	}
	if l := byPath["yarn.lock"]; l == nil || l["lowAttention"] != true || l["status"] != "A" {
		t.Fatalf("lock entry = %v", byPath["yarn.lock"])
	}
	comments, _ := rep["comments"].(map[string]any)
	if comments == nil || comments["total"] != float64(0) {
		t.Fatalf("comments = %v", rep["comments"])
	}
	if cf, ok := comments["files"].([]any); !ok || len(cf) != 0 {
		t.Fatalf("comments.files = %v (want empty array)", comments["files"])
	}
}

func TestDebugDiffJSONWithComments(t *testing.T) {
	dir := newDebugRepo(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	t.Setenv("DIFFWALK_BASE", "")
	t.Setenv("DIFFWALK_COMPARE", "")
	repo := git.Open(dir)
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	scope, err := deriveScope(repo, "", "", "")
	if err != nil {
		t.Fatal(err)
	}
	blob := repo.Fingerprint("", "a.txt")
	c1, err := db.CreateComment(store.NewComment{Scope: scope.key, Mode: "two-dot", Kind: scope.kind, Base: scope.base, Path: "a.txt", New: 2, Quote: "TWO", Blob: blob, Body: "open note"}, store.Actor{Name: "ann", Source: comment.SourceHuman})
	if err != nil {
		t.Fatal(err)
	}
	c2, err := db.CreateComment(store.NewComment{Scope: scope.key, Mode: "two-dot", Kind: scope.kind, Base: scope.base, Path: "docs/new.md", New: 1, Quote: "doc", Blob: repo.Fingerprint("", "docs/new.md"), Body: "resolved note"}, store.Actor{Name: "ann", Source: comment.SourceHuman})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.SetResolved(c2.ID, true, store.Actor{Name: "Claude", Source: comment.SourceClaude}); err != nil {
		t.Fatal(err)
	}
	db.Close()
	code, out, errs := runDebugIn(dir, "--json", "--compare", "two-dot")
	if code != 0 {
		t.Fatalf("code=%d errs=%q", code, errs)
	}
	rep := decodeDebugJSON(t, out)
	comments := rep["comments"].(map[string]any)
	if comments["total"] != float64(2) || comments["open"] != float64(1) || comments["resolved"] != float64(1) || comments["outdated"] != float64(0) {
		t.Fatalf("counts = %v", comments)
	}
	cf := comments["files"].([]any)
	if len(cf) != 2 {
		t.Fatalf("comment files = %v", cf)
	}
	first := cf[0].(map[string]any)
	if first["path"] != "a.txt" || first["open"] != float64(1) {
		t.Fatalf("first file counts = %v", first)
	}
	if c1.ID == "" {
		t.Fatal("missing id")
	}
	// Outdated after changing the file.
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\nCHANGED\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errs = runDebugIn(dir, "--json")
	if code != 0 {
		t.Fatalf("outdated code=%d errs=%q", code, errs)
	}
	rep = decodeDebugJSON(t, out)
	comments = rep["comments"].(map[string]any)
	if comments["outdated"] != float64(1) || comments["open"] != float64(0) {
		t.Fatalf("outdated counts = %v", comments)
	}
}

func TestDebugDiffJSONStoreUnavailable(t *testing.T) {
	dir := newDebugRepo(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("DIFFWALK_BASE", "")
	t.Setenv("DIFFWALK_COMPARE", "")
	homeFile := filepath.Join(t.TempDir(), "notadir")
	if err := os.WriteFile(homeFile, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DIFFWALK_HOME", homeFile)
	code, out, errs := runDebugIn(dir, "--json")
	if code != 0 {
		t.Fatalf("code=%d errs=%q", code, errs)
	}
	rep := decodeDebugJSON(t, out)
	store := rep["store"].(map[string]any)
	if store["available"] != false || store["error"] == "" || store["error"] == nil {
		t.Fatalf("store = %v", store)
	}
	if _, ok := rep["comments"]; ok {
		t.Fatalf("comments must be omitted when store unavailable: %v", rep["comments"])
	}
}

func TestDebugDiffJSONOutsideRepo(t *testing.T) {
	dir := t.TempDir()
	var out, errb bytes.Buffer
	code := runDebugDiff([]string{"--json"}, &out, &errb,
		func() (string, error) { return dir, nil },
		func() (*git.Repository, error) { return nil, os.ErrNotExist },
	)
	if code != 0 {
		t.Fatalf("outside repo code=%d errs=%q", code, errb.String())
	}
	rep := decodeDebugJSON(t, out.String())
	if v, ok := rep["repoRoot"]; !ok || v != nil {
		t.Fatalf("repoRoot = %v (want null)", v)
	}
	if repos, ok := rep["repos"].([]any); !ok || len(repos) != 0 {
		t.Fatalf("repos = %v", rep["repos"])
	}
}

func TestDebugDiffJSONDoesNotChangeTextMode(t *testing.T) {
	dir := newDebugRepo(t)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	t.Setenv("DIFFWALK_BASE", "")
	t.Setenv("DIFFWALK_COMPARE", "")
	code, plain, _ := runDebugIn(dir)
	if code != 0 {
		t.Fatalf("text mode code=%d", code)
	}
	if json.Valid([]byte(plain)) {
		t.Fatalf("text mode must not emit JSON: %s", plain)
	}
	for _, want := range []string{"repo root : ", "compare   : two-dot", "files     : 3", "scope     : master...feature/x (mr)", "comments  : 0"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("text mode missing %q:\n%s", want, plain)
		}
	}
	// Errors still go to stderr and exit 1 with --json.
	code, _, errs := runDebugIn(dir, "--json", "--compare", "bogus")
	if code != 1 || !strings.Contains(errs, "unknown compare mode") {
		t.Fatalf("json error: code=%d errs=%q", code, errs)
	}
}
