package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// newReadonlyRepo builds a repo with one changed file and an empty
// DIFFWALK_HOME, so the store does not exist yet.
func newReadonlyRepo(t *testing.T) cliRepo {
	t.Helper()
	r := newCLIRepo(t)
	// newCLIRepo's home starts empty; make sure nothing has been created.
	if entries, err := os.ReadDir(r.home); err != nil || len(entries) != 0 {
		t.Fatalf("fresh home not empty: %v %v", entries, err)
	}
	return r
}

func assertNoDB(t *testing.T, home string, when string) {
	t.Helper()
	if entries, err := os.ReadDir(home); err != nil {
		t.Fatalf("%s: read home: %v", when, err)
	} else if len(entries) != 0 {
		t.Fatalf("%s: home not empty: %v", when, entries)
	}
	if _, err := os.Stat(filepath.Join(home, "diffwalk.db")); !os.IsNotExist(err) {
		t.Fatalf("%s: database created: %v", when, err)
	}
}

func TestCommentReadOnlyCommandsDoNotCreateDB(t *testing.T) {
	r := newReadonlyRepo(t)
	// Read-only commands on a fresh home: exit 0 with empty output, no files.
	checks := []struct {
		args []string
		want string
	}{
		{[]string{"list"}, "no comments"},
		{[]string{"list", "--json"}, "[]"},
		{[]string{"list", "--count"}, "0"},
		{[]string{"summary"}, "0"},
		{[]string{"summary", "--json"}, `"total": 0`},
		{[]string{"export"}, "comments: 0"},
		{[]string{"scopes"}, "no stored scopes"},
		{[]string{"scopes", "--json"}, "[]"},
		{[]string{"scopes", "--empty", "--json"}, "[]"},
	}
	for _, ck := range checks {
		code, out, errs := r.run(t, "", ck.args...)
		if code != 0 {
			t.Fatalf("%v: code=%d stderr=%q", ck.args, code, errs)
		}
		if !strings.Contains(out, ck.want) {
			t.Fatalf("%v: out=%q want %q", ck.args, out, ck.want)
		}
		assertNoDB(t, r.home, strings.Join(ck.args, " "))
	}
	// show on a missing id: exit 1 naming it, no DB created.
	code, _, errs := r.run(t, "", "show", "cnotexist")
	if code != 1 || !strings.Contains(errs, "not found") {
		t.Fatalf("show missing: code=%d stderr=%q", code, errs)
	}
	assertNoDB(t, r.home, "show")
	// Dry-run previews of write commands: exit 1 (comments not found), no DB.
	for _, args := range [][]string{
		{"delete", "cnotexist", "--as", "Claude", "--dry-run"},
		{"resolve", "cnotexist", "--as", "Claude", "--dry-run"},
		{"reopen", "cnotexist", "--as", "Claude", "--dry-run"},
		{"resolve", "--all", "--as", "Claude", "--dry-run"},
		{"reopen", "--all", "--as", "Claude", "--dry-run"},
		{"delete", "--all", "--as", "Claude", "--dry-run"},
	} {
		code, out, errs := r.run(t, "", args...)
		want := 1
		if len(args) >= 2 && args[1] == "--all" {
			want = 0 // empty scope: "no open comments"/"no comments"
		}
		if code != want || (want == 0 && out == "") || (want == 1 && errs == "") {
			t.Fatalf("%v: code=%d out=%q stderr=%q", args, code, out, errs)
		}
		assertNoDB(t, r.home, strings.Join(args, " "))
	}
	// send --dry-run on a fresh home with no comments: no DB.
	code, _, errs = r.run(t, "", "send", "--to", "nobody", "--dry-run")
	if code == 0 || errs == "" {
		t.Fatalf("send dry-run: code=%d stderr=%q", code, errs)
	}
	assertNoDB(t, r.home, "send --dry-run")
}

func TestCommentReadOnlyExistingDBUnchanged(t *testing.T) {
	r := newReadonlyRepo(t)
	// A write creates the DB; then reads return the same data and never
	// change the file's row content.
	if code, _, errs := r.run(t, "", "add", "--path", "a.txt", "--new", "2", "--as", "ann", "--message", "hi"); code != 0 {
		t.Fatalf("add: code=%d stderr=%q", code, errs)
	}
	dbPath := filepath.Join(r.home, "diffwalk.db")
	if _, err := os.Stat(dbPath); err != nil {
		t.Fatalf("write did not create the database: %v", err)
	}
	before, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	code, out, errs := r.run(t, "", "list", "--json")
	if code != 0 {
		t.Fatalf("list: code=%d stderr=%q", code, errs)
	}
	var items []cliComment
	if err := json.Unmarshal([]byte(out), &items); err != nil || len(items) != 1 || items[0].Quote == "" {
		t.Fatalf("list json: %v %+v", err, items)
	}
	code, out, _ = r.run(t, "", "summary")
	if code != 0 || !strings.Contains(out, "1") {
		t.Fatalf("summary: code=%d out=%q", code, out)
	}
	code, out, _ = r.run(t, "", "scopes", "--json")
	if code != 0 || !strings.Contains(out, "master...feature/x") {
		t.Fatalf("scopes: code=%d out=%q", code, out)
	}
	after, err := os.ReadFile(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatalf("read-only commands modified the database file")
	}
}

