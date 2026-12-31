package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestCommentAddDryRunSingle(t *testing.T) {
	r := newCLIRepo(t)
	// Preview text names the target anchor and writes nothing.
	code, out, errs := r.run(t, "", "add", "--path", "a.txt", "--new", "2", "--as", "Claude", "--message", "hi", "--dry-run")
	if code != 0 {
		t.Fatalf("dry-run: code=%d stderr=%q out=%q", code, errs, out)
	}
	if out != "would add (a.txt new 2, open)\n" {
		t.Fatalf("dry-run text = %q", out)
	}
	// Deleted-line anchor renders old N.
	code, out, errs = r.run(t, "", "add", "--path", "a.txt", "--old", "2", "--as", "Claude", "--message", "hi", "--dry-run")
	if code != 0 || out != "would add (a.txt old 2, open)\n" {
		t.Fatalf("dry-run old: code=%d out=%q errs=%q", code, out, errs)
	}
	if code, jout, errs := r.run(t, "", "list", "--json"); code != 0 || !strings.Contains(jout, "[]") {
		t.Fatalf("list after dry-run not empty: code=%d out=%q errs=%q", code, jout, errs)
	}
	// JSON preview has the anchor/quote/blob and root message but no id, and
	// the comment is not persisted.
	code, out, errs = r.run(t, "", "add", "--path", "a.txt", "--new", "2", "--as", "Claude", "--message", "hi", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("dry-run json: code=%d stderr=%q", code, errs)
	}
	var preview cliComment
	if err := json.Unmarshal([]byte(out), &preview); err != nil {
		t.Fatalf("dry-run json: %v\n%s", err, out)
	}
	if preview.ID != "" || preview.Path != "a.txt" || preview.New != 2 || preview.Quote != "TWO" || preview.Blob == "" || preview.Author != "Claude" {
		t.Fatalf("preview = %+v", preview)
	}
	if len(preview.Messages) != 1 || preview.Messages[0].Seq != 1 || preview.Messages[0].Body != "hi" || preview.Messages[0].Author != "Claude" {
		t.Fatalf("preview messages = %+v", preview.Messages)
	}
	if preview.Resolved || preview.CreatedAt != "" || preview.UpdatedAt != "" || preview.Outdated || preview.OutdatedUnknown {
		t.Fatalf("preview should be unresolved/unpersisted: %+v", preview)
	}
	if !strings.Contains(out, `"id": ""`) {
		t.Fatalf("preview json should carry empty id: %s", out)
	}
	// A real add afterwards works, proving dry-run did not occupy the anchor.
	if code, out, errs := r.run(t, "", "add", "--path", "a.txt", "--new", "2", "--as", "Claude", "--message", "hi"); code != 0 || !strings.HasPrefix(out, "added ") {
		t.Fatalf("real add after dry-run: code=%d out=%q errs=%q", code, out, errs)
	}
	// Conflict with the now-existing comment: dry-run reports it and writes nothing.
	code, out, errs = r.run(t, "", "add", "--path", "a.txt", "--new", "2", "--as", "Claude", "--message", "again", "--dry-run")
	if code != 1 || out != "" || !strings.Contains(errs, "already has comment") {
		t.Fatalf("dry-run conflict: code=%d out=%q errs=%q", code, out, errs)
	}
}

