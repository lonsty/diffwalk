package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lonsty/diffwalk/internal/store"
)

func runDoctor(t *testing.T, dir string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	c := &doctorCLI{stdout: &out, stderr: &errb, dir: dir}
	code := c.run(args)
	return code, out.String(), errb.String()
}

func doctorRepo(t *testing.T) (string, string) {
	t.Helper()
	home := t.TempDir()
	cfg := t.TempDir()
	t.Setenv("DIFFWALK_HOME", home)
	t.Setenv("XDG_CONFIG_HOME", cfg)
	for _, k := range doctorEnvVars {
		if k != "NO_COLOR" && k != "DIFFWALK_HOME" {
			t.Setenv(k, "")
		}
	}
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q", "-b", "master")
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("x\n"), 0o644)
	run("add", "-A")
	run("commit", "-qm", "base")
	return dir, home
}

func TestDoctorTextAndJSON(t *testing.T) {
	dir, home := doctorRepo(t)
	code, out, errs := runDoctor(t, dir)
	if code != 0 {
		t.Fatalf("doctor: code=%d stderr=%q\n%s", code, errs, out)
	}
	names := []string{"version", "git", "delta", "repo", "ignore", "store", "bookmarks", "claude", "env", "config", "history"}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != len(names) {
		t.Fatalf("lines = %d: %q", len(lines), out)
	}
	for i, n := range names {
		if !strings.HasPrefix(lines[i], n+" ") {
			t.Fatalf("line %d = %q, want %s first", i, lines[i], n)
		}
	}
	if !strings.Contains(out, "repo") || !strings.Contains(lines[3], "ok") || !strings.Contains(lines[3], "branch master") {
		t.Fatalf("repo line = %q", lines[3])
	}
	if !strings.Contains(lines[5], "not created yet") {
		t.Fatalf("store line = %q", lines[5])
	}
	if !strings.Contains(lines[6], "ok") || !strings.Contains(lines[6], "not created yet") {
		t.Fatalf("bookmarks line = %q", lines[6])
	}
	// Read-only: the fresh home is still empty after doctor.
	if entries, _ := os.ReadDir(home); len(entries) != 0 {
		t.Fatalf("doctor wrote into DIFFWALK_HOME: %v", entries)
	}
	// JSON shape and order.
	code, out, errs = runDoctor(t, dir, "--json")
	if code != 0 {
		t.Fatalf("doctor --json: code=%d stderr=%q", code, errs)
	}
	var rep doctorReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	if !rep.OK || len(rep.Checks) != len(names) {
		t.Fatalf("report = %+v", rep)
	}
	for i, n := range names {
		if rep.Checks[i].Name != n || rep.Checks[i].Status == "" || rep.Checks[i].Detail == "" {
			t.Fatalf("check %d = %+v", i, rep.Checks[i])
		}
	}
	if rep.Checks[5].Status != "ok" || !strings.Contains(rep.Checks[5].Detail, "not created yet") {
		t.Fatalf("store check = %+v", rep.Checks[5])
	}
	if _, err := os.Stat(filepath.Join(home, "diffwalk.db")); !os.IsNotExist(err) {
		t.Fatalf("doctor --json created the database: %v", err)
	}
}

