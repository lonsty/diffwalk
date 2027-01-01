package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestCommentReplyDryRunSingle(t *testing.T) {
	r := newCLIRepo(t)
	id := seedDeleteThread(t, r, "root note", 1) // messages seq 1..2
	// Preview text shows the next seq and the status --resolve would set.
	code, out, errs := r.run(t, "", "reply", id, "--as", "Claude", "--message", "ack", "--resolve", "--dry-run")
	if code != 0 {
		t.Fatalf("reply dry-run: code=%d stderr=%q out=%q", code, errs, out)
	}
	if out != id+" would reply (message 3, resolved)\n" {
		t.Fatalf("reply dry-run text = %q", out)
	}
	_, showOut, _ := r.run(t, "", "show", id, "--json")
	var obj cliComment
	if err := json.Unmarshal([]byte(showOut), &obj); err != nil || len(obj.Messages) != 2 || obj.Resolved {
		t.Fatalf("comment changed by dry-run: %+v (%v)", obj, err)
	}
	// JSON preview appends the message and applies resolve without writing.
	code, out, errs = r.run(t, "", "reply", id, "--as", "Claude", "--message", "ack", "--resolve", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("reply dry-run json: code=%d stderr=%q", code, errs)
	}
	var preview cliComment
	if err := json.Unmarshal([]byte(out), &preview); err != nil || preview.ID != id || len(preview.Messages) != 3 || !preview.Resolved || preview.ResolvedBy != "Claude" {
		t.Fatalf("reply dry-run json = %+v (%v)", preview, err)
	}
	if last := preview.Messages[2]; last.Seq != 3 || last.Author != "Claude" || last.Body != "ack" || last.Source != "claude" {
		t.Fatalf("reply preview message = %+v", last)
	}
	if preview.ResolvedAt != "" {
		t.Fatalf("reply preview resolve should carry no resolvedAt: %+v", preview)
	}
	// --reopen previews a reopen on a resolved thread.
	id2 := seedDeleteThread(t, r, "resolved note", 0)
	if code, _, errs := r.run(t, "", "resolve", id2, "--as", "ann"); code != 0 {
		t.Fatalf("seed resolve: %d %q", code, errs)
	}
	code, out, errs = r.run(t, "", "reply", id2, "--as", "Claude", "--message", "more", "--reopen", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("reply reopen dry-run: code=%d stderr=%q", code, errs)
	}
	preview = cliComment{}
	if err := json.Unmarshal([]byte(out), &preview); err != nil || preview.Resolved || preview.ResolvedBy != "" || len(preview.Messages) != 2 {
		t.Fatalf("reply reopen preview = %+v (%v)", preview, err)
	}
	// Unknown id fails like a real reply; --message and --resolve checks unchanged.
	code, out, errs = r.run(t, "", "reply", "cmissing1", "--as", "Claude", "--message", "ack", "--dry-run")
	if code != 1 || out != "" || !strings.Contains(errs, "not found") {
		t.Fatalf("reply dry-run unknown id: code=%d out=%q errs=%q", code, out, errs)
	}
	if code, _, errs := r.run(t, "", "reply", id, "--as", "Claude", "--message", "ack", "--resolve", "--reopen", "--dry-run"); code != 2 || !strings.Contains(errs, "mutually exclusive") {
		t.Fatalf("reply dry-run resolve+reopen: code=%d errs=%q", code, errs)
	}
	// Real reply afterwards still appends at seq 3.
	if code, out, errs := r.run(t, "", "reply", id, "--as", "Claude", "--message", "ack"); code != 0 || out != "replied to "+id+" (message 3, open)\n" {
		t.Fatalf("real reply after dry-run: code=%d out=%q errs=%q", code, out, errs)
	}
}

