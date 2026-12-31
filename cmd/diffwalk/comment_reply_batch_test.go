package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCommentReplyStdinBatch(t *testing.T) {
	r := newCLIRepo(t)
	one := r.seedComment(t, "first")
	// Second comment seeded through add on the same repo/scope (different line).
	code, out, errs := r.run(t, "", "add", "--path", "a.txt", "--old", "1", "--as", "ann", "--message", "second", "--json")
	if code != 0 {
		t.Fatalf("seed add: code=%d out=%q errs=%q", code, out, errs)
	}
	var second cliComment
	if err := json.Unmarshal([]byte(out), &second); err != nil || second.ID == "" {
		t.Fatalf("seed add json: %v %q", err, out)
	}
	two := second.ID

	// Two rows plus a duplicate id: seq advances in line order.
	stdin := `{"id":"` + one + `","message":"batch r1"}
{"id":"` + two + `","message":"batch r2"}

{"id":"` + one + `","message":"batch r3"}
`
	code, out, errs = r.run(t, stdin, "reply", "--stdin", "--as", "Claude")
	if code != 0 {
		t.Fatalf("reply --stdin: code=%d out=%q errs=%q", code, out, errs)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("text lines = %q", out)
	}
	if lines[0] != "replied to "+one+" (message 2, open)" || lines[1] != "replied to "+two+" (message 2, open)" || lines[2] != "replied to "+one+" (message 3, open)" {
		t.Fatalf("text out = %q", lines)
	}
	// JSON shape: array of comment objects with the new messages and outdated.
	code, out, errs = r.run(t, stdin, "reply", "--stdin", "--as", "Claude", "--json")
	if code != 0 {
		t.Fatalf("reply --stdin --json: code=%d out=%q errs=%q", code, out, errs)
	}
	var cms []cliComment
	if err := json.Unmarshal([]byte(out), &cms); err != nil || len(cms) != 3 {
		t.Fatalf("json = %d (%v)\n%s", len(cms), err, out)
	}
	if cms[0].ID != one || len(cms[0].Messages) != 4 || cms[0].Messages[3].Body != "batch r1" || cms[2].Messages[4].Body != "batch r3" {
		t.Fatalf("json messages = %+v", cms)
	}
	if cms[0].Outdated || cms[0].OutdatedUnknown {
		t.Fatalf("outdated should be derived false: %+v", cms[0])
	}
	if cms[1].ID != two || len(cms[1].Messages) != 3 || cms[1].Messages[2].Body != "batch r2" {
		t.Fatalf("json two = %+v", cms[1])
	}
}

func TestCommentReplyStdinResolveAndReopen(t *testing.T) {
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

	stdin := `{"id":"` + one + `","message":"fixed"}` + "\n" + `{"id":"` + two + `","message":"also fixed"}` + "\n"
	code, out, errs = r.run(t, stdin, "reply", "--stdin", "--resolve", "--as", "Claude")
	if code != 0 {
		t.Fatalf("reply --resolve: code=%d out=%q errs=%q", code, out, errs)
	}
	if !strings.Contains(out, "(message 2, resolved)") {
		t.Fatalf("text out = %q", out)
	}
	for _, id := range []string{one, two} {
		_, jout, _ := r.run(t, "", "show", id, "--json")
		var cm cliComment
		if err := json.Unmarshal([]byte(jout), &cm); err != nil || !cm.Resolved || cm.ResolvedBy != "Claude" {
			t.Fatalf("%s not resolved: %+v (%v)", id, cm, err)
		}
	}
	// --reopen reopens the whole batch.
	code, out, errs = r.run(t, stdin, "reply", "--stdin", "--reopen", "--as", "Claude")
	if code != 0 || strings.Count(out, ", open)") != 2 {
		t.Fatalf("reply --reopen: code=%d out=%q errs=%q", code, out, errs)
	}
	for _, id := range []string{one, two} {
		_, jout, _ := r.run(t, "", "show", id, "--json")
		var cm cliComment
		if err := json.Unmarshal([]byte(jout), &cm); err != nil || cm.Resolved || cm.ResolvedBy != "" {
			t.Fatalf("%s not reopened: %+v (%v)", id, cm, err)
		}
	}
	// resolve and reopen are mutually exclusive.
	if code, _, errs := r.run(t, stdin, "reply", "--stdin", "--resolve", "--reopen", "--as", "Claude"); code != 2 || !strings.Contains(errs, "mutually exclusive") {
		t.Fatalf("resolve+reopen: code=%d errs=%q", code, errs)
	}
}