func TestDoctorEnvWarningsAndFailures(t *testing.T) {
	dir, _ := doctorRepo(t)
	// Non-repo directory: repo warns, exit 0 (unless git missing).
	nonRepo := t.TempDir()
	code, out, _ := runDoctor(t, nonRepo)
	if code != 0 || !strings.Contains(out, "warn") || !strings.Contains(out, "repository picker") {
		t.Fatalf("non-repo: code=%d\n%s", code, out)
	}
	// Missing delta: warn (simulated by a PATH with only git).
	bin := t.TempDir()
	gitPath, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git not in PATH")
	}
	if err := os.Symlink(gitPath, filepath.Join(bin, "git")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	code, out, errs := runDoctor(t, dir)
	if code != 0 || errs != "" {
		t.Fatalf("no-delta: code=%d stderr=%q\n%s", code, errs, out)
	}
	if !strings.Contains(out, "delta") || !strings.Contains(out, "not found in PATH") {
		t.Fatalf("expected delta warn:\n%s", out)
	}
	// Missing git: fail, exit 1.
	empty := t.TempDir()
	t.Setenv("PATH", empty)
	code, out, _ = runDoctor(t, dir)
	if code != 1 || !strings.Contains(out, "git") || !strings.Contains(out, "fail") {
		t.Fatalf("no-git: code=%d\n%s", code, out)
	}
	code, js, _ := runDoctor(t, dir, "--json")
	var rep doctorReport
	if err := json.Unmarshal([]byte(js), &rep); err != nil || code != 1 || rep.OK {
		t.Fatalf("no-git json: code=%d ok=%v err=%v", code, rep.OK, err)
	}
}

func TestDoctorIgnoreConfigAndEnvAndUsage(t *testing.T) {
	dir, _ := doctorRepo(t)
	// Unreadable ignore config fails.
	cfgDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfgDir)
	ignoreDir := filepath.Join(cfgDir, "diffwalk")
	if err := os.MkdirAll(ignoreDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// A directory at the ignore path is unreadable as a file.
	if err := os.MkdirAll(filepath.Join(ignoreDir, "ignore"), 0o755); err != nil {
		t.Fatal(err)
	}
	code, out, _ := runDoctor(t, dir)
	if code != 1 || !strings.Contains(out, "ignore") || !strings.Contains(out, "fail") {
		t.Fatalf("bad ignore config: code=%d\n%s", code, out)
	}
	// Env overrides are reported.
	t.Setenv("DIFFWALK_THEME", "dark")
	t.Setenv("DIFFWALK_COMPARE", "three-dot")
	code, out, _ = runDoctor(t, dir)
	if !strings.Contains(out, "DIFFWALK_THEME=dark") || !strings.Contains(out, "DIFFWALK_COMPARE=three-dot") {
		t.Fatalf("env check missing overrides:\n%s", out)
	}
	// Usage errors and help.
	if code, _, errs := runDoctor(t, dir, "extra"); code != 2 || !strings.Contains(errs, "usage:") {
		t.Fatalf("extra arg: code=%d stderr=%q", code, errs)
	}
	if code, out, _ := runDoctor(t, dir, "help"); code != 0 || !strings.Contains(out, "usage:") {
		t.Fatalf("help: code=%d out=%q", code, out)
	}
	if code, out, _ := runDoctor(t, dir, "--help"); code != 0 || !strings.Contains(out, "usage:") {
		t.Fatalf("--help: code=%d out=%q", code, out)
	}
}

