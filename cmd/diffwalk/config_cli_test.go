package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// configEnv pins the config/env variables to a fresh XDG_CONFIG_HOME so tests
// never read the real user config or environment, and returns the config path.
func configEnv(t *testing.T) string {
	t.Helper()
	cfg := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfg)
	t.Setenv("HOME", t.TempDir())
	for _, k := range []string{"DIFFWALK_BASE", "DIFFWALK_COMPARE", "DIFFWALK_LAYOUT", "DIFFWALK_THEME", "DIFFWALK_ICONS", "DIFFWALK_WHITESPACE", "NO_COLOR", "DIFFWALK_HOME"} {
		t.Setenv(k, "")
	}
	return filepath.Join(cfg, "diffwalk", "config")
}

func writeConfigFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func runConfig(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	c := &configCLI{stdout: &out, stderr: &errb}
	return c.run(args), out.String(), errb.String()
}

func TestConfigPathAndInit(t *testing.T) {
	path := configEnv(t)
	code, out, errs := runConfig(t, "path")
	if code != 0 || !strings.Contains(out, "path: "+path) || !strings.Contains(out, "exists: no") {
		t.Fatalf("path before init: code=%d out=%q err=%q", code, out, errs)
	}
	code, out, errs = runConfig(t, "init")
	if code != 0 || !strings.Contains(out, "wrote "+path) {
		t.Fatalf("init: code=%d out=%q err=%q", code, out, errs)
	}
	raw, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(raw), "# diffwalk configuration") {
		t.Fatalf("init did not write the template: %v %q", err, raw)
	}
	// Second init must not overwrite and exits 1.
	writeConfigFile(t, path, "layout = unified\n")
	code, _, errs = runConfig(t, "init")
	if code != 1 || !strings.Contains(errs, "already exists") {
		t.Fatalf("second init: code=%d err=%q", code, errs)
	}
	if raw, _ := os.ReadFile(path); string(raw) != "layout = unified\n" {
		t.Fatalf("init overwrote the existing config: %q", raw)
	}
	// path --json and --jsonl reflect existence.
	code, out, _ = runConfig(t, "path", "--json")
	var pr configPathResult
	if code != 0 || json.Unmarshal([]byte(out), &pr) != nil || pr.Path != path || !pr.Exists {
		t.Fatalf("path --json: code=%d out=%q", code, out)
	}
	code, out, _ = runConfig(t, "path", "--jsonl")
	if code != 0 || strings.Count(strings.TrimSpace(out), "\n") != 0 || !strings.Contains(out, `"exists":true`) {
		t.Fatalf("path --jsonl: code=%d out=%q", code, out)
	}
	if code, _, _ := runConfig(t, "path", "--json", "--jsonl"); code != 2 {
		t.Fatalf("json+jsonl should exit 2, got %d", code)
	}
	if code, _, _ := runConfig(t, "bogus"); code != 2 {
		t.Fatalf("unknown subcommand should exit 2, got %d", code)
	}
}

func TestConfigShowSourcesAndPriority(t *testing.T) {
	path := configEnv(t)
	writeConfigFile(t, path, "# comment\nlayout = unified\ncompare = three-dot\nicons = 0\nwhitespace = ignore\n")
	t.Setenv("DIFFWALK_THEME", "dark")
	t.Setenv("DIFFWALK_LAYOUT", "") // env empty -> config wins
	code, out, errs := runConfig(t, "show")
	if code != 0 {
		t.Fatalf("show: code=%d err=%q", code, errs)
	}
	for _, want := range []string{
		"layout: unified (config)",
		"compare: three-dot (config)",
		"theme: dark (env)",
		"icons: off (config)",
		"whitespace: on (config)",
		"base: (auto) (default)",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("show missing %q:\n%s", want, out)
		}
	}
	// Env overrides config.
	t.Setenv("DIFFWALK_LAYOUT", "split")
	t.Setenv("DIFFWALK_COMPARE", "two-dot")
	t.Setenv("DIFFWALK_WHITESPACE", "off")
	code, out, _ = runConfig(t, "show", "--json")
	if code != 0 {
		t.Fatalf("show --json code=%d", code)
	}
	var res configShowResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("show --json: %v\n%s", err, out)
	}
	if res.Settings["layout"].Value != "split" || res.Settings["layout"].Source != "env" {
		t.Fatalf("layout = %+v", res.Settings["layout"])
	}
	if res.Settings["compare"].Value != "two-dot" || res.Settings["compare"].Source != "env" {
		t.Fatalf("compare = %+v", res.Settings["compare"])
	}
	if res.Settings["whitespace"].Value != "off" || res.Settings["whitespace"].Source != "env" {
		t.Fatalf("whitespace = %+v", res.Settings["whitespace"])
	}
	if res.Settings["icons"].Value != "off" || res.Settings["icons"].Source != "config" {
		t.Fatalf("icons = %+v", res.Settings["icons"])
	}
	// jsonl order and shape.
	code, out, _ = runConfig(t, "show", "--jsonl")
	if code != 0 {
		t.Fatalf("show --jsonl code=%d", code)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 6 {
		t.Fatalf("jsonl lines = %d: %q", len(lines), out)
	}
	var order []string
	for _, ln := range lines {
		var sl configSettingLineJSON
		if err := json.Unmarshal([]byte(ln), &sl); err != nil {
			t.Fatalf("jsonl line %q: %v", ln, err)
		}
		order = append(order, sl.Key)
	}
	if strings.Join(order, ",") != "base,compare,layout,theme,icons,whitespace" {
		t.Fatalf("jsonl order = %v", order)
	}
}

