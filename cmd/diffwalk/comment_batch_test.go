package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCommentAddStdinBatch(t *testing.T) {
	r := newCLIRepo(t)
	// Two rows over two anchors of the same file: new:2 (changed) and
	// old:2 (removed line) are different anchors.
	stdin := `{"path":"a.txt","new":2,"message":"first"}
{"path":"a.txt","old":2,"message":"second"}

`
	code, out, errs := r.run(t, stdin, "add", "--stdin", "--as", "ann")
	if code != 0 {
		t.Fatalf("batch add: code=%d stderr=%q out=%q", code, errs, out)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "added ") || !strings.HasPrefix(lines[1], "added ") || !strings.Contains(lines[0], "a.txt") || !strings.Contains(lines[0], ", open)") {
		t.Fatalf("batch text out = %q", out)
	}
	// Both comments are visible in list --json.
	code, jout, errs := r.run(t, "", "list", "--json")
	if code != 0 {
		t.Fatalf("list: code=%d stderr=%q", code, errs)
	}
	var list []cliComment
	if err := json.Unmarshal([]byte(jout), &list); err != nil || len(list) != 2 {
		t.Fatalf("list json = %d comments (%v)\n%s", len(list), err, jout)
	}
	bodies := map[string]bool{}
	for _, c := range list {
		bodies[c.Messages[0].Body] = true
		if c.Author != "ann" || c.Resolved {
			t.Fatalf("comment = %+v", c)
		}
	}
	if !bodies["first"] || !bodies["second"] {
		t.Fatalf("bodies = %v", bodies)
	}
}

func TestCommentAddStdinBatchDefaultMessageAndJSON(t *testing.T) {
	r := newCLIRepo(t)
	// Rows without a message use --message as the default; --json prints an
	// array even for a single row.
	code, out, errs := r.run(t, `{"path":"a.txt","new":2}`+"\n", "add", "--stdin", "--as", "ann", "--message", "default body", "--json")
	if code != 0 {
		t.Fatalf("batch json: code=%d stderr=%q", code, errs)
	}
	var arr []cliComment
	if err := json.Unmarshal([]byte(out), &arr); err != nil || len(arr) != 1 {
		t.Fatalf("batch json = %v\n%s", err, out)
	}
	if arr[0].Messages[0].Body != "default body" || arr[0].Path != "a.txt" || arr[0].New != 2 {
		t.Fatalf("comment = %+v", arr[0])
	}
	// A row message wins over --message.
	code, out, errs = r.run(t, `{"path":"a.txt","old":2,"message":"row body"}`+"\n", "add", "--stdin", "--as", "ann", "--message", "ignored", "--json")
	if code != 0 {
		t.Fatalf("batch row msg: code=%d stderr=%q", code, errs)
	}
	arr = nil
	if err := json.Unmarshal([]byte(out), &arr); err != nil || len(arr) != 1 || arr[0].Messages[0].Body != "row body" {
		t.Fatalf("row-message json = %v %+v", err, arr)
	}
}

