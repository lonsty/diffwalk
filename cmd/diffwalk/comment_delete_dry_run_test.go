package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestCommentDeleteSeqDryRun(t *testing.T) {
	r := newCLIRepo(t)
	id := seedDeleteThread(t, r, "root note", 3) // messages seq 1..4
	// Preview text reports the remaining message count and leaves the thread alone.
	code, out, errs := r.run(t, "", "delete", id, "--seq", "2", "--as", "Claude", "--dry-run")
	if code != 0 {
		t.Fatalf("seq dry-run: code=%d stderr=%q out=%q", code, errs, out)
	}
	want := id + " message 2 would be deleted by Claude (3 messages)\n"
	if out != want {
		t.Fatalf("seq dry-run text = %q, want %q", out, want)
	}
	if ids := listIDsAt(t, r); len(ids) != 1 || ids[0] != id {
		t.Fatalf("thread changed by dry-run: %v", ids)
	}
	_, showOut, _ := r.run(t, "", "show", id, "--json")
	var obj cliComment
	if err := json.Unmarshal([]byte(showOut), &obj); err != nil || len(obj.Messages) != 4 || obj.Messages[1].Seq != 2 {
		t.Fatalf("messages changed by dry-run: %+v (%v)", obj.Messages, err)
	}
	// JSON preview omits only the selected message.
	code, out, errs = r.run(t, "", "delete", id, "--seq", "2", "--as", "Claude", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("seq dry-run json: code=%d stderr=%q", code, errs)
	}
	var preview cliComment
	if err := json.Unmarshal([]byte(out), &preview); err != nil || preview.ID != id || len(preview.Messages) != 3 {
		t.Fatalf("seq dry-run json = %+v (%v)", preview, err)
	}
	for _, m := range preview.Messages {
		if m.Seq == 2 {
			t.Fatalf("preview still contains deleted seq 2: %+v", preview.Messages)
		}
	}
	// Errors match a real --seq delete: unknown id exit 1, missing seq exit 2.
	code, out, errs = r.run(t, "", "delete", "cmissing1", "--seq", "2", "--as", "Claude", "--dry-run")
	if code != 1 || out != "" || !strings.Contains(errs, "not found") {
		t.Fatalf("seq dry-run unknown id: code=%d out=%q errs=%q", code, out, errs)
	}
	code, out, errs = r.run(t, "", "delete", id, "--seq", "9", "--as", "Claude", "--dry-run")
	if code != 2 || out != "" || !strings.Contains(errs, "no message 9") || !strings.Contains(errs, "4 messages") {
		t.Fatalf("seq dry-run missing seq: code=%d out=%q errs=%q", code, out, errs)
	}
	// seq 1 is still rejected before the store is opened.
	if code, out, errs := r.run(t, "", "delete", id, "--seq", "1", "--as", "Claude", "--dry-run"); code != 2 || !strings.Contains(errs, "root message") {
		t.Fatalf("seq 1 dry-run: code=%d out=%q errs=%q", code, out, errs)
	}
	// A real delete afterwards still works.
	if code, out, errs := r.run(t, "", "delete", id, "--seq", "2", "--as", "Claude"); code != 0 || out != "deleted "+id+" message 2 (3 messages)\n" {
		t.Fatalf("real seq delete after dry-run: code=%d out=%q errs=%q", code, out, errs)
	}
}

