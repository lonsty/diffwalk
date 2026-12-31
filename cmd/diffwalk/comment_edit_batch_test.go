package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCommentEditStdinBatch(t *testing.T) {
	r := newCLIRepo(t)
	one := r.seedComment(t, "first")
	code, out, errs := r.run(t, "", "add", "--path", "a.txt", "--old", "1", "--as", "ann", "--message", "second", "--json")
	if code != 0 {
		t.Fatalf("seed add: code=%d out=%q errs=%q", code, out, errs)
	}
	var second cliComment
	if err := json.Unmarshal([]byte(out), &second); err != nil || second.ID == "" {
		t.Fatalf("seed add json: %v %q", err, out)
	}
	two := second.ID
	rcode, rout, rerrs := r.run(t, "", "reply", one, "--as", "Claude", "--message", "a reply")
	if rcode != 0 {
		t.Fatalf("seed reply: code=%d out=%q errs=%q", rcode, rout, rerrs)
	}

	// One root edit without seq (defaults to 1), one reply edit with seq 2,
	// and a second comment's root edit.
	stdin := `{"id":"` + one + `","message":"new root"}
{"id":"` + one + `","seq":2,"message":"new reply"}
{"id":"` + two + `","seq":1,"message":"new two"}
`
	code, out, errs = r.run(t, stdin, "edit", "--stdin", "--as", "Claude")
	if code != 0 {
		t.Fatalf("edit --stdin: code=%d out=%q errs=%q", code, out, errs)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	want := []string{
		"edited " + one + " (message 1, open)",
		"edited " + one + " (message 2, open)",
		"edited " + two + " (message 1, open)",
	}
	if len(lines) != 3 || lines[0] != want[0] || lines[1] != want[1] || lines[2] != want[2] {
		t.Fatalf("text out = %q, want %q", lines, want)
	}
	// Persisted bodies and preserved metadata.
	_, jout, _ := r.run(t, "", "show", one, "--json")
	var cm cliComment
	if err := json.Unmarshal([]byte(jout), &cm); err != nil {
		t.Fatalf("show json: %v", err)
	}
	if len(cm.Messages) != 2 || cm.Messages[0].Body != "new root" || cm.Messages[0].Author != "ann" || cm.Messages[1].Body != "new reply" || cm.Messages[1].Author != "Claude" {
		t.Fatalf("messages = %+v", cm.Messages)
	}
	// --json returns an array with the new bodies in input order.
	code, out, errs = r.run(t, stdin, "edit", "--stdin", "--as", "Claude", "--json")
	if code != 0 {
		t.Fatalf("edit --stdin --json: code=%d out=%q errs=%q", code, out, errs)
	}
	var cms []cliComment
	if err := json.Unmarshal([]byte(out), &cms); err != nil || len(cms) != 3 {
		t.Fatalf("json = %d (%v)\n%s", len(cms), err, out)
	}
	if cms[0].ID != one || cms[0].Messages[0].Body != "new root" || cms[1].Messages[1].Body != "new reply" || cms[2].Messages[0].Body != "new two" {
		t.Fatalf("json bodies wrong: %+v", cms)
	}
	if cms[0].Outdated || cms[0].OutdatedUnknown {
		t.Fatalf("outdated should be derived false: %+v", cms[0])
	}
}

func TestCommentEditStdinErrorsAndRollback(t *testing.T) {
	r := newCLIRepo(t)
	one := r.seedComment(t, "first")
	code, out, errs := r.run(t, "", "add", "--path", "a.txt", "--old", "1", "--as", "ann", "--message", "second", "--json")
	if code != 0 {
		t.Fatalf("seed add: code=%d out=%q errs=%q", code, out, errs)
	}
	var second cliComment
	if err := json.Unmarshal([]byte(out), &second); err != nil || second.ID == "" {
		t.Fatalf("seed add json: %v %q", err, out)
	}
	two := second.ID
	good := `{"id":"` + one + `","message":"changed"}`
	other := `{"id":"` + two + `","message":"changed two"}`

	// Missing id on line 2 rolls back line 1.
	code, out, errs = r.run(t, good+"\n"+`{"id":"cmissing1","message":"x"}`+"\n", "edit", "--stdin", "--as", "Claude")
	if code != 1 || out != "" || !strings.Contains(errs, "line 2:") || !strings.Contains(errs, "no edits applied") {
		t.Fatalf("missing id: code=%d out=%q errs=%q", code, out, errs)
	}
	// Missing message seq on line 2 rolls back line 1.
	code, out, errs = r.run(t, good+"\n"+`{"id":"`+two+`","seq":5,"message":"x"}`+"\n", "edit", "--stdin", "--as", "Claude")
	if code != 1 || out != "" || !strings.Contains(errs, "line 2:") || !strings.Contains(errs, "no message 5") || !strings.Contains(errs, "no edits applied") {
		t.Fatalf("missing seq: code=%d out=%q errs=%q", code, out, errs)
	}
	// Neither thread changed.
	for id, want := range map[string]string{one: "first", two: "second"} {
		_, jout, _ := r.run(t, "", "show", id, "--json")
		var cm cliComment
		if err := json.Unmarshal([]byte(jout), &cm); err != nil || len(cm.Messages) != 1 || cm.Messages[0].Body != want {
			t.Fatalf("%s changed despite rollback: %+v (%v)", id, cm.Messages, err)
		}
	}

	cases := []struct {
		name  string
		stdin string
		args  []string
		code  int
		want  string
	}{
		{"empty", "", []string{"edit", "--stdin", "--as", "Claude"}, 2, "no edits on standard input"},
		{"blank", "\n \n", []string{"edit", "--stdin", "--as", "Claude"}, 2, "no edits on standard input"},
		{"bad json", "not json\n", []string{"edit", "--stdin", "--as", "Claude"}, 2, "line 1: invalid JSON"},
		{"two objects", good + other + "\n", []string{"edit", "--stdin", "--as", "Claude"}, 2, "line 1: invalid JSON"},
		{"trailing junk", good + " x\n", []string{"edit", "--stdin", "--as", "Claude"}, 2, "line 1: invalid JSON"},
		{"missing id", `{"message":"hi"}` + "\n", []string{"edit", "--stdin", "--as", "Claude"}, 2, "line 1: id is required"},
		{"missing message", `{"id":"` + one + `"}` + "\n", []string{"edit", "--stdin", "--as", "Claude"}, 2, "line 1: message is required"},
		{"blank message", `{"id":"` + one + `","message":"  "}` + "\n", []string{"edit", "--stdin", "--as", "Claude"}, 2, "line 1: message is required"},
		{"zero seq", `{"id":"` + one + `","seq":0,"message":"x"}` + "\n", []string{"edit", "--stdin", "--as", "Claude"}, 2, "line 1: seq needs a positive message number"},
		{"negative seq", `{"id":"` + one + `","seq":-2,"message":"x"}` + "\n", []string{"edit", "--stdin", "--as", "Claude"}, 2, "line 1: seq needs a positive message number"},
		{"null seq", `{"id":"` + one + `","seq":null,"message":"x"}` + "\n", []string{"edit", "--stdin", "--as", "Claude"}, 2, "line 1: seq needs a positive message number"},
		{"string seq", `{"id":"` + one + `","seq":"2","message":"x"}` + "\n", []string{"edit", "--stdin", "--as", "Claude"}, 2, "line 1: seq needs a positive message number"},
		{"duplicate", good + "\n" + `{"id":"` + one + `","seq":1,"message":"again"}` + "\n", []string{"edit", "--stdin", "--as", "Claude"}, 2, "line 2: duplicate edit"},
		{"duplicate default seq", good + "\n" + good + "\n", []string{"edit", "--stdin", "--as", "Claude"}, 2, "line 2: duplicate edit"},
		{"positional id", good + "\n", []string{"edit", one, "--stdin", "--as", "Claude"}, 2, "--stdin does not take comment ids"},
		{"with message", good + "\n", []string{"edit", "--stdin", "--message", "x", "--as", "Claude"}, 2, "--stdin cannot be combined with --message"},
		{"empty message flag", good + "\n", []string{"edit", "--stdin", "--message=", "--as", "Claude"}, 2, "--stdin cannot be combined with --message"},
		{"with seq", good + "\n", []string{"edit", "--stdin", "--seq", "1", "--as", "Claude"}, 2, "--stdin cannot be combined with --seq"},
		{"empty seq flag", good + "\n", []string{"edit", "--stdin", "--seq=", "--as", "Claude"}, 2, "--seq needs a value"},
		{"no actor", good + "\n", []string{"edit", "--stdin"}, 2, "--as"},
		{"unknown flag", good + "\n", []string{"edit", "--stdin", "--bogus", "--as", "Claude"}, 2, "unknown flag"},
	}
	for _, tc := range cases {
		code, out, errs := r.run(t, tc.stdin, tc.args...)
		if code != tc.code || !strings.Contains(errs, tc.want) || out != "" {
			t.Fatalf("%s: code=%d out=%q errs=%q (want code %d containing %q)", tc.name, code, out, errs, tc.code, tc.want)
		}
	}
	// The threads are untouched after all rejected batches.
	_, jout, _ := r.run(t, "", "show", one, "--json")
	var cm cliComment
	if err := json.Unmarshal([]byte(jout), &cm); err != nil || len(cm.Messages) != 1 || cm.Messages[0].Body != "first" {
		t.Fatalf("rejected batches changed messages: %+v", cm.Messages)
	}
}

func TestCommentEditSingleStillWorks(t *testing.T) {
	r := newCLIRepo(t)
	one := r.seedComment(t, "first")
	code, out, errs := r.run(t, "", "edit", one, "--as", "Claude", "--message", "single edit")
	if code != 0 || !strings.Contains(out, "edited "+one+" (message 1, open)") {
		t.Fatalf("single edit: code=%d out=%q errs=%q", code, out, errs)
	}
}