func TestConfigShowInvalidFileFails(t *testing.T) {
	path := configEnv(t)
	writeConfigFile(t, path, "layout = unified\ncompare = bogus\n")
	code, _, errs := runConfig(t, "show")
	if code != 1 || !strings.Contains(errs, "line 2") {
		t.Fatalf("invalid config: code=%d err=%q", code, errs)
	}
}

func TestConfigShowNormalizesAndNOColor(t *testing.T) {
	path := configEnv(t)
	// Invalid env values are ignored by the TUI and reported as the default.
	t.Setenv("DIFFWALK_LAYOUT", "grid")
	t.Setenv("DIFFWALK_THEME", "solarized")
	code, out, _ := runConfig(t, "show")
	if code != 0 {
		t.Fatalf("show: code=%d", code)
	}
	for _, want := range []string{"layout: auto (default)", "theme: auto (default)"} {
		if !strings.Contains(out, want) {
			t.Fatalf("show missing %q:\n%s", want, out)
		}
	}
	// DIFFWALK_ICONS=false keeps icons on in the TUI (only "0" turns them off),
	// and show mirrors that.
	t.Setenv("DIFFWALK_LAYOUT", "")
	t.Setenv("DIFFWALK_THEME", "")
	t.Setenv("DIFFWALK_ICONS", "false")
	if _, out, _ = runConfig(t, "show"); !strings.Contains(out, "icons: on (env)") {
		t.Fatalf("DIFFWALK_ICONS=false should report on:\n%s", out)
	}
	t.Setenv("DIFFWALK_ICONS", "0")
	if _, out, _ = runConfig(t, "show"); !strings.Contains(out, "icons: off (env)") {
		t.Fatalf("DIFFWALK_ICONS=0 should report off:\n%s", out)
	}
	// NO_COLOR beats theme and is reported as mono from env.
	t.Setenv("DIFFWALK_THEME", "dark")
	t.Setenv("NO_COLOR", "1")
	if _, out, _ = runConfig(t, "show"); !strings.Contains(out, "theme: mono (env)") {
		t.Fatalf("NO_COLOR should report theme mono:\n%s", out)
	}
	// -h on a subcommand prints usage and exits 0.
	code, out, _ = runConfig(t, "show", "-h")
	if code != 0 || !strings.Contains(out, "diffwalk config show") {
		t.Fatalf("show -h: code=%d out=%q", code, out)
	}
	if code, _, _ = runConfig(t, "init", "-h"); code != 0 {
		t.Fatalf("init -h: code=%d", code)
	}
	if code, _, _ = runConfig(t, "path", "--bogus"); code != 2 {
		t.Fatalf("path --bogus: code=%d", code)
	}
	// A config file value "whitespace = off" (from the init template) parses.
	writeConfigFile(t, path, "whitespace = off\n")
	if code, out, errs := runConfig(t, "show"); code != 0 || !strings.Contains(out, "whitespace: off (config)") {
		t.Fatalf("whitespace=off config: code=%d out=%q err=%q", code, out, errs)
	}
}

// configRepo builds a repo with a feature branch and returns its dir.
func configRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q", "-b", "master")
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\n"), 0o644)
	run("add", "-A")
	run("commit", "-qm", "base")
	run("checkout", "-qb", "feature/x")
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("two\n"), 0o644)
	run("add", "b.txt")
	run("commit", "-qm", "feature")
	os.WriteFile(filepath.Join(dir, "b.txt"), []byte("two\nthree\n"), 0o644)
	return dir
}

