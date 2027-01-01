package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestCommentExportJSONLMatchesJSONComments(t *testing.T) {
	r := newCLIRepo(t)
	c1 := r.seedComment(t, "first note")
	// Second comment on the deleted line and a resolved one.
	code, out, errs := r.run(t, "", "add", "--path", "a.txt", "--old", "2", "--as", "ann", "--message", "old line", "--json")
	if code != 0 {
		t.Fatalf("seed old: code=%d stderr=%q out=%q", code, errs, out)
	}
	if !strings.Contains(out, "a.txt") {
		t.Fatalf("seed old comment output unexpected: %s", out)
	}
	if code, _, errs := r.run(t, "", "resolve", c1, "--as", "ann"); code != 0 {
		t.Fatalf("resolve: %d %q", code, errs)
	}
	for _, extra := range [][]string{{}, {"--include-resolved"}, {"--include-patch"}, {"--status", "resolved", "--include-resolved"}} {
		args := append([]string{"export", "--json"}, extra...)
		jcode, jout, jerrs := r.run(t, "", args...)
		if jcode != 0 {
			t.Fatalf("export --json %v: code=%d stderr=%q", extra, jcode, jerrs)
		}
		args = append([]string{"export", "--jsonl"}, extra...)
		code, lout, lerrs := r.run(t, "", args...)
		if code != 0 {
			t.Fatalf("export --jsonl %v: code=%d stderr=%q", extra, code, lerrs)
		}
		var res struct {
			Comments []cliComment `json:"comments"`
		}
		if err := json.Unmarshal([]byte(jout), &res); err != nil {
			t.Fatalf("export --json %v: %v\n%s", extra, err, jout)
		}
		if hasArg(extra, "--include-patch") {
			for _, cc := range res.Comments {
				if cc.Patch == "" {
					t.Fatalf("export --json %v missing patch on %s", extra, cc.ID)
				}
			}
		}
		lines := strings.Split(strings.TrimRight(lout, "\n"), "\n")
		if len(res.Comments) == 0 {
			if strings.TrimSpace(lout) != "" {
				t.Fatalf("empty export --jsonl %v printed %q", extra, lout)
			}
			continue
		}
		if len(lines) != len(res.Comments) {
			t.Fatalf("export --jsonl %v lines=%d, want %d\n%s", extra, len(lines), len(res.Comments), lout)
		}
		for i, line := range lines {
			var got cliComment
			if err := json.Unmarshal([]byte(line), &got); err != nil {
				t.Fatalf("line %d invalid JSON: %v\n%s", i+1, err, line)
			}
			if !reflect.DeepEqual(got, res.Comments[i]) {
				t.Fatalf("line %d = %+v, want %+v", i+1, got, res.Comments[i])
			}
		}
	}
}

func TestCommentExportJSONLConflictsAndEmpty(t *testing.T) {
	r := newCLIRepo(t)
	r.seedComment(t, "first note")
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"export", "--jsonl", "--json"}, "--jsonl cannot be combined with --json"},
		{[]string{"export", "--jsonl", "--diff"}, "--jsonl cannot be combined with --diff"},
		{[]string{"export", "--jsonl", "--out", "out.md"}, "--jsonl cannot be combined with --out"},
	} {
		code, out, errs := r.run(t, "", tc.args...)
		if code != 2 || out != "" || !strings.Contains(errs, tc.want) {
			t.Fatalf("%v: code=%d out=%q errs=%q", tc.args, code, out, errs)
		}
	}
	// Empty selection prints nothing and exits 0.
	code, out, errs := r.run(t, "", "export", "--jsonl", "--author", "nobody")
	if code != 0 || out != "" {
		t.Fatalf("empty export --jsonl: code=%d out=%q errs=%q", code, out, errs)
	}
}

func TestCommentExportJSONLCompletion(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		var o, e strings.Builder
		cc := &completionCLI{stdout: &o, stderr: &e}
		if code := cc.run([]string{shell}); code != 0 {
			t.Fatalf("completion %s failed: %s", shell, e.String())
		}
		found := false
		for _, line := range strings.Split(o.String(), "\n") {
			if strings.Contains(line, "--jsonl") && strings.Contains(line, "export") && strings.Contains(line, "--include-patch") {
				found = true
			}
		}
		if !found {
			t.Fatalf("%s completion missing comment export --jsonl", shell)
		}
	}
}

func hasArg(args []string, want string) bool {
	for _, a := range args {
		if a == want {
			return true
		}
	}
	return false
}
