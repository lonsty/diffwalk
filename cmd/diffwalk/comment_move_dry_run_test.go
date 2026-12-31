package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCommentMoveDryRunSingle(t *testing.T) {
	r, one, _ := moveBatchRepo(t)
	// Preview text names the comment at its current anchor and leaves the
	// anchor untouched.
	code, out, errs := r.run(t, "", "move", one, "--path", "d.txt", "--old", "3", "--as", "Claude", "--dry-run")
	if code != 0 {
		t.Fatalf("dry-run: code=%d stderr=%q out=%q", code, errs, out)
	}
	want := "would move " + one + " (a.txt new 2)\n"
	if out != want {
		t.Fatalf("dry-run text = %q, want %q", out, want)
	}
	_, js, _ := r.run(t, "", "show", one, "--json")
	var got cliComment
	if err := json.Unmarshal([]byte(js), &got); err != nil || got.Path != "a.txt" || got.New != 2 || got.Quote != "TWO" {
		t.Fatalf("comment changed by dry-run: %+v %v", got, err)
	}
	// JSON preview prints the original comment object.
	code, out, errs = r.run(t, "", "move", one, "--path", "d.txt", "--old", "3", "--as", "Claude", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("dry-run json: code=%d stderr=%q", code, errs)
	}
	var obj cliComment
	if err := json.Unmarshal([]byte(out), &obj); err != nil || obj.ID != one || obj.Path != "a.txt" || obj.New != 2 || obj.Quote != "TWO" {
		t.Fatalf("dry-run json = %+v (%v)\n%s", obj, err, out)
	}
	// A real move afterwards still works, proving dry-run did not consume the target.
	if code, out, errs := r.run(t, "", "move", one, "--path", "d.txt", "--old", "3", "--as", "Claude"); code != 0 || !strings.HasPrefix(out, "moved ") {
		t.Fatalf("real move after dry-run: code=%d out=%q errs=%q", code, out, errs)
	}
}

func TestCommentMoveDryRunValidation(t *testing.T) {
	r, one, two := moveBatchRepo(t)
	// Conflict: moving one onto the anchor already held by two fails in dry-run too.
	code, out, errs := r.run(t, "", "move", one, "--path", "d.txt", "--old", "1", "--as", "Claude", "--dry-run")
	if code != 1 || out != "" || !strings.Contains(errs, "comment "+two) {
		t.Fatalf("conflict: code=%d out=%q errs=%q", code, out, errs)
	}
	// Unknown id, missing actor, bad target line: same failures as a real move.
	cases := []struct {
		args []string
		code int
		want string
	}{
		{[]string{"move", "cmissing1", "--path", "a.txt", "--new", "1", "--as", "Claude", "--dry-run"}, 1, "not found"},
		{[]string{"move", one, "--path", "a.txt", "--new", "1"}, 2, "--as <name> is required"},
		{[]string{"move", one, "--path", "a.txt", "--new", "99", "--as", "Claude", "--dry-run"}, 1, "line new:99 is not in this file's diff"},
	}
	for _, c := range cases {
		code, out, errs := r.run(t, "", c.args...)
		if code != c.code || out != "" || !strings.Contains(errs, c.want) {
			t.Fatalf("%v: code=%d (want %d) out=%q errs=%q", c.args, code, c.code, out, errs)
		}
	}
	// Nothing moved.
	_, js, _ := r.run(t, "", "show", one, "--json")
	var got cliComment
	if err := json.Unmarshal([]byte(js), &got); err != nil || got.Path != "a.txt" || got.New != 2 {
		t.Fatalf("one changed: %+v %v", got, err)
	}
}

