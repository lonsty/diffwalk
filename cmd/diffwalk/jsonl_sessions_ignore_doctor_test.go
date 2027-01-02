package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// TestCommentSessionsJSONL checks sessions --jsonl emits one cliSession object
// per line, follows --match, prints nothing when empty and rejects --json.
func TestCommentSessionsJSONL(t *testing.T) {
	r := newCLIRepo(t)
	emptyDir := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", emptyDir)
	if code, out, errs := r.run(t, "", "sessions", "--jsonl"); code != 0 || out != "" || errs != "" {
		t.Fatalf("empty jsonl: code=%d out=%q errs=%q", code, out, errs)
	}

	fix := newSendConfigDir(t, "bbbbbbbb-2222-3333-4444-555555555555", "alpha", r.dir, "idle", "tok")
	t.Setenv("CLAUDE_CONFIG_DIR", fix.dir)
	code, out, errs := r.run(t, "", "sessions", "--jsonl")
	if code != 0 || errs != "" {
		t.Fatalf("sessions jsonl: code=%d errs=%q", code, errs)
	}
	lines := nonEmptyLines(out)
	if len(lines) != 1 {
		t.Fatalf("jsonl lines = %q", lines)
	}
	var got cliSession
	if err := json.Unmarshal([]byte(lines[0]), &got); err != nil {
		t.Fatalf("jsonl line: %v", err)
	}
	// Same fields as --json.
	code, jout, _ := r.run(t, "", "sessions", "--json")
	if code != 0 {
		t.Fatalf("sessions json: code=%d", code)
	}
	var arr []cliSession
	if err := json.Unmarshal([]byte(jout), &arr); err != nil || len(arr) != 1 || arr[0] != got {
		t.Fatalf("jsonl %+v != json %+v (%v)", got, arr, err)
	}
	// --match filters the stream.
	if code, out, _ := r.run(t, "", "sessions", "--match", "nomatch", "--jsonl"); code != 0 || out != "" {
		t.Fatalf("match jsonl: code=%d out=%q", code, out)
	}
	if code, out, _ := r.run(t, "", "sessions", "--match", "alpha", "--jsonl"); code != 0 || len(nonEmptyLines(out)) != 1 {
		t.Fatalf("match alpha jsonl: code=%d out=%q", code, out)
	}
	// Mutual exclusion.
	if code, _, errs := r.run(t, "", "sessions", "--json", "--jsonl"); code != 2 || !strings.Contains(errs, "--jsonl cannot be combined with --json") {
		t.Fatalf("json+jsonl: code=%d errs=%q", code, errs)
	}
}

// TestIgnoreRulesPathJSONL checks ignore rules --jsonl and ignore path --jsonl.
func TestIgnoreRulesPathJSONL(t *testing.T) {
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	code, out, errs := runIgnore(t, ".", "rules", "--jsonl")
	if code != 0 || errs != "" {
		t.Fatalf("rules jsonl: code=%d errs=%q", code, errs)
	}
	var rules []diffIgnoreRule
	for _, ln := range nonEmptyLines(out) {
		var r struct {
			Line    int    `json:"line"`
			Pattern string `json:"pattern"`
			Source  string `json:"source"`
		}
		if err := json.Unmarshal([]byte(ln), &r); err != nil {
			t.Fatalf("rules jsonl line: %v (%s)", err, ln)
		}
		rules = append(rules, diffIgnoreRule{r.Line, r.Pattern, r.Source})
	}
	code, jout, _ := runIgnore(t, ".", "rules", "--json")
	if code != 0 {
		t.Fatalf("rules json: code=%d", code)
	}
	var rr ignoreRulesResult
	if err := json.Unmarshal([]byte(jout), &rr); err != nil {
		t.Fatalf("rules json: %v", err)
	}
	if len(rules) != len(rr.Rules) {
		t.Fatalf("rules jsonl count = %d, json = %d", len(rules), len(rr.Rules))
	}
	for i, r := range rr.Rules {
		if rules[i] != (diffIgnoreRule{r.Line, r.Pattern, r.Source}) {
			t.Fatalf("rule %d = %+v, want %+v", i, rules[i], r)
		}
	}
	if code, _, errs := runIgnore(t, ".", "rules", "--json", "--jsonl"); code != 2 || !strings.Contains(errs, "--jsonl cannot be combined with --json") {
		t.Fatalf("rules json+jsonl: code=%d errs=%q", code, errs)
	}

	// path --jsonl: one line equal to the --json object.
	code, out, errs = runIgnore(t, ".", "path", "--jsonl")
	if code != 0 || errs != "" {
		t.Fatalf("path jsonl: code=%d errs=%q", code, errs)
	}
	lines := nonEmptyLines(out)
	if len(lines) != 1 {
		t.Fatalf("path jsonl lines = %q", lines)
	}
	var got, want ignorePathResult
	if err := json.Unmarshal([]byte(lines[0]), &got); err != nil {
		t.Fatal(err)
	}
	code, jout, _ = runIgnore(t, ".", "path", "--json")
	if code != 0 {
		t.Fatalf("path json: code=%d", code)
	}
	if err := json.Unmarshal([]byte(jout), &want); err != nil {
		t.Fatal(err)
	}
	if got.Path != want.Path || got.Exists != want.Exists || got.Source != want.Source || got.RepoPath != want.RepoPath || (got.RepoExists == nil) != (want.RepoExists == nil) || (got.RepoExists != nil && *got.RepoExists != *want.RepoExists) {
		t.Fatalf("path jsonl %+v != json %+v", got, want)
	}
	if code, _, errs := runIgnore(t, ".", "path", "--json", "--jsonl"); code != 2 || !strings.Contains(errs, "--jsonl cannot be combined with --json") {
		t.Fatalf("path json+jsonl: code=%d errs=%q", code, errs)
	}
}

