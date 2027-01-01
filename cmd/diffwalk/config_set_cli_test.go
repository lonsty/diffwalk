package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestConfigSetCreatesFromTemplateAndPreservesComments(t *testing.T) {
	path := configEnv(t)
	// Fresh path: set starts from the default template and appends the key.
	code, out, errs := runConfig(t, "set", "compare", "three-dot")
	if code != 0 {
		t.Fatalf("set new: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(out, "set compare = three-dot") {
		t.Fatalf("set output = %q", out)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read written config: %v", err)
	}
	text := string(raw)
	if !strings.Contains(text, "# diffwalk configuration") {
		t.Fatalf("template comments missing:\n%s", text)
	}
	if !strings.Contains(text, "compare = three-dot\n") {
		t.Fatalf("key not written:\n%s", text)
	}
	// Re-setting the same value is a no-op (changed=false) and keeps comments.
	code, out, _ = runConfig(t, "set", "--json", "compare", "three-dot")
	var res configSetResult
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 {
		t.Fatalf("set same json: code=%d out=%q err=%v", code, out, err)
	}
	if res.Changed || res.Value != "three-dot" || res.Key != "compare" || res.Path != path {
		t.Fatalf("set same result = %+v", res)
	}
	// Changing the value replaces the line in place, keeping every comment
	// and other keys; normalized lowercase.
	writeConfigFile(t, path, "# my comment\nlayout = unified\n# keep me\nicons = 1\n")
	code, out, errs = runConfig(t, "set", "--json", "icons", "FALSE")
	if code != 0 {
		t.Fatalf("set replace: code=%d stderr=%q", code, errs)
	}
	var res2 configSetResult
	if err := json.Unmarshal([]byte(out), &res2); err != nil || !res2.Changed || res2.Value != "false" {
		t.Fatalf("set replace json = %+v err=%v", res2, err)
	}
	raw, _ = os.ReadFile(path)
	if string(raw) != "# my comment\nlayout = unified\n# keep me\nicons = false\n" {
		t.Fatalf("replace kept wrong text: %q", raw)
	}
	// An inline comment survives when the line is rewritten.
	writeConfigFile(t, path, "theme = dark # my favourite\n")
	code, _, errs = runConfig(t, "set", "theme", "light")
	if code != 0 {
		t.Fatalf("set with inline comment: code=%d stderr=%q", code, errs)
	}
	raw, _ = os.ReadFile(path)
	if string(raw) != "theme = light # my favourite\n" {
		t.Fatalf("inline comment lost: %q", raw)
	}
	// set --dry-run reports the change and writes nothing.
	before, _ := os.ReadFile(path)
	code, out, _ = runConfig(t, "set", "--dry-run", "theme", "dark")
	if code != 0 || !strings.Contains(out, "would set theme = dark") {
		t.Fatalf("set dry-run: code=%d out=%q", code, out)
	}
	after, _ := os.ReadFile(path)
	if string(after) != string(before) {
		t.Fatalf("dry-run modified the file: %q", after)
	}
	var dry configSetResult
	_, out, _ = runConfig(t, "set", "--dry-run", "--json", "theme", "dark")
	if err := json.Unmarshal([]byte(out), &dry); err != nil || !dry.DryRun || !dry.Changed {
		t.Fatalf("set dry-run json = %+v err=%v", dry, err)
	}
}

func TestConfigSetRejectsBadInput(t *testing.T) {
	path := configEnv(t)
	writeConfigFile(t, path, "layout = unified\n")
	before, _ := os.ReadFile(path)
	for _, args := range [][]string{
		{"set", "bogus", "1"},
		{"set", "compare", "sideways"},
		{"set", "icons", "maybe"},
		{"set", "base"},
		{"set", "theme", "dark", "extra"},
		{"set", "--json", "--jsonl", "theme", "dark"},
		{"set", "theme"},
	} {
		code, _, errs := runConfig(t, args...)
		if code != 2 {
			t.Fatalf("%v: code=%d, want 2 (stderr=%q)", args, code, errs)
		}
	}
	if after, _ := os.ReadFile(path); string(after) != string(before) {
		t.Fatalf("rejected set modified the file: %q", after)
	}
	// A malformed existing file is not rewritten silently.
	writeConfigFile(t, path, "broken line\n")
	code, _, errs := runConfig(t, "set", "theme", "dark")
	if code != 1 || !strings.Contains(errs, "expected key = value") {
		t.Fatalf("set on malformed config: code=%d errs=%q", code, errs)
	}
	if after, _ := os.ReadFile(path); string(after) != "broken line\n" {
		t.Fatalf("set rewrote malformed config: %q", after)
	}
}

func TestConfigUnsetKeys(t *testing.T) {
	path := configEnv(t)
	writeConfigFile(t, path, "# header\ntheme = dark\nlayout = split\n# tail\nicons = 0\n")
	// Unset one key, keeping comments and other keys.
	code, out, errs := runConfig(t, "unset", "--json", "theme")
	if code != 0 {
		t.Fatalf("unset: code=%d stderr=%q", code, errs)
	}
	var res configUnsetResult
	if err := json.Unmarshal([]byte(out), &res); err != nil || !res.Changed || len(res.Removed) != 1 || res.Removed[0] != "theme" {
		t.Fatalf("unset json = %+v err=%v", res, err)
	}
	raw, _ := os.ReadFile(path)
	if string(raw) != "# header\nlayout = split\n# tail\nicons = 0\n" {
		t.Fatalf("unset kept wrong text: %q", raw)
	}
	// Unset several keys at once; the result keeps only what is left.
	code, out, _ = runConfig(t, "unset", "--json", "icons", "theme")
	if code != 0 {
		t.Fatalf("unset multi: code=%d", code)
	}
	res = configUnsetResult{}
	if err := json.Unmarshal([]byte(out), &res); err != nil || len(res.Removed) != 1 || res.Removed[0] != "icons" {
		t.Fatalf("unset multi json = %+v err=%v", res, err)
	}
	raw, _ = os.ReadFile(path)
	if string(raw) != "# header\nlayout = split\n# tail\n" {
		t.Fatalf("unset multi text: %q", raw)
	}
	// Missing key is a no-op: exit 0, changed=false, text says nothing to unset.
	before, _ := os.ReadFile(path)
	code, out, _ = runConfig(t, "unset", "--json", "theme")
	var noop configUnsetResult
	if err := json.Unmarshal([]byte(out), &noop); err != nil || code != 0 || noop.Changed || len(noop.Removed) != 0 {
		t.Fatalf("unset missing = %+v code=%d err=%v", noop, code, err)
	}
	if after, _ := os.ReadFile(path); string(after) != string(before) {
		t.Fatalf("no-op unset modified file: %q", after)
	}
	code, out, _ = runConfig(t, "unset", "theme")
	if code != 0 || !strings.Contains(out, "nothing to unset") {
		t.Fatalf("unset missing text: code=%d out=%q", code, out)
	}
	// Dry-run reports and writes nothing.
	writeConfigFile(t, path, "layout = split\n")
	code, out, _ = runConfig(t, "unset", "--dry-run", "layout")
	if code != 0 || !strings.Contains(out, "would unset layout") {
		t.Fatalf("unset dry-run: code=%d out=%q", code, out)
	}
	if after, _ := os.ReadFile(path); string(after) != "layout = split\n" {
		t.Fatalf("unset dry-run modified file: %q", after)
	}
	// Unknown key exits 2 and writes nothing; no key is a usage error.
	for _, args := range [][]string{
		{"unset", "bogus"},
		{"unset", "layout", "bogus"},
		{"unset"},
		{"unset", "--json", "--jsonl", "layout"},
	} {
		code, _, errs := runConfig(t, args...)
		if code != 2 {
			t.Fatalf("%v: code=%d, want 2 (stderr=%q)", args, code, errs)
		}
	}
	if after, _ := os.ReadFile(path); string(after) != "layout = split\n" {
		t.Fatalf("rejected unset modified file: %q", after)
	}
	// Unset on a missing file is a no-op and does not create it.
	missing := configEnv(t)
	code, _, _ = runConfig(t, "unset", "theme")
	if code != 0 {
		t.Fatalf("unset missing file: code=%d", code)
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Fatalf("unset created the config file: %v", err)
	}
}

func TestConfigSetUnsetCompletionAndUsage(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		code, out, errs := runCompletion(t, shell)
		if code != 0 || errs != "" {
			t.Fatalf("%s completion: code=%d stderr=%q", shell, code, errs)
		}
		for _, sub := range []string{"set", "unset"} {
			if !strings.Contains(out, sub) {
				t.Fatalf("%s completion missing config subcommand %q", shell, sub)
			}
		}
	}
	// configUsage documents set and unset.
	path := configEnv(t)
	_ = path
	var outb, errb strings.Builder
	c := &configCLI{stdout: &outb, stderr: &errb}
	if code := c.run([]string{"--help"}); code != 0 {
		t.Fatalf("help: code=%d", code)
	}
	for _, want := range []string{"config set", "config unset", "--dry-run"} {
		if !strings.Contains(outb.String(), want) {
			t.Fatalf("config usage missing %q:\n%s", want, outb.String())
		}
	}
}