func TestDoctorStoreCorruptAndUnbornAndEnv(t *testing.T) {
	dir, home := doctorRepo(t)
	// Corrupt database file: store must fail (OpenReadOnly is lazy on its own).
	dbPath := filepath.Join(home, "diffwalk.db")
	if err := os.WriteFile(dbPath, []byte("not a sqlite database at all\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ := runDoctor(t, dir)
	if code != 1 || !strings.Contains(out, "store") || !strings.Contains(out, "fail") {
		t.Fatalf("corrupt store: code=%d\n%s", code, out)
	}
	if err := os.Remove(dbPath); err != nil {
		t.Fatal(err)
	}
	// Unborn branch in a fresh repository shows the symbolic branch name.
	unborn := t.TempDir()
	cmd := exec.Command("git", "init", "-q", "-b", "trunk")
	cmd.Dir = unborn
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	code, out, _ = runDoctor(t, unborn)
	if code != 0 || !strings.Contains(out, "branch trunk (unborn)") {
		t.Fatalf("unborn repo: code=%d\n%s", code, out)
	}
	// Plugin env vars are reported.
	t.Setenv("DIFFWALK_PANE_SIZE", "60%")
	t.Setenv("DIFFWALK_PLUGIN_NEW", "1")
	code, out, _ = runDoctor(t, dir)
	if !strings.Contains(out, "DIFFWALK_PANE_SIZE=60%") || !strings.Contains(out, "DIFFWALK_PLUGIN_NEW=1") {
		t.Fatalf("env check missing plugin overrides:\n%s", out)
	}
	// The claude hint names the real subcommands.
	code, js, _ := runDoctor(t, dir, "--json")
	var rep doctorReport
	if err := json.Unmarshal([]byte(js), &rep); err != nil {
		t.Fatal(err)
	}
	for _, ch := range rep.Checks {
		if ch.Name == "claude" && strings.Contains(ch.Detail, "sessions --send") {
			t.Fatalf("claude hint misleading: %q", ch.Detail)
		}
	}
	_ = code
}

func TestDoctorEmptyIgnorePathWarns(t *testing.T) {
	dir, _ := doctorRepo(t)
	// IgnoreConfigPath returns "" when both HOME and XDG_CONFIG_HOME are unset.
	t.Setenv("HOME", "")
	t.Setenv("XDG_CONFIG_HOME", "")
	code, out, _ := runDoctor(t, dir)
	if !strings.Contains(out, "ignore") || !strings.Contains(out, "cannot resolve") {
		t.Fatalf("empty ignore path should warn, got:\n%s", out)
	}
	_ = code
}

// TestDoctorStoreTablesAndBookmarks guards the store table completeness
// warning (old schema) and the bookmarks check's per-repo counts.
func TestDoctorStoreTablesAndBookmarks(t *testing.T) {
	dir, home := doctorRepo(t)
	// Create a store with bookmarks in this repo.
	t.Setenv("DIFFWALK_HOME", home)
	repo, err := discoverIn(dir)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	scope := "master...feature/x"
	if err := db.SetBookmark(scope, "two-dot", "mr", "b", "a.txt", "n:1", true); err != nil {
		t.Fatal(err)
	}
	if err := db.SetBookmark(scope, "two-dot", "mr", "b", "a.txt", "n:2", true); err != nil {
		t.Fatal(err)
	}
	if err := db.SetBookmark("other...scope", "two-dot", "mr", "b", "b.txt", "n:1", true); err != nil {
		t.Fatal(err)
	}
	db.Close()
	code, out, errs := runDoctor(t, dir, "--json")
	if code != 0 {
		t.Fatalf("doctor with bookmarks: code=%d stderr=%q\n%s", code, errs, out)
	}
	var rep doctorReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	var storeChk, bookChk doctorCheck
	for _, ch := range rep.Checks {
		switch ch.Name {
		case "store":
			storeChk = ch
		case "bookmarks":
			bookChk = ch
		}
	}
	if storeChk.Status != "ok" || !strings.Contains(storeChk.Detail, "tables: 6/6") {
		t.Fatalf("store check = %+v", storeChk)
	}
	if bookChk.Status != "ok" || !strings.Contains(bookChk.Detail, "3 bookmarks in 2 scopes") {
		t.Fatalf("bookmarks check = %+v", bookChk)
	}
	// Old schema missing the bookmarks table warns on store and reports none
	// for bookmarks without creating anything.
	raw, err := sql.Open("sqlite", "file:"+filepath.Join(home, "diffwalk.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec("DROP TABLE bookmarks"); err != nil {
		t.Fatal(err)
	}
	raw.Close()
	code, out, _ = runDoctor(t, dir, "--json")
	if code != 0 {
		t.Fatalf("doctor old schema: code=%d\n%s", code, out)
	}
	rep = doctorReport{}
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("json: %v", err)
	}
	for _, ch := range rep.Checks {
		if ch.Name == "store" {
			if ch.Status != "warn" || !strings.Contains(ch.Detail, "missing: bookmarks") {
				t.Fatalf("old schema store = %+v", ch)
			}
		}
		if ch.Name == "bookmarks" && (ch.Status != "warn" || !strings.Contains(ch.Detail, "missing bookmarks table")) {
			t.Fatalf("old schema bookmarks = %+v", ch)
		}
	}
}