func TestConfigFileDrivesStatsScopeAndIgnoreWhitespaceErrors(t *testing.T) {
	path := configEnv(t)
	dir := configRepo(t)
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	// Config selects three-dot: the stats JSON compare must follow it.
	writeConfigFile(t, path, "compare = three-dot\n")
	code, out, errs := runStats(t, dir, "--json")
	if code != 0 {
		t.Fatalf("stats: code=%d err=%q", code, errs)
	}
	var res statsResult
	if err := json.Unmarshal([]byte(out), &res); err != nil || res.Compare != "three-dot" {
		t.Fatalf("stats did not use config compare: %v\n%s", err, out)
	}
	// Env overrides config.
	t.Setenv("DIFFWALK_COMPARE", "two-dot")
	code, out, _ = runStats(t, dir, "--json")
	if code != 0 || json.Unmarshal([]byte(out), &res) != nil || res.Compare != "two-dot" {
		t.Fatalf("env did not override config compare:\n%s", out)
	}
	t.Setenv("DIFFWALK_COMPARE", "")
	// Broken config: deriveScope reports it instead of silently falling back
	// to defaults (stats reports it through cliIgnoreWhitespace first with
	// exit 2; mark list does not consult whitespace without the flag and
	// reaches deriveScope with exit 1).
	writeConfigFile(t, path, "compare = bogus\n")
	code, _, errs = runStats(t, dir)
	if code != 1 || !strings.Contains(errs, "line 1") {
		t.Fatalf("stats with broken config: code=%d err=%q", code, errs)
	}
	// With the whitespace flag given, cliIgnoreWhitespace does not read the
	// config; deriveStatsScope must still report the broken file instead of
	// falling back to HEAD.
	code, _, errs = runStats(t, dir, "--ignore-whitespace")
	if code != 1 || !strings.Contains(errs, "line 1") {
		t.Fatalf("stats --ignore-whitespace with broken config: code=%d err=%q", code, errs)
	}
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	cc := &commentCLI{stdout: &bytes.Buffer{}, stderr: &bytes.Buffer{}, dir: dir}
	if ccode := cc.run([]string{"list"}); ccode != 1 {
		t.Fatalf("comment list with broken config: code=%d", ccode)
	}
	// cliIgnoreWhitespace surfaces the config error when the env is unset.
	pf, _ := parseFlags([]string{}, nil, []string{"ignore-whitespace", "no-ignore-whitespace"})
	if _, err := cliIgnoreWhitespace(pf); err == nil || !strings.Contains(err.Error(), "line 1") {
		t.Fatalf("cliIgnoreWhitespace err = %v", err)
	}
	// The flag still works without reading the config.
	pf, _ = parseFlags([]string{"--ignore-whitespace"}, nil, []string{"ignore-whitespace", "no-ignore-whitespace"})
	if ws, err := cliIgnoreWhitespace(pf); err != nil || !ws {
		t.Fatalf("flag with broken config: ws=%v err=%v", ws, err)
	}
}

func TestConfigFileWhitespaceDefaultForStats(t *testing.T) {
	path := configEnv(t)
	dir := configRepo(t)
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	// Make a.txt (committed as "one\n" on master) differ only by leading
	// whitespace so ignore-whitespace hides it; b.txt stays a real change.
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte(" one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	writeConfigFile(t, path, "whitespace = ignore\n")
	code, out, errs := runStats(t, dir, "--json")
	if code != 0 {
		t.Fatalf("stats: code=%d err=%q", code, errs)
	}
	var res statsResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatal(err)
	}
	if !res.IgnoreWhitespace || res.Files.Total != 1 {
		t.Fatalf("config whitespace not applied: %+v", res)
	}
	// --no-ignore-whitespace overrides the config default (fresh struct: the
	// omitempty ignoreWhitespace key is absent when off).
	code, out, _ = runStats(t, dir, "--json", "--no-ignore-whitespace")
	var res2 statsResult
	if code != 0 || json.Unmarshal([]byte(out), &res2) != nil || res2.IgnoreWhitespace || res2.Files.Total != 2 {
		t.Fatalf("--no-ignore-whitespace did not override config: code=%d\n%s", code, out)
	}
}

func TestDoctorReportsConfigFile(t *testing.T) {
	dir, _ := doctorRepo(t)
	cfgDir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", cfgDir)
	path := filepath.Join(cfgDir, "diffwalk", "config")
	writeConfigFile(t, path, "layout = unified\n")
	code, out, errs := runDoctor(t, dir)
	if code != 0 {
		t.Fatalf("doctor: code=%d err=%q", code, errs)
	}
	if !strings.Contains(out, "config: "+path) {
		t.Fatalf("doctor env line missing config path:\n%s", out)
	}
	writeConfigFile(t, path, "layout = bogus\n")
	code, out, _ = runDoctor(t, dir)
	if code != 0 || !strings.Contains(out, "config invalid") || !strings.Contains(out, "warn") {
		t.Fatalf("doctor with invalid config: code=%d\n%s", code, out)
	}
}

func TestCompletionCoversConfig(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		code, out, errs := runCompletion(t, shell)
		if code != 0 || errs != "" {
			t.Fatalf("%s: code=%d err=%q", shell, code, errs)
		}
		for _, w := range []string{"config", "show"} {
			if !strings.Contains(out, w) {
				t.Fatalf("%s script missing %q", shell, w)
			}
		}
	}
}