func TestCommentAddDryRunBatch(t *testing.T) {
	r := newCLIRepo(t)
	stdin := `{"path":"a.txt","new":2,"message":"first"}
{"path":"a.txt","old":2,"message":"second"}
`
	code, out, errs := r.run(t, stdin, "add", "--stdin", "--as", "ann", "--dry-run")
	if code != 0 {
		t.Fatalf("batch dry-run: code=%d stderr=%q", code, errs)
	}
	want := "would add (a.txt new 2, open)\nwould add (a.txt old 2, open)\n"
	if out != want {
		t.Fatalf("batch dry-run text = %q, want %q", out, want)
	}
	// JSON batch follows input order and creates nothing.
	code, out, errs = r.run(t, stdin, "add", "--stdin", "--as", "ann", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("batch dry-run json: code=%d stderr=%q", code, errs)
	}
	var arr []cliComment
	if err := json.Unmarshal([]byte(out), &arr); err != nil || len(arr) != 2 {
		t.Fatalf("batch dry-run json = %v\n%s", err, out)
	}
	if arr[0].ID != "" || arr[0].Path != "a.txt" || arr[0].New != 2 || arr[0].Messages[0].Body != "first" ||
		arr[1].ID != "" || arr[1].Old != 2 || arr[1].Messages[0].Body != "second" {
		t.Fatalf("batch dry-run json rows = %+v", arr)
	}
	if code, jout, _ := r.run(t, "", "list", "--json"); code != 0 || !strings.Contains(jout, "[]") {
		t.Fatalf("list after batch dry-run not empty: %d %q", code, jout)
	}
	// Default --message applies to rows without a message in preview too.
	if code, out, errs := r.run(t, `{"path":"a.txt","new":2}`+"\n", "add", "--stdin", "--as", "ann", "--message", "default", "--dry-run", "--json"); code != 0 || !strings.Contains(out, `"body": "default"`) {
		t.Fatalf("batch dry-run default message: code=%d out=%q errs=%q", code, out, errs)
	}
}

func TestCommentAddDryRunValidationAndNoStore(t *testing.T) {
	r := newCLIRepo(t)
	// Validation failures behave like the real add and write nothing.
	cases := []struct {
		stdin string
		args  []string
		code  int
		want  string
	}{
		{"", []string{"add", "--path", "a.txt", "--new", "99", "--as", "Claude", "--message", "hi", "--dry-run"}, 1, "line new:99 is not in this file's diff"},
		{"", []string{"add", "--path", "nope.txt", "--new", "1", "--as", "Claude", "--message", "hi", "--dry-run"}, 1, "is not in the change set"},
		{"", []string{"add", "--path", "a.txt", "--new", "1", "--message", "hi", "--dry-run"}, 2, "--as <name> is required"},
		{`{"path":"a.txt","new":99,"message":"a"}` + "\n", []string{"add", "--stdin", "--as", "ann", "--dry-run"}, 1, "line new:99 is not in this file's diff"},
		{`{"path":"a.txt","new":1,"message":"a"}` + "\n" + `{"path":"a.txt","old":1,"message":"b"}` + "\n", []string{"add", "--stdin", "--as", "ann", "--dry-run"}, 2, "line 2: duplicate anchor"},
	}
	for _, c := range cases {
		code, out, errs := r.run(t, c.stdin, c.args...)
		if code != c.code || out != "" || !strings.Contains(errs, c.want) {
			t.Fatalf("%v stdin %q: code=%d (want %d) out=%q errs=%q", c.args, c.stdin, code, c.code, out, errs)
		}
	}
	// No database is created by a dry-run on a repo without one.
	entries, err := os.ReadDir(r.home)
	if err != nil || len(entries) != 0 {
		t.Fatalf("dry-run created store files: %v %v", entries, err)
	}
}

func TestCommentAddDryRunCompletion(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		var o, e strings.Builder
		cc := &completionCLI{stdout: &o, stderr: &e}
		if code := cc.run([]string{shell}); code != 0 {
			t.Fatalf("completion %s failed: %s", shell, e.String())
		}
		script := o.String()
		found := false
		for _, line := range strings.Split(script, "\n") {
			// Comment add lists --dry-run alongside --message and --stdin.
			if strings.Contains(line, "--message") && strings.Contains(line, "--stdin") && strings.Contains(line, "--dry-run") && strings.Contains(line, "--path") {
				found = true
			}
		}
		if !found {
			t.Fatalf("%s completion missing comment add --dry-run", shell)
		}
	}
}