func TestCommentReplyStdinDryRun(t *testing.T) {
	r := newCLIRepo(t)
	id := seedDeleteThread(t, r, "root note", 1) // seqs 1..2
	stdin := `{"id":"` + id + `","message":"first"}
{"id":"` + id + `","message":"second"}
`
	// Two rows on the same id get ascending seqs 3 and 4 in the preview.
	code, out, errs := r.run(t, stdin, "reply", "--stdin", "--as", "Claude", "--resolve", "--dry-run")
	if code != 0 {
		t.Fatalf("reply batch dry-run: code=%d stderr=%q out=%q", code, errs, out)
	}
	want := id + " would reply (message 3, resolved)\n" + id + " would reply (message 4, resolved)\n"
	if out != want {
		t.Fatalf("reply batch dry-run text = %q, want %q", out, want)
	}
	if code, jout, _ := r.run(t, "", "show", id, "--json"); code != 0 || !strings.Contains(jout, `"resolved": false`) || strings.Contains(jout, "first") {
		t.Fatalf("reply batch dry-run wrote: %s", jout)
	}
	// JSON batch reflects both appended messages from the second row onward.
	code, out, errs = r.run(t, stdin, "reply", "--stdin", "--as", "Claude", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("reply batch dry-run json: code=%d stderr=%q", code, errs)
	}
	var arr []cliComment
	if err := json.Unmarshal([]byte(out), &arr); err != nil || len(arr) != 2 {
		t.Fatalf("reply batch dry-run json = %v\n%s", err, out)
	}
	if len(arr[0].Messages) != 3 || len(arr[1].Messages) != 4 || arr[1].Messages[3].Seq != 4 || arr[1].Messages[3].Body != "second" {
		t.Fatalf("reply batch dry-run json rows = %+v", arr)
	}
	// Missing id on line 2 fails with line prefix and writes nothing.
	bad := `{"id":"` + id + `","message":"ok"}` + "\n" + `{"id":"cmissing1","message":"x"}` + "\n"
	if code, out, errs := r.run(t, bad, "reply", "--stdin", "--as", "Claude", "--dry-run"); code != 1 || out != "" || !strings.Contains(errs, "line 2: comment \"cmissing1\" not found") {
		t.Fatalf("reply batch dry-run missing: code=%d out=%q errs=%q", code, out, errs)
	}
	if _, jout, _ := r.run(t, "", "show", id, "--json"); !strings.Contains(jout, `"seq": 2`) || strings.Contains(jout, `"seq": 3`) {
		t.Fatalf("reply batch failed dry-run wrote: %s", jout)
	}
}

func TestCommentEditDryRunSingleAndBatch(t *testing.T) {
	r := newCLIRepo(t)
	id := seedDeleteThread(t, r, "root note", 1) // seqs 1, 2 "reply"
	// Single root edit preview.
	code, out, errs := r.run(t, "", "edit", id, "--as", "Claude", "--message", "rewritten", "--dry-run")
	if code != 0 || out != id+" would be edited (message 1, open)\n" {
		t.Fatalf("edit dry-run: code=%d out=%q errs=%q", code, out, errs)
	}
	// Reply edit with --seq 2 and JSON preview replaces only that message.
	code, out, errs = r.run(t, "", "edit", id, "--seq", "2", "--as", "Claude", "--message", "fixed", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("edit seq dry-run json: code=%d stderr=%q", code, errs)
	}
	var preview cliComment
	if err := json.Unmarshal([]byte(out), &preview); err != nil || len(preview.Messages) != 2 || preview.Messages[0].Body != "root note" || preview.Messages[1].Body != "fixed" || preview.Messages[1].Seq != 2 {
		t.Fatalf("edit preview = %+v (%v)", preview, err)
	}
	// Stored messages unchanged.
	_, showOut, _ := r.run(t, "", "show", id, "--json")
	if !strings.Contains(showOut, `"body": "root note"`) || strings.Contains(showOut, "fixed") || strings.Contains(showOut, "rewritten") {
		t.Fatalf("edit dry-run wrote: %s", showOut)
	}
	// Missing seq exits 2 with the same message as a real edit; unknown id exits 1.
	code, out, errs = r.run(t, "", "edit", id, "--seq", "9", "--as", "Claude", "--message", "x", "--dry-run")
	if code != 2 || out != "" || !strings.Contains(errs, "no message 9") || !strings.Contains(errs, "2 messages") {
		t.Fatalf("edit dry-run missing seq: code=%d out=%q errs=%q", code, out, errs)
	}
	if code, _, errs := r.run(t, "", "edit", "cmissing1", "--as", "Claude", "--message", "x", "--dry-run"); code != 1 || !strings.Contains(errs, "not found") {
		t.Fatalf("edit dry-run unknown id: code=%d errs=%q", code, errs)
	}
	// Batch: two messages of the same thread simulated in order; JSON shows
	// each row's cumulative state.
	stdin := `{"id":"` + id + `","message":"new root"}
{"id":"` + id + `","seq":2,"message":"new reply"}
`
	code, out, errs = r.run(t, stdin, "edit", "--stdin", "--as", "Claude", "--dry-run")
	if code != 0 {
		t.Fatalf("edit batch dry-run: code=%d stderr=%q out=%q", code, errs, out)
	}
	want := id + " would be edited (message 1, open)\n" + id + " would be edited (message 2, open)\n"
	if out != want {
		t.Fatalf("edit batch dry-run text = %q, want %q", out, want)
	}
	code, out, errs = r.run(t, stdin, "edit", "--stdin", "--as", "Claude", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("edit batch dry-run json: code=%d stderr=%q", code, errs)
	}
	var arr []cliComment
	if err := json.Unmarshal([]byte(out), &arr); err != nil || len(arr) != 2 {
		t.Fatalf("edit batch dry-run json = %v\n%s", err, out)
	}
	if arr[0].Messages[0].Body != "new root" || arr[0].Messages[1].Body != "reply" ||
		arr[1].Messages[0].Body != "new root" || arr[1].Messages[1].Body != "new reply" {
		t.Fatalf("edit batch dry-run json rows = %+v", arr)
	}
	// Batch errors: missing comment and missing seq carry line N: and write nothing.
	badMissing := `{"id":"` + id + `","message":"a"}` + "\n" + `{"id":"cmissing1","message":"b"}` + "\n"
	if code, out, errs := r.run(t, badMissing, "edit", "--stdin", "--as", "Claude", "--dry-run"); code != 1 || out != "" || !strings.Contains(errs, "line 2: comment \"cmissing1\" not found") {
		t.Fatalf("edit batch dry-run missing comment: code=%d out=%q errs=%q", code, out, errs)
	}
	badSeq := `{"id":"` + id + `","seq":9,"message":"b"}` + "\n"
	if code, out, errs := r.run(t, badSeq, "edit", "--stdin", "--as", "Claude", "--dry-run"); code != 1 || out != "" || !strings.Contains(errs, "line 1: comment "+id+" has no message 9") {
		t.Fatalf("edit batch dry-run missing seq: code=%d out=%q errs=%q", code, out, errs)
	}
	if code, jout, _ := r.run(t, "", "show", id, "--json"); code != 0 || !strings.Contains(jout, `"body": "root note"`) || strings.Contains(jout, "new root") {
		t.Fatalf("edit batch failed dry-runs wrote: %s", jout)
	}
	// Real edit afterwards still works.
	if code, out, errs := r.run(t, "", "edit", id, "--as", "Claude", "--message", "rewritten"); code != 0 || !strings.HasPrefix(out, "edited ") {
		t.Fatalf("real edit after dry-run: code=%d out=%q errs=%q", code, out, errs)
	}
}