func TestCommentDeleteStdinDryRun(t *testing.T) {
	r := newCLIRepo(t)
	one := seedDeleteThread(t, r, "first", 2)  // seqs 1..3
	two := seedDeleteThread(t, r, "second", 0) // only root
	stdin := `{"id":"` + one + `","seq":2}
{"id":"` + one + `","seq":3}
{"id":"` + two + `"}
`
	code, out, errs := r.run(t, stdin, "delete", "--stdin", "--as", "Claude", "--dry-run")
	if code != 0 {
		t.Fatalf("batch dry-run: code=%d stderr=%q out=%q", code, errs, out)
	}
	want := one + " message 2 would be deleted by Claude (2 messages)\n" +
		one + " message 3 would be deleted by Claude (1 messages)\n" +
		two + " would be deleted by Claude\n"
	if out != want {
		t.Fatalf("batch dry-run text = %q, want %q", out, want)
	}
	// Nothing deleted.
	if ids := listIDsAt(t, r); len(ids) != 2 {
		t.Fatalf("ids after dry-run = %v", ids)
	}
	_, showOut, _ := r.run(t, "", "show", one, "--json")
	var obj cliComment
	if err := json.Unmarshal([]byte(showOut), &obj); err != nil || len(obj.Messages) != 3 {
		t.Fatalf("one changed by dry-run: %+v", obj.Messages)
	}
	// JSON batch returns the simulated comments in input order.
	code, out, errs = r.run(t, stdin, "delete", "--stdin", "--as", "Claude", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("batch dry-run json: code=%d stderr=%q", code, errs)
	}
	var arr []cliComment
	if err := json.Unmarshal([]byte(out), &arr); err != nil || len(arr) != 3 {
		t.Fatalf("batch dry-run json = %v\n%s", err, out)
	}
	if arr[0].ID != one || len(arr[0].Messages) != 2 || arr[0].OutdatedUnknown ||
		arr[1].ID != one || len(arr[1].Messages) != 1 || arr[1].Messages[0].Seq != 1 || arr[1].OutdatedUnknown ||
		arr[2].ID != two || !arr[2].OutdatedUnknown {
		t.Fatalf("batch dry-run json rows = %+v", arr)
	}
	// A message-delete row followed by a whole-thread row on the same thread:
	// the thread row previews the messages already simulated deleted.
	mixed := `{"id":"` + one + `","seq":2}
{"id":"` + one + `"}
`
	code, out, errs = r.run(t, mixed, "delete", "--stdin", "--as", "Claude", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("mixed dry-run json: code=%d stderr=%q", code, errs)
	}
	var mixedArr []cliComment
	if err := json.Unmarshal([]byte(out), &mixedArr); err != nil || len(mixedArr) != 2 {
		t.Fatalf("mixed dry-run json = %v\n%s", err, out)
	}
	if len(mixedArr[0].Messages) != 2 || len(mixedArr[1].Messages) != 2 || mixedArr[1].Messages[1].Seq != 3 || !mixedArr[1].OutdatedUnknown {
		t.Fatalf("mixed dry-run json messages = %+v", mixedArr)
	}
	// Errors: missing comment, missing seq, duplicate row, and a message row
	// after the thread was deleted earlier in the same batch.
	bad := []struct {
		stdin string
		code  int
		want  string
	}{
		{`{"id":"cmissing1"}` + "\n", 1, "line 1: comment \"cmissing1\" not found in this repository"},
		{`{"id":"` + one + `","seq":9}` + "\n", 1, "line 1: comment " + one + " has no message 9"},
		{`{"id":"` + one + `"}` + "\n" + `{"id":"` + one + `","seq":2}` + "\n", 1, "line 2: comment \"" + one + "\" not found in this repository"},
		{`{"id":"` + one + `","seq":2}` + "\n" + `{"id":"` + one + `","seq":2}` + "\n", 2, "line 2: duplicate delete"},
	}
	for _, c := range bad {
		code, out, errs := r.run(t, c.stdin, "delete", "--stdin", "--as", "Claude", "--dry-run")
		if code != c.code || out != "" || !strings.Contains(errs, c.want) {
			t.Fatalf("bad dry-run %q: code=%d (want %d) out=%q errs=%q (want %q)", c.stdin, code, c.code, out, errs, c.want)
		}
	}
	if ids := listIDsAt(t, r); len(ids) != 2 {
		t.Fatalf("ids after failed dry-runs = %v", ids)
	}
	// Real batch still applies; JSON matches the dry-run JSON for the same rows
	// (including outdatedUnknown on the whole-thread row).
	if code, out, errs := r.run(t, stdin, "delete", "--stdin", "--as", "Claude", "--json"); code != 0 {
		t.Fatalf("real batch after dry-run: code=%d out=%q errs=%q", code, out, errs)
	} else {
		var realArr []cliComment
		// The whole-thread row carries the thread as it was at deletion time
		// (still one message) and outdatedUnknown true, matching dry-run.
		if err := json.Unmarshal([]byte(out), &realArr); err != nil || len(realArr) != 3 || !realArr[2].OutdatedUnknown || len(realArr[2].Messages) != 1 {
			t.Fatalf("real batch json = %+v (%v)", realArr, err)
		}
	}
	// two (whole-thread row) is gone; one keeps only its root message.
	if ids := listIDsAt(t, r); len(ids) != 1 || ids[0] != one {
		t.Fatalf("ids after real batch = %v", ids)
	}
	_, showOne, _ := r.run(t, "", "show", one, "--json")
	obj = cliComment{}
	if err := json.Unmarshal([]byte(showOne), &obj); err != nil || len(obj.Messages) != 1 || obj.Messages[0].Seq != 1 {
		t.Fatalf("one after real batch = %+v (%v)", obj.Messages, err)
	}
	// Real missing-comment error after an earlier thread delete names the
	// failing later row (line 2), matching dry-run.
	r2 := newCLIRepo(t)
	x := seedDeleteThread(t, r2, "x", 1)
	after := `{"id":"` + x + `"}` + "\n" + `{"id":"` + x + `","seq":2}` + "\n"
	if code, _, errs := r2.run(t, after, "delete", "--stdin", "--as", "Claude"); code != 1 || !strings.Contains(errs, "line 2:") {
		t.Fatalf("real line attribution: code=%d errs=%q", code, errs)
	}
}

func TestCommentDeleteStdinDryRunReadOnlyNoStore(t *testing.T) {
	r := newCLIRepo(t)
	code, out, errs := r.run(t, `{"id":"cmissing1"}`+"\n", "delete", "--stdin", "--as", "Claude", "--dry-run")
	if code != 1 || out != "" || !strings.Contains(errs, "line 1: comment \"cmissing1\" not found") {
		t.Fatalf("dry-run missing store: code=%d out=%q errs=%q", code, out, errs)
	}
	code, out, errs = r.run(t, "", "delete", "cmissing1", "--seq", "2", "--as", "Claude", "--dry-run")
	if code != 1 || out != "" || !strings.Contains(errs, "not found") {
		t.Fatalf("seq dry-run missing store: code=%d out=%q errs=%q", code, out, errs)
	}
	if entries, err := os.ReadDir(r.home); err != nil || len(entries) != 0 {
		t.Fatalf("dry-run created store files: %v %v", entries, err)
	}
}

func TestCommentDeleteStdinDryRunCompletion(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		var o, e strings.Builder
		cc := &completionCLI{stdout: &o, stderr: &e}
		if code := cc.run([]string{shell}); code != 0 {
			t.Fatalf("completion %s failed: %s", shell, e.String())
		}
		found := false
		for _, line := range strings.Split(o.String(), "\n") {
			if strings.Contains(line, "delete") && strings.Contains(line, "--stdin") && strings.Contains(line, "--seq") && strings.Contains(line, "--dry-run") {
				found = true
			}
		}
		if !found {
			t.Fatalf("%s completion missing comment delete --dry-run", shell)
		}
	}
}