func TestCommentMoveDryRunBatch(t *testing.T) {
	r, one, two := moveBatchRepo(t)
	stdin := `{"id":"` + two + `","path":"a.txt","old":2}
{"id":"` + one + `","path":"a.txt","old":1}
`
	code, out, errs := r.run(t, stdin, "move", "--stdin", "--as", "Claude", "--dry-run")
	if code != 0 {
		t.Fatalf("batch dry-run: code=%d stderr=%q", code, errs)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 2 || lines[0] != "would move "+two+" (d.txt old 1)" || lines[1] != "would move "+one+" (a.txt new 2)" {
		t.Fatalf("batch dry-run lines = %q", lines)
	}
	// JSON batch follows input order and keeps the old anchors.
	code, out, errs = r.run(t, stdin, "move", "--stdin", "--as", "Claude", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("batch dry-run json: code=%d stderr=%q", code, errs)
	}
	var arr []cliComment
	if err := json.Unmarshal([]byte(out), &arr); err != nil || len(arr) != 2 {
		t.Fatalf("batch dry-run json = %v\n%s", err, out)
	}
	if arr[0].ID != two || arr[0].Path != "d.txt" || arr[0].Old != 1 || arr[1].ID != one || arr[1].Path != "a.txt" || arr[1].New != 2 {
		t.Fatalf("batch dry-run json order/anchors = %+v", arr)
	}
	// No writes: both comments keep their original anchors.
	for _, c := range []struct {
		id, path string
		old, nw  int
	}{{one, "a.txt", 0, 2}, {two, "d.txt", 1, 0}} {
		_, js, _ := r.run(t, "", "show", c.id, "--json")
		var got cliComment
		if err := json.Unmarshal([]byte(js), &got); err != nil || got.Path != c.path || got.Old != c.old || got.New != c.nw {
			t.Fatalf("%s changed by dry-run: %+v %v", c.id, got, err)
		}
	}
	// Two rows targeting the same anchor are rejected as a duplicate before
	// any write (exit 2).
	dup := `{"id":"` + one + `","path":"a.txt","old":2}
{"id":"` + two + `","path":"a.txt","old":2}
`
	if code, out, errs := r.run(t, dup, "move", "--stdin", "--as", "Claude", "--dry-run"); code != 2 || out != "" || !strings.Contains(errs, "line 2: duplicate anchor a.txt old 2") {
		t.Fatalf("batch dry-run duplicate: code=%d out=%q errs=%q", code, out, errs)
	}
	// Anchor conflict against an existing comment: exit 1 and nothing written.
	bad := `{"id":"` + one + `","path":"d.txt","old":1}` + "\n"
	if code, out, errs := r.run(t, bad, "move", "--stdin", "--as", "Claude", "--dry-run"); code != 1 || out != "" || !strings.Contains(errs, "comment "+two) {
		t.Fatalf("batch dry-run conflict: code=%d out=%q errs=%q", code, out, errs)
	}
	unknown := `{"id":"cmissing1","path":"a.txt","new":1}` + "\n"
	if code, out, errs := r.run(t, unknown, "move", "--stdin", "--as", "Claude", "--dry-run"); code != 1 || out != "" || !strings.Contains(errs, "line 1: comment \"cmissing1\" not found") {
		t.Fatalf("batch dry-run unknown: code=%d out=%q errs=%q", code, out, errs)
	}
	for _, c := range []struct {
		id, path string
		old, nw  int
	}{{one, "a.txt", 0, 2}, {two, "d.txt", 1, 0}} {
		_, js, _ := r.run(t, "", "show", c.id, "--json")
		var got cliComment
		if err := json.Unmarshal([]byte(js), &got); err != nil || got.Path != c.path || got.Old != c.old || got.New != c.nw {
			t.Fatalf("%s changed by failed dry-run: %+v %v", c.id, got, err)
		}
	}
}

func TestCommentMoveDryRunReadOnlyDoesNotCreateStore(t *testing.T) {
	// A repository with no database yet: dry-run must fail like a real move
	// (comment not found) and must not create diffwalk.db.
	r := newCLIRepo(t)
	code, out, errs := r.run(t, "", "move", "cmissing1", "--path", "a.txt", "--new", "1", "--as", "Claude", "--dry-run")
	if code != 1 || out != "" || !strings.Contains(errs, "not found") {
		t.Fatalf("dry-run missing store: code=%d out=%q errs=%q", code, out, errs)
	}
	if entries, err := os.ReadDir(r.home); err != nil || len(entries) != 0 {
		t.Fatalf("dry-run created store files: %v %v", entries, err)
	}
	if _, err := os.Stat(filepath.Join(r.home, "diffwalk.db")); !os.IsNotExist(err) {
		t.Fatalf("dry-run created diffwalk.db: %v", err)
	}
}

func TestCommentMoveDryRunCompletion(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		var o, e strings.Builder
		cc := &completionCLI{stdout: &o, stderr: &e}
		if code := cc.run([]string{shell}); code != 0 {
			t.Fatalf("completion %s failed: %s", shell, e.String())
		}
		script := o.String()
		found := false
		for _, line := range strings.Split(script, "\n") {
			if strings.Contains(line, "move") && strings.Contains(line, "--dry-run") && strings.Contains(line, "--stdin") {
				found = true
			}
		}
		if !found {
			t.Fatalf("%s completion missing comment move --dry-run", shell)
		}
	}
}

func TestCommentMoveDryRunJSONMatchesShowOutdated(t *testing.T) {
	r, one, two := moveBatchRepo(t)
	// Rewrite the head line so comment one's saved quote no longer matches:
	// show --json reports it outdated.
	if err := os.WriteFile(filepath.Join(r.dir, "a.txt"), []byte("one\nTHREE\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, js, _ := r.run(t, "", "show", one, "--json")
	var shown cliComment
	if err := json.Unmarshal([]byte(js), &shown); err != nil || !shown.Outdated {
		t.Fatalf("show json should report outdated: %+v (%v)", shown, err)
	}
	// Single dry-run JSON agrees with show --json on the outdated state while
	// keeping the old anchor.
	code, out, errs := r.run(t, "", "move", one, "--path", "a.txt", "--old", "2", "--as", "Claude", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("dry-run json: code=%d stderr=%q", code, errs)
	}
	var preview cliComment
	if err := json.Unmarshal([]byte(out), &preview); err != nil || !preview.Outdated || preview.Path != "a.txt" || preview.New != 2 {
		t.Fatalf("dry-run json = %+v (%v), show = %+v", preview, err, shown)
	}
	// Batch dry-run JSON reports each comment's outdated state the same way.
	stdin := `{"id":"` + one + `","path":"a.txt","old":2}` + "\n" + `{"id":"` + two + `","path":"a.txt","old":1}` + "\n"
	code, out, errs = r.run(t, stdin, "move", "--stdin", "--as", "Claude", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("batch dry-run json: code=%d stderr=%q", code, errs)
	}
	var arr []cliComment
	if err := json.Unmarshal([]byte(out), &arr); err != nil || len(arr) != 2 {
		t.Fatalf("batch dry-run json = %v\n%s", err, out)
	}
	if arr[0].ID != one || !arr[0].Outdated || arr[0].Path != "a.txt" || arr[0].New != 2 {
		t.Fatalf("batch dry-run one = %+v", arr[0])
	}
	_, js2, _ := r.run(t, "", "show", two, "--json")
	var shownTwo cliComment
	if err := json.Unmarshal([]byte(js2), &shownTwo); err != nil {
		t.Fatal(err)
	}
	if arr[1].ID != two || arr[1].Outdated != shownTwo.Outdated || arr[1].Path != "d.txt" || arr[1].Old != 1 {
		t.Fatalf("batch dry-run two = %+v, show = %+v", arr[1], shownTwo)
	}
}