func TestCommentReplyEditDryRunReadOnlyNoStore(t *testing.T) {
	r := newCLIRepo(t)
	cases := [][]string{
		{"reply", "cmissing1", "--as", "Claude", "--message", "x", "--dry-run"},
		{"edit", "cmissing1", "--as", "Claude", "--message", "x", "--dry-run"},
	}
	for _, args := range cases {
		code, out, errs := r.run(t, "", args...)
		if code != 1 || out != "" || !strings.Contains(errs, "not found") {
			t.Fatalf("%v: code=%d out=%q errs=%q", args, code, out, errs)
		}
	}
	if code, _, errs := r.run(t, `{"id":"cmissing1","message":"x"}`+"\n", "reply", "--stdin", "--as", "Claude", "--dry-run"); code != 1 || !strings.Contains(errs, "line 1: comment \"cmissing1\" not found") {
		t.Fatalf("reply batch no store: code=%d errs=%q", code, errs)
	}
	if code, _, errs := r.run(t, `{"id":"cmissing1","message":"x"}`+"\n", "edit", "--stdin", "--as", "Claude", "--dry-run"); code != 1 || !strings.Contains(errs, "line 1: comment \"cmissing1\" not found") {
		t.Fatalf("edit batch no store: code=%d errs=%q", code, errs)
	}
	if entries, err := os.ReadDir(r.home); err != nil || len(entries) != 0 {
		t.Fatalf("dry-run created store files: %v %v", entries, err)
	}
}

func TestCommentReplyEditDryRunCompletion(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		var o, e strings.Builder
		cc := &completionCLI{stdout: &o, stderr: &e}
		if code := cc.run([]string{shell}); code != 0 {
			t.Fatalf("completion %s failed: %s", shell, e.String())
		}
		for _, sub := range []string{"reply", "edit"} {
			found := false
			for _, line := range strings.Split(o.String(), "\n") {
				if !strings.Contains(line, "--dry-run") {
					continue
				}
				if strings.Contains(line, `"comment:`+sub+`"`) || strings.Contains(line, "__fish_seen_subcommand_from "+sub) {
					found = true
				}
			}
			if !found {
				t.Fatalf("%s completion missing comment %s --dry-run", shell, sub)
			}
		}
	}
}