func TestCommentWriteCommandsStillCreateDB(t *testing.T) {
	// resolve --dry-run of an existing comment must also not write; non-dry
	// run writes. Use a fresh repo each time.
	r := newReadonlyRepo(t)
	if code, _, errs := r.run(t, "", "add", "--path", "a.txt", "--new", "2", "--as", "ann", "--message", "root"); code != 0 {
		t.Fatalf("add: code=%d stderr=%q", code, errs)
	}
	_, listOut, _ := r.run(t, "", "list", "--json")
	var items []cliComment
	if err := json.Unmarshal([]byte(listOut), &items); err != nil || len(items) != 1 {
		t.Fatalf("list: %v %s", err, listOut)
	}
	id := items[0].ID
	// Dry-run resolve keeps the comment open.
	if code, out, errs := r.run(t, "", "resolve", id, "--as", "Claude", "--dry-run"); code != 0 || !strings.Contains(out, "would be resolved") {
		t.Fatalf("resolve dry-run: code=%d out=%q stderr=%q", code, out, errs)
	}
	if code, out, _ := r.run(t, "", "list", "--status", "open", "--json"); code != 0 || !strings.Contains(out, id) {
		t.Fatalf("dry-run resolved the comment: code=%d out=%q", code, out)
	}
	// Real resolve writes.
	if code, _, errs := r.run(t, "", "resolve", id, "--as", "Claude"); code != 0 {
		t.Fatalf("resolve: code=%d stderr=%q", code, errs)
	}
	if code, out, _ := r.run(t, "", "list", "--status", "resolved", "--json"); code != 0 || !strings.Contains(out, id) {
		t.Fatalf("after resolve: code=%d out=%q", code, out)
	}
}

func TestCommentScopesPruneDryRun(t *testing.T) {
	r := newReadonlyRepo(t)
	// --prune --dry-run is a preview: read-only, creates nothing.
	code, out, errs := r.run(t, "", "scopes", "--prune", "--as", "Claude", "--dry-run")
	if code != 0 || !strings.Contains(out, "no empty scopes") {
		t.Fatalf("prune dry-run: code=%d out=%q stderr=%q", code, out, errs)
	}
	assertNoDB(t, r.home, "scopes --prune --dry-run")
}

func TestCommentReadOnlyNoSidecarFiles(t *testing.T) {
	r := newReadonlyRepo(t)
	if code, _, errs := r.run(t, "", "add", "--path", "a.txt", "--new", "2", "--as", "ann", "--message", "hi"); code != 0 {
		t.Fatalf("add: code=%d stderr=%q", code, errs)
	}
	// Drop any leftover WAL sidecars so the database is fully checkpointed;
	// read-only commands must not recreate them.
	os.Remove(filepath.Join(r.home, "diffwalk.db-wal"))
	os.Remove(filepath.Join(r.home, "diffwalk.db-shm"))
	for _, args := range [][]string{{"list", "--json"}, {"summary"}, {"scopes", "--json"}, {"export"}} {
		if code, _, errs := r.run(t, "", args...); code != 0 {
			t.Fatalf("%v: code=%d stderr=%q", args, code, errs)
		}
	}
	for _, side := range []string{"diffwalk.db-wal", "diffwalk.db-shm"} {
		if _, err := os.Stat(filepath.Join(r.home, side)); !os.IsNotExist(err) {
			t.Fatalf("read-only commands created %s: %v", side, err)
		}
	}
}

func TestCommentReadOnlyCorruptDBReportsError(t *testing.T) {
	r := newReadonlyRepo(t)
	if err := os.WriteFile(filepath.Join(r.home, "diffwalk.db"), []byte("not a database\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"list"}, {"summary"}, {"export"}, {"scopes"}} {
		code, _, errs := r.run(t, "", args...)
		if code != 1 || errs == "" {
			t.Fatalf("%v on corrupt db: code=%d stderr=%q", args, code, errs)
		}
	}
}