func TestCommentReplyStdinErrorsAndRollback(t *testing.T) {
	r := newCLIRepo(t)
	one := r.seedComment(t, "first")
	good := `{"id":"` + one + `","message":"ok"}`
	// A valid first row plus a missing id on line 2: nothing is written.
	stdin := good + "\n" + `{"id":"cmissing1","message":"nope"}` + "\n"
	code, out, errs := r.run(t, stdin, "reply", "--stdin", "--as", "Claude")
	if code != 1 || out != "" || !strings.Contains(errs, "line 2:") || !strings.Contains(errs, "no replies added") {
		t.Fatalf("missing id: code=%d out=%q errs=%q", code, out, errs)
	}
	_, jout, _ := r.run(t, "", "show", one, "--json")
	var cm cliComment
	if err := json.Unmarshal([]byte(jout), &cm); err != nil || len(cm.Messages) != 1 {
		t.Fatalf("rollback failed, messages = %+v (%v)", cm.Messages, err)
	}

	cases := []struct {
		name  string
		stdin string
		args  []string
		code  int
		want  string
	}{
		{"empty", "", []string{"reply", "--stdin", "--as", "Claude"}, 2, "no replies on standard input"},
		{"blank", "\n  \n", []string{"reply", "--stdin", "--as", "Claude"}, 2, "no replies on standard input"},
		{"bad json", "not json\n", []string{"reply", "--stdin", "--as", "Claude"}, 2, "line 1: invalid JSON"},
		{"missing id", `{"message":"hi"}` + "\n", []string{"reply", "--stdin", "--as", "Claude"}, 2, "line 1: id is required"},
		{"blank id", `{"id":"  ","message":"hi"}` + "\n", []string{"reply", "--stdin", "--as", "Claude"}, 2, "line 1: id is required"},
		{"missing message", `{"id":"` + one + `"}` + "\n", []string{"reply", "--stdin", "--as", "Claude"}, 2, "line 1: message is required"},
		{"blank message", `{"id":"` + one + `","message":"  "}` + "\n", []string{"reply", "--stdin", "--as", "Claude"}, 2, "line 1: message is required"},
		{"second row bad", good + "\n" + `{"id":"x"}` + "\n", []string{"reply", "--stdin", "--as", "Claude"}, 2, "line 2: message is required"},
		{"positional id", good + "\n", []string{"reply", one, "--stdin", "--as", "Claude"}, 2, "--stdin does not take comment ids"},
		{"with message", good + "\n", []string{"reply", "--stdin", "--message", "x", "--as", "Claude"}, 2, "--stdin cannot be combined with --message"},
		{"no actor", good + "\n", []string{"reply", "--stdin"}, 2, "--as"},
		{"unknown flag", good + "\n", []string{"reply", "--stdin", "--bogus", "--as", "Claude"}, 2, "unknown flag"},
		{"empty message flag", good + "\n", []string{"reply", "--stdin", "--message=", "--as", "Claude"}, 2, "--stdin cannot be combined with --message"},
		{"two objects one line", good + `{"id":"` + one + `","message":"lost"}` + "\n", []string{"reply", "--stdin", "--as", "Claude"}, 2, "line 1: invalid JSON"},
		{"trailing junk", good + " junk\n", []string{"reply", "--stdin", "--as", "Claude"}, 2, "line 1: invalid JSON"},
	}
	for _, tc := range cases {
		code, out, errs := r.run(t, tc.stdin, tc.args...)
		if code != tc.code || !strings.Contains(errs, tc.want) || out != "" {
			t.Fatalf("%s: code=%d out=%q errs=%q (want code %d containing %q)", tc.name, code, out, errs, tc.code, tc.want)
		}
	}
	// The thread still has only its root message after all rejected batches.
	_, jout, _ = r.run(t, "", "show", one, "--json")
	if err := json.Unmarshal([]byte(jout), &cm); err != nil || len(cm.Messages) != 1 {
		t.Fatalf("rejected batches wrote replies: %+v", cm.Messages)
	}
}

func TestCommentReplySingleStillWorks(t *testing.T) {
	r := newCLIRepo(t)
	one := r.seedComment(t, "first")
	code, out, errs := r.run(t, "", "reply", one, "--as", "Claude", "--message", "single reply")
	if code != 0 || !strings.Contains(out, "replied to "+one+" (message 2, open)") {
		t.Fatalf("single reply: code=%d out=%q errs=%q", code, out, errs)
	}
}
