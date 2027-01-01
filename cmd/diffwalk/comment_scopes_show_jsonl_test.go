package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestCommentScopesJSONL(t *testing.T) {
	r := newCLIRepo(t)
	r.seedComment(t, "first")
	// A second scope: explicit base/head comment.
	if code, _, errs := r.run(t, "", "add", "--path", "a.txt", "--new", "1", "--as", "ann", "--message", "other scope", "--base", "feature/x", "--head", "master"); code != 0 {
		t.Fatalf("seed second scope: code=%d errs=%q", code, errs)
	}
	_, jout, errs := r.run(t, "", "scopes", "--json")
	if errs != "" {
		t.Fatalf("scopes --json stderr=%q", errs)
	}
	var want []cliScope
	if err := json.Unmarshal([]byte(jout), &want); err != nil || len(want) < 2 {
		t.Fatalf("scopes --json = %d (%v)\n%s", len(want), err, jout)
	}
	code, lout, errs := r.run(t, "", "scopes", "--jsonl")
	if code != 0 || errs != "" {
		t.Fatalf("scopes --jsonl: code=%d errs=%q", code, errs)
	}
	lines := nonEmptyLines(lout)
	if len(lines) != len(want) {
		t.Fatalf("jsonl lines=%d, want %d\n%s", len(lines), len(want), lout)
	}
	for i, line := range lines {
		var got cliScope
		if err := json.Unmarshal([]byte(line), &got); err != nil || !reflect.DeepEqual(got, want[i]) {
			t.Fatalf("line %d = %s, want %+v", i, line, want[i])
		}
	}
	// Sorting/reverse/paging/empty apply before JSONL.
	code, lout, _ = r.run(t, "", "scopes", "--jsonl", "--sort", "key", "--reverse", "--limit", "1")
	if code != 0 {
		t.Fatalf("scopes --jsonl paged failed")
	}
	if got := nonEmptyLines(lout); len(got) != 1 {
		t.Fatalf("paged jsonl = %v", got)
	}
	code, lout, _ = r.run(t, "", "scopes", "--jsonl", "--empty")
	if code != 0 || strings.TrimSpace(lout) != "" {
		t.Fatalf("empty scopes jsonl = %q (code %d)", lout, code)
	}
	// Conflicts: --json and --prune.
	if code, out, errs := r.run(t, "", "scopes", "--jsonl", "--json"); code != 2 || out != "" || !strings.Contains(errs, "--jsonl cannot be combined with --json") {
		t.Fatalf("jsonl+json: code=%d out=%q errs=%q", code, out, errs)
	}
	if code, out, errs := r.run(t, "", "scopes", "--prune", "--jsonl", "--as", "Claude"); code != 2 || out != "" || !strings.Contains(errs, "--jsonl only applies when listing (not with --prune)") {
		t.Fatalf("prune+jsonl: code=%d out=%q errs=%q", code, out, errs)
	}
}

func TestCommentShowJSONL(t *testing.T) {
	r := newCLIRepo(t)
	one := r.seedComment(t, "first note")
	code, out, errs := r.run(t, "", "add", "--path", "a.txt", "--old", "2", "--as", "ann", "--message", "old line", "--json")
	if code != 0 {
		t.Fatalf("seed second: code=%d out=%q errs=%q", code, out, errs)
	}
	var c2 cliComment
	if err := json.Unmarshal([]byte(out), &c2); err != nil {
		t.Fatal(err)
	}
	// Single id: --jsonl is one object line matching show --json.
	_, jout, _ := r.run(t, "", "show", one, "--json")
	var wantObj cliComment
	if err := json.Unmarshal([]byte(jout), &wantObj); err != nil {
		t.Fatal(err)
	}
	code, lout, errs := r.run(t, "", "show", one, "--jsonl")
	if code != 0 || errs != "" {
		t.Fatalf("show --jsonl: code=%d errs=%q", code, errs)
	}
	lines := nonEmptyLines(lout)
	if len(lines) != 1 {
		t.Fatalf("single show --jsonl lines = %v", lines)
	}
	var got cliComment
	if err := json.Unmarshal([]byte(lines[0]), &got); err != nil || !reflect.DeepEqual(got, wantObj) {
		t.Fatalf("show jsonl = %+v, want %+v", got, wantObj)
	}
	// Two ids: lines follow input order and match the --json array elements.
	_, jarr, _ := r.run(t, "", "show", c2.ID, one, "--json")
	var wants []cliComment
	if err := json.Unmarshal([]byte(jarr), &wants); err != nil {
		t.Fatalf("show --json array: %v", err)
	}
	code, lout, errs = r.run(t, "", "show", c2.ID, one, "--jsonl")
	if code != 0 || errs != "" {
		t.Fatalf("show multi --jsonl: code=%d errs=%q", code, errs)
	}
	lines = nonEmptyLines(lout)
	if len(lines) != 2 {
		t.Fatalf("multi show --jsonl lines = %v", lines)
	}
	for i, line := range lines {
		got := cliComment{}
		if err := json.Unmarshal([]byte(line), &got); err != nil || !reflect.DeepEqual(got, wants[i]) {
			t.Fatalf("line %d = %s, want %+v", i, line, wants[i])
		}
	}
	// Missing id fails before any output; --json conflict exits 2.
	if code, out, errs := r.run(t, "", "show", one, "cmissing1", "--jsonl"); code != 1 || out != "" || !strings.Contains(errs, "not found") {
		t.Fatalf("show --jsonl missing: code=%d out=%q errs=%q", code, out, errs)
	}
	if code, out, errs := r.run(t, "", "show", one, "--jsonl", "--json"); code != 2 || out != "" || !strings.Contains(errs, "--jsonl cannot be combined with --json") {
		t.Fatalf("show jsonl+json: code=%d out=%q errs=%q", code, out, errs)
	}
}

func TestCommentScopesShowJSONLCompletion(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		var o, e strings.Builder
		cc := &completionCLI{stdout: &o, stderr: &e}
		if code := cc.run([]string{shell}); code != 0 {
			t.Fatalf("completion %s failed: %s", shell, e.String())
		}
		for _, sub := range []string{"scopes", "show"} {
			found := false
			for _, line := range strings.Split(o.String(), "\n") {
				if strings.Contains(line, `"comment:`+sub+`"`) || strings.Contains(line, "__fish_seen_subcommand_from "+sub) {
					hasPlainJSON, hasJSONL := false, false
					for _, tok := range strings.FieldsFunc(line, func(r rune) bool { return r == ' ' || r == '\'' || r == '"' || r == ';' }) {
						switch tok {
						case "--json":
							hasPlainJSON = true
						case "--jsonl":
							hasJSONL = true
						}
					}
					if hasPlainJSON && hasJSONL {
						found = true
					}
				}
			}
			if !found {
				t.Fatalf("%s completion missing comment %s --jsonl", shell, sub)
			}
		}
	}
}