type diffIgnoreRule struct {
	Line    int
	Pattern string
	Source  string
}

// TestDoctorJSONL checks doctor --jsonl emits one check per line in order with
// the same exit code as text, rejects --json, and stays read-only.
func TestDoctorJSONL(t *testing.T) {
	dir, home := doctorRepo(t)
	code, out, errs := runDoctor(t, dir, "--jsonl")
	if errs != "" {
		t.Fatalf("doctor jsonl stderr=%q", errs)
	}
	tcode, tout, _ := runDoctor(t, dir)
	if code != tcode {
		t.Fatalf("doctor jsonl exit=%d, text exit=%d", code, tcode)
	}
	lines := nonEmptyLines(out)
	if len(lines) != len(nonEmptyLines(tout)) {
		t.Fatalf("doctor jsonl lines=%d, text lines=%d", len(lines), len(nonEmptyLines(tout)))
	}
	names := []string{"version", "git", "delta", "repo", "ignore", "store", "bookmarks", "claude", "env", "config", "history"}
	for i, ln := range lines {
		var ch doctorCheck
		if err := json.Unmarshal([]byte(ln), &ch); err != nil {
			t.Fatalf("line %d: %v (%s)", i, err, ln)
		}
		if ch.Name != names[i] || ch.Status == "" || ch.Detail == "" {
			t.Fatalf("check %d = %+v", i, ch)
		}
		if strings.Contains(ln, `"checks"`) || strings.Contains(ln, `"ok":`) {
			t.Fatalf("line %d has outer wrapper: %s", i, ln)
		}
	}
	if entries, _ := os.ReadDir(home); len(entries) != 0 {
		t.Fatalf("doctor --jsonl wrote into DIFFWALK_HOME: %v", entries)
	}
	if code, _, errs := runDoctor(t, dir, "--json", "--jsonl"); code != 2 || !strings.Contains(errs, "--jsonl cannot be combined with --json") {
		t.Fatalf("doctor json+jsonl: code=%d errs=%q", code, errs)
	}
	// Mutual exclusion wins even with help present.
	if code, out, errs := runDoctor(t, dir, "--json", "--jsonl", "help"); code != 2 || out != "" || !strings.Contains(errs, "--jsonl cannot be combined with --json") {
		t.Fatalf("doctor json+jsonl+help: code=%d out=%q errs=%q", code, out, errs)
	}
	// A corrupt database still exits 1 in jsonl mode.
	if err := os.WriteFile(home+"/diffwalk.db", []byte("not a sqlite database at all\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out, _ := runDoctor(t, dir, "--jsonl"); code != 1 || !strings.Contains(out, `"name":"store"`) || !strings.Contains(out, `"status":"fail"`) {
		t.Fatalf("doctor jsonl corrupt: code=%d out=%q", code, out)
	}
}

// TestJSONLDiagnosticsCompletion checks bash/zsh/fish offer --jsonl for
// sessions, ignore rules/path and doctor.
func TestJSONLDiagnosticsCompletion(t *testing.T) {
	hasToken := func(line string, want string) bool {
		for _, tok := range strings.FieldsFunc(line, func(r rune) bool {
			return r == ' ' || r == '\'' || r == '"' || r == ';' || r == '(' || r == ')'
		}) {
			if tok == want {
				return true
			}
		}
		return false
	}
	for _, shell := range []string{"bash", "zsh", "fish"} {
		code, out, errs := runCompletion(t, shell)
		if code != 0 || errs != "" {
			t.Fatalf("%s: code=%d stderr=%q", shell, code, errs)
		}
		for _, needle := range []string{"sessions", "rules", "path", "doctor"} {
			found := false
			for _, line := range strings.Split(out, "\n") {
				if strings.Contains(line, needle) && hasToken(line, "--jsonl") {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("%s completion missing --jsonl for %s", shell, needle)
			}
		}
	}
}