func TestCommentAddStdinBatchErrors(t *testing.T) {
	r := newCLIRepo(t)
	cases := []struct {
		stdin string
		args  []string
		code  int
		want  string
	}{
		{"", []string{"add", "--stdin", "--as", "ann"}, 2, "no comments on standard input"},
		{"\n  \n", []string{"add", "--stdin", "--as", "ann"}, 2, "no comments on standard input"},
		{"not json\n", []string{"add", "--stdin", "--as", "ann"}, 2, "line 1: invalid JSON"},
		{"{\"path\":\"a.txt\",\"new\":2}\n", []string{"add", "--stdin", "--as", "ann"}, 2, "line 1: message is required"},
		{"{\"path\":\"a.txt\",\"new\":0}\n", []string{"add", "--stdin", "--as", "ann", "--message", "x"}, 2, "line 1: new needs a positive line number"},
		{"{\"path\":\"a.txt\",\"new\":2,\"old\":2}\n", []string{"add", "--stdin", "--as", "ann", "--message", "x"}, 2, "line 1: need exactly one of new or old"},
		{"{\"new\":2}\n", []string{"add", "--stdin", "--as", "ann", "--message", "x"}, 2, "line 1: path is required"},
		{"{\"path\":\"a.txt\",\"new\":2}\n", []string{"add", "--stdin", "--as", "ann", "--message", "-"}, 2, "--stdin cannot be combined with --message -"},
		{"{\"path\":\"a.txt\",\"new\":2}\n", []string{"add", "--stdin", "--as", "ann", "--message", "x", "--new", "2"}, 2, "--stdin cannot be combined with --new or --old"},
		{"{\"path\":\"a.txt\",\"new\":2}\n", []string{"add", "--stdin", "--as", "ann", "--message", "x", "--old", "2"}, 2, "--stdin cannot be combined with --new or --old"},
		{"{\"path\":\"a.txt\",\"new\":2}\n", []string{"add", "--stdin", "--as", "ann", "--message", "x", "--path", "a.txt"}, 2, "--stdin cannot be combined with --path"},
		// Two rows with the same anchor: rejected before writing anything.
		{"{\"path\":\"a.txt\",\"new\":2,\"message\":\"a\"}\n{\"path\":\"a.txt\",\"new\":2,\"message\":\"b\"}\n", []string{"add", "--stdin", "--as", "ann"}, 2, "line 2: duplicate anchor"},
		// A blank message that was explicitly written is an error, not a
		// silent fallback to --message.
		{"{\"path\":\"a.txt\",\"new\":2,\"message\":\"   \"}\n", []string{"add", "--stdin", "--as", "ann", "--message", "default"}, 2, "line 1: message is empty"},
	}
	for _, c := range cases {
		code, out, errs := r.run(t, c.stdin, c.args...)
		if code != c.code || !strings.Contains(errs, c.want) {
			t.Fatalf("args %v stdin %q: code=%d (want %d) stderr=%q", c.args, c.stdin, code, c.code, errs)
		}
		_ = out
	}
	// None of the rejected batches wrote anything.
	code, jout, _ := r.run(t, "", "list", "--json")
	if code != 0 || strings.TrimSpace(jout) != "[]" {
		t.Fatalf("rejected batches wrote comments: %s", jout)
	}
	// A row whose path is not changed fails the whole batch (nothing written).
	code, _, errs := r.run(t, `{"path":"a.txt","new":2,"message":"ok"}`+"\n"+`{"path":"missing.txt","new":1,"message":"bad"}`+"\n", "add", "--stdin", "--as", "ann")
	if code != 1 || !strings.Contains(errs, "missing.txt") {
		t.Fatalf("missing path row: code=%d stderr=%q", code, errs)
	}
	code, jout, _ = r.run(t, "", "list", "--json")
	if code != 0 || strings.TrimSpace(jout) != "[]" {
		t.Fatalf("partial batch was written: %s", jout)
	}
}

// A context line carries both old and new anchors; a new-side row and an
// old-side row that resolve to the same context line are the same anchor and
// must be rejected as a duplicate.
func TestCommentAddStdinBatchContextLineDuplicate(t *testing.T) {
	r := newCLIRepo(t)
	// a.txt: base "one\ntwo\n", feature "one\nTWO\n" -> line 1 is a
	// context line with old=1 and new=1.
	stdin := `{"path":"a.txt","new":1,"message":"a"}
{"path":"a.txt","old":1,"message":"b"}
`
	code, out, errs := r.run(t, stdin, "add", "--stdin", "--as", "ann")
	if code != 2 || !strings.Contains(errs, "line 2: duplicate anchor") {
		t.Fatalf("context duplicate: code=%d out=%q errs=%q", code, out, errs)
	}
	_, jout, _ := r.run(t, "", "list", "--json")
	if strings.TrimSpace(jout) != "[]" {
		t.Fatalf("duplicate batch wrote comments: %s", jout)
	}
}

func TestCommentAddStdinBatchConflictAbortsWholeBatch(t *testing.T) {
	r := newCLIRepo(t)
	// Seed a comment on a.txt new:2, then submit a batch where the first row
	// is free and the second conflicts: the first must not be created.
	id := r.seedComment(t, "existing")
	stdin := `{"path":"a.txt","old":2,"message":"would be fine"}
{"path":"a.txt","new":2,"message":"conflict"}
`
	code, out, errs := r.run(t, stdin, "add", "--stdin", "--as", "ann")
	if code != 1 || !strings.Contains(errs, "line 2:") || !strings.Contains(errs, id) {
		t.Fatalf("conflict: code=%d out=%q stderr=%q", code, out, errs)
	}
	code, jout, _ := r.run(t, "", "list", "--json")
	var list []cliComment
	if err := json.Unmarshal([]byte(jout), &list); err != nil || code != 0 || len(list) != 1 || list[0].ID != id {
		t.Fatalf("list after conflict = %+v (%s)", list, jout)
	}
}
