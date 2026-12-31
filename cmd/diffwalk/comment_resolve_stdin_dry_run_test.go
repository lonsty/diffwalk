package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestCommentResolveStdinDryRun(t *testing.T) {
	r := newCLIRepo(t)
	one := seedResolveThread(t, r, "first", false)
	two := seedResolveThread(t, r, "second", true)
	// Note: both threads share the anchor only in the fixture store; ids differ.
	before := resolvedMap(t, r)

	// resolve --stdin --dry-run prints would-be lines for rows that would
	// change and keeps the stored state untouched; explicit resolve:false rows
	// preview a reopen.
	stdin := `{"id":"` + one + `"}
{"id":"` + two + `"}
`
	code, out, errs := r.run(t, stdin, "resolve", "--stdin", "--as", "Claude", "--dry-run")
	if code != 0 {
		t.Fatalf("resolve dry-run: code=%d stderr=%q out=%q", code, errs, out)
	}
	want := one + " would be resolved by Claude\n" + two + " would be resolved by Claude\n"
	if out != want {
		t.Fatalf("resolve dry-run text = %q, want %q", out, want)
	}
	after := resolvedMap(t, r)
	if after[one] != before[one] || after[two] != before[two] {
		t.Fatalf("resolved state changed: before=%v after=%v", before, after)
	}

	// reopen --stdin --dry-run and per-row overrides: a row with resolve:true
	// previews a resolve even under reopen, proving the row flag wins.
	mixed := `{"id":"` + one + `"}
{"id":"` + two + `","resolve":true}
`
	code, out, errs = r.run(t, mixed, "reopen", "--stdin", "--as", "Claude", "--dry-run")
	if code != 0 {
		t.Fatalf("reopen dry-run: code=%d stderr=%q out=%q", code, errs, out)
	}
	want = one + " would be reopened by Claude\n" + two + " would be resolved by Claude\n"
	if out != want {
		t.Fatalf("reopen dry-run text = %q, want %q", out, want)
	}

	// JSON preview returns the current comment objects in input order.
	code, out, errs = r.run(t, stdin, "resolve", "--stdin", "--as", "Claude", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("resolve dry-run json: code=%d stderr=%q", code, errs)
	}
	var arr []cliComment
	if err := json.Unmarshal([]byte(out), &arr); err != nil || len(arr) != 2 {
		t.Fatalf("resolve dry-run json = %v\n%s", err, out)
	}
	if arr[0].ID != one || arr[0].Resolved != before[one] || arr[1].ID != two || arr[1].Resolved != before[two] {
		t.Fatalf("resolve dry-run json rows = %+v", arr)
	}
	// A real run afterwards still resolves both.
	if code, out, errs := r.run(t, stdin, "resolve", "--stdin", "--as", "Claude"); code != 0 || strings.Contains(out, "would") {
		t.Fatalf("real resolve after dry-run: code=%d out=%q errs=%q", code, out, errs)
	}
	if after := resolvedMap(t, r); !after[one] || !after[two] {
		t.Fatalf("real resolve did not apply: %v", after)
	}
}

func TestCommentResolveStdinDryRunErrors(t *testing.T) {
	r := newCLIRepo(t)
	one := seedResolveThread(t, r, "first", false)
	// Missing id in any row fails the whole preview with exit 1 naming the line
	// and changes nothing.
	stdin := `{"id":"` + one + `"}
{"id":"cmissing1"}
`
	code, out, errs := r.run(t, stdin, "resolve", "--stdin", "--as", "Claude", "--dry-run")
	if code != 1 || out != "" || !strings.Contains(errs, "line 2: comment \"cmissing1\" not found") {
		t.Fatalf("missing id: code=%d out=%q errs=%q", code, out, errs)
	}
	if got := resolvedMap(t, r); got[one] {
		t.Fatalf("comment resolved by failed dry-run: %v", got)
	}
	// Input validation stays exit 2 before the store is touched.
	if code, out, errs := r.run(t, "not json\n", "resolve", "--stdin", "--as", "Claude", "--dry-run"); code != 2 || out != "" || !strings.Contains(errs, "line 1: invalid JSON") {
		t.Fatalf("bad json: code=%d out=%q errs=%q", code, out, errs)
	}
	// Positional-id dry-run still works; --stdin+--all remains rejected.
	if code, out, errs := r.run(t, stdin, "resolve", one, "--dry-run", "--as", "Claude"); code != 0 || out != one+" would be resolved by Claude\n" {
		// Single-id dry-run path is unchanged and still works.
		t.Fatalf("single dry-run: code=%d out=%q errs=%q", code, out, errs)
	}
	// --dry-run with --stdin and --all together is still rejected (exit 2).
	if code, _, errs := r.run(t, stdin, "resolve", "--stdin", "--all", "--dry-run", "--as", "Claude"); code != 2 || !strings.Contains(errs, "--stdin cannot be combined with --all") {
		t.Fatalf("stdin+all dry-run: code=%d errs=%q", code, errs)
	}
}

func TestCommentResolveStdinDryRunCompletion(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		var o, e strings.Builder
		cc := &completionCLI{stdout: &o, stderr: &e}
		if code := cc.run([]string{shell}); code != 0 {
			t.Fatalf("completion %s failed: %s", shell, e.String())
		}
		script := o.String()
		for _, sub := range []string{"resolve", "reopen"} {
			found := false
			for _, line := range strings.Split(script, "\n") {
				if !strings.Contains(line, "--stdin") || !strings.Contains(line, "--dry-run") {
					continue
				}
				if strings.Contains(line, `"comment:`+sub+`"`) || strings.Contains(line, "__fish_seen_subcommand_from "+sub) || strings.Contains(line, "subcommand_from "+sub) {
					found = true
				}
			}
			if !found {
				t.Fatalf("%s completion missing comment %s --dry-run", shell, sub)
			}
		}
	}
}

func TestCommentResolveStdinDryRunReadOnlyDoesNotCreateStore(t *testing.T) {
	r := newCLIRepo(t)
	// Fresh DIFFWALK_HOME: the read-only open sees an empty store, the row is
	// missing (exit 1) and no diffwalk.db is created.
	code, out, errs := r.run(t, `{"id":"cmissing1"}`+"\n", "resolve", "--stdin", "--as", "Claude", "--dry-run")
	if code != 1 || out != "" || !strings.Contains(errs, "line 1: comment \"cmissing1\" not found") {
		t.Fatalf("dry-run missing store: code=%d out=%q errs=%q", code, out, errs)
	}
	if entries, err := os.ReadDir(r.home); err != nil || len(entries) != 0 {
		t.Fatalf("dry-run created store files: %v %v", entries, err)
	}
}
