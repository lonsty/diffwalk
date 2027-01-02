package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runCompletion(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	c := &completionCLI{stdout: &out, stderr: &errb}
	return c.run(args), out.String(), errb.String()
}

func TestCompletionScriptsCoverSubcommandsAndFlags(t *testing.T) {
	wantSubs := []string{"comment", "ignore", "mark", "bookmark", "completion", "doctor", "stats",
		"list", "export", "sessions", "send", "scopes", "summary", "review", "show", "reply", "edit", "add", "move", "resolve", "reopen", "delete",
		"check", "rules", "path", "init", "remove", "clear", "checks", "prune"}
	wantFlags := []string{"--json", "--status", "--base", "--head", "--compare", "--scope", "--dry-run", "--stale", "--markdown", "--check"}
	for _, shell := range []string{"bash", "zsh", "fish"} {
		code, out, errs := runCompletion(t, shell)
		if code != 0 || errs != "" {
			t.Fatalf("%s: code=%d stderr=%q", shell, code, errs)
		}
		for _, w := range wantSubs {
			if !strings.Contains(out, w) {
				t.Fatalf("%s script missing %q", shell, w)
			}
		}
		for _, f := range wantFlags {
			if !strings.Contains(out, f) {
				t.Fatalf("%s script missing flag %q", shell, f)
			}
		}
		// Value hints for --compare and --status appear in each shell.
		for _, h := range []string{"two-dot", "three-dot", "resolved", "outdated"} {
			if !strings.Contains(out, h) {
				t.Fatalf("%s script missing value hint %q", shell, h)
			}
		}
	}
}

func TestCompletionShellSpecificShapes(t *testing.T) {
	_, bash, _ := runCompletion(t, "bash")
	if !strings.Contains(bash, "complete -F _diffwalk_complete diffwalk") || !strings.Contains(bash, "_diffwalk_complete()") {
		t.Fatalf("bash script missing function/registration:\n%s", bash[:min(300, len(bash))])
	}
	if !strings.Contains(bash, "--compare") || !strings.Contains(bash, "two-dot") {
		t.Fatalf("bash script missing top-level --compare value hints")
	}
	_, zsh, _ := runCompletion(t, "zsh")
	if !strings.HasPrefix(zsh, "#compdef diffwalk") || !strings.Contains(zsh, "compdef _diffwalk diffwalk") {
		t.Fatalf("zsh script shape wrong:\n%s", zsh[:min(200, len(zsh))])
	}
	// zsh compadd must use `--` before leading-dash words (otherwise zsh reads
	// -h as an option and prints "bad option: -h").
	if strings.Contains(zsh, "compadd '-h'") {
		t.Fatalf("zsh compadd does not guard leading dashes:\n%s", zsh)
	}
	if !strings.Contains(zsh, "compadd -- '--json'") && !strings.Contains(zsh, "compadd -- '--help'") {
		t.Fatalf("zsh compadd missing -- guard for leading-dash words")
	}
	_, fish, _ := runCompletion(t, "fish")
	if !strings.Contains(fish, "complete -c diffwalk") || !strings.Contains(fish, "__fish_use_subcommand") {
		t.Fatalf("fish script shape wrong:\n%s", fish[:min(300, len(fish))])
	}
	// fish must not globally disable file completion (-f on the bare command).
	if strings.Contains(fish, "complete -c diffwalk -f\n") {
		t.Fatalf("fish script disables file completion globally")
	}
	// fish lists `completion` exactly once as a subcommand candidate.
	if strings.Count(fish, "-a 'completion doctor stats help version comment ignore mark bookmark config'") != 1 {
		t.Fatalf("fish top-level subcommand list wrong")
	}
	// help topics are completed after "diffwalk help".
	if !strings.Contains(fish, "__fish_seen_subcommand_from help") || !strings.Contains(fish, "keys") {
		t.Fatalf("fish help topic completion missing")
	}
	if !strings.Contains(bash, "helpCompletion") && !strings.Contains(bash, "help\" ]]") {
		t.Fatalf("bash help topic completion missing")
	}
}

func TestCompletionDoesNotAdvertiseInvalidFlags(t *testing.T) {
	// `diffwalk comment <TAB>` must not offer top-level flags as subcommands;
	// it offers the sub names plus help.
	for _, shell := range []string{"bash", "zsh", "fish"} {
		_, out, _ := runCompletion(t, shell)
		// The sub-level word list for comment (from the script body) must not
		// contain --json or --version.
		for _, line := range strings.Split(out, "\n") {
			if (strings.Contains(line, "comment)") || strings.Contains(line, "__fish_seen_subcommand_from comment'")) && strings.Contains(line, "--json") {
				t.Fatalf("%s advertises a top-level flag at the subcommand level: %s", shell, line)
			}
			// Sub-subcommand flag lists must not prepend -h/--help (the CLI
			// parsers do not accept --help there).
			if strings.Contains(line, "comment list") || strings.Contains(line, `"comment:list"`) || strings.Contains(line, "comment:list") {
				if strings.Contains(line, "--help") {
					t.Fatalf("%s advertises --help for comment list: %s", shell, line)
				}
			}
		}
	}
}

func TestCompletionUsageAndErrors(t *testing.T) {
	if code, _, errs := runCompletion(t); code != 2 || !strings.Contains(errs, "USAGE") {
		t.Fatalf("no args: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := runCompletion(t, "powershell"); code != 2 || !strings.Contains(errs, "USAGE") || !strings.Contains(errs, "unknown shell") {
		t.Fatalf("unknown shell: code=%d stderr=%q", code, errs)
	}
	if code, out, _ := runCompletion(t, "help"); code != 0 || !strings.Contains(out, "USAGE") {
		t.Fatalf("help: code=%d out=%q", code, out)
	}
	if code, _, errs := runCompletion(t, "bash", "extra"); code != 2 || !strings.Contains(errs, "unexpected argument") {
		t.Fatalf("extra arg: code=%d stderr=%q", code, errs)
	}
}

func TestCompletionReadOnlyOutsideRepo(t *testing.T) {
	home := t.TempDir()
	cfg := t.TempDir()
	nonRepo := t.TempDir()
	t.Setenv("DIFFWALK_HOME", home)
	t.Setenv("XDG_CONFIG_HOME", cfg)
	code, out, errs := runCompletion(t, "bash")
	if code != 0 || errs != "" || !strings.Contains(out, "complete -F") {
		t.Fatalf("completion in non-repo: code=%d stderr=%q", code, errs)
	}
	if entries, _ := os.ReadDir(home); len(entries) != 0 {
		t.Fatalf("completion wrote into DIFFWALK_HOME: %v", entries)
	}
	if entries, _ := os.ReadDir(cfg); len(entries) != 0 {
		t.Fatalf("completion wrote into XDG_CONFIG_HOME: %v", entries)
	}
	if _, err := os.Stat(filepath.Join(nonRepo, "diffwalk.db")); !os.IsNotExist(err) {
		t.Fatalf("completion created a database: %v", err)
	}
}

func TestCompletionUsageLineInHelp(t *testing.T) {
	// The top-level usage head advertises the completion subcommand.
	if !strings.Contains(usageHead, "completion    print a bash, zsh or fish completion script") {
		t.Fatalf("usageHead missing completion line")
	}
	if !strings.Contains(usageHead, "help          show help for a command, the full key list (help keys) or top-level help (help ?)") {
		t.Fatalf("usageHead missing help line")
	}
}

// TestCompletionValueOptionOnlyOffersItsValues guards that after a
// value-taking option each shell offers only that option's values (or
// nothing for free-form options) instead of the subcommand's flag list.
func TestCompletionValueOptionOnlyOffersItsValues(t *testing.T) {
	cases := []struct {
		shell string
		want  []string
	}{
		{"bash", []string{
			`--sort) COMPREPLY=( $(compgen -W "path line created updated status replies author unresolved open outdated" -- "${cur}") ); return 0 ;;`,
			`--status) COMPREPLY=( $(compgen -W "open resolved outdated unresolved" -- "${cur}") ); return 0 ;;`,
			"--base|--head|--path|--depth|--limit|--offset) return 0 ;;",
		}},
		{"zsh", []string{
			`--sort) compadd -- path line created updated status replies author unresolved open outdated ; return ;;`,
			`--status) compadd -- open resolved outdated unresolved ; return ;;`,
			`--base|--head|--path|--depth|--limit|--offset) return ;;`,
		}},
		{"fish", []string{
			`__fish_prev_arg_in --sort' -l 'sort' -x -a 'path line created updated status replies author unresolved open outdated'`,
			`__fish_prev_arg_in --status' -l 'status' -x -a 'open resolved outdated unresolved'`,
			`__fish_seen_subcommand_from stats; and not __fish_prev_arg_in --base --head --path --depth --limit --offset --sort --compare' -a '--json --jsonl --by-dir --by-status --by-file --reverse`,
		}},
	}
	for _, tc := range cases {
		_, out, _ := runCompletion(t, tc.shell)
		for _, want := range tc.want {
			if !strings.Contains(out, want) {
				t.Fatalf("%s script missing value completion rule:\n%s", tc.shell, want)
			}
		}
		// send --status offers only open.
		if tc.shell == "bash" && !strings.Contains(out, `"comment:send") case "${prev}" in --status) COMPREPLY=( $(compgen -W "open" -- "${cur}") ); return 0 ;;`) {
			t.Fatalf("bash send --status rule should offer only open")
		}
		if tc.shell == "zsh" && !strings.Contains(out, `"comment:send") case "${words[CURRENT-1]}" in --status) compadd -- open ; return ;;`) {
			t.Fatalf("zsh send --status rule should offer only open")
		}
		if tc.shell == "fish" && !strings.Contains(out, `__fish_prev_arg_in --status' -l 'status' -x -a 'open'`) {
			t.Fatalf("fish send --status rule should offer only open")
		}
	}
}

// TestCompletionNoDuplicateValueWords guards the flag lists no longer mix
// value words next to the flags (values come only from the value rules).
func TestCompletionNoDuplicateValueWords(t *testing.T) {
	_, bashOut, _ := runCompletion(t, "bash")
	if !strings.Contains(bashOut, `"comment:list") case "${prev}" in --sort)`) {
		t.Fatalf("bash comment:list missing --sort value rule")
	}
	if strings.Contains(bashOut, `COMPREPLY=( $(compgen -W "--json --jsonl --count --sort --reverse --limit --offset --status --path --author --text --since --until --scope --base --head --compare path line`) {
		t.Fatalf("bash comment:list still mixes --sort values into the flag list")
	}
	_, zshOut, _ := runCompletion(t, "zsh")
	if strings.Contains(zshOut, `'--compare' 'path' 'line'`) {
		t.Fatalf("zsh flag list still mixes values next to flags")
	}
}

// TestCompletionScriptsPassShellSyntax runs bash -n and zsh -n over the
// generated scripts so malformed shell cannot ship.
func TestCompletionScriptsPassShellSyntax(t *testing.T) {
	job := t.TempDir()
	bashPath := filepath.Join(job, "comp.bash")
	zshPath := filepath.Join(job, "comp.zsh")
	_, bashScript, _ := runCompletion(t, "bash")
	_, zshScript, _ := runCompletion(t, "zsh")
	if err := os.WriteFile(bashPath, []byte(bashScript), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(zshPath, []byte(zshScript), 0o644); err != nil {
		t.Fatal(err)
	}
	if bashBin, err := exec.LookPath("bash"); err == nil {
		if out, err := exec.Command(bashBin, "-n", bashPath).CombinedOutput(); err != nil {
			t.Fatalf("bash -n failed: %v\n%s", err, out)
		}
	} else {
		t.Log("bash not found; skipping bash -n")
	}
	if zshBin, err := exec.LookPath("zsh"); err == nil {
		if out, err := exec.Command(zshBin, "-n", zshPath).CombinedOutput(); err != nil {
			t.Fatalf("zsh -n failed: %v\n%s", err, out)
		}
	} else {
		t.Log("zsh not found; skipping zsh -n")
	}
}

// TestCompletionStatsOmitsScope guards stats does not advertise --scope: the
// stats CLI rejects it as unsupported. It checks the stats blocks/flag list
// structurally (bash/zsh stats case arm, fish stats flag/list lines).
func TestCompletionStatsOmitsScope(t *testing.T) {
	_, bash, _ := runCompletion(t, "bash")
	_, zsh, _ := runCompletion(t, "zsh")
	_, fish, _ := runCompletion(t, "fish")
	// bash and zsh: lines from the stats guard until the closing `fi`.
	checkBlocks := func(shell, script string) {
		lines := strings.Split(script, "\n")
		inStats := false
		for _, line := range lines {
			if strings.Contains(line, `"${cmd}" == "stats"`) {
				inStats = true
				continue
			}
			if inStats {
				if strings.HasPrefix(strings.TrimSpace(line), "fi") {
					inStats = false
					continue
				}
				if strings.Contains(line, "--scope") {
					t.Fatalf("%s stats completion advertises unsupported --scope: %s", shell, line)
				}
			}
		}
	}
	checkBlocks("bash", bash)
	checkBlocks("zsh", zsh)
	for _, line := range strings.Split(fish, "\n") {
		if strings.Contains(line, "__fish_seen_subcommand_from stats") && strings.Contains(line, "--scope") {
			t.Fatalf("fish stats completion advertises unsupported --scope: %s", line)
		}
	}
}

// completionGroupByName looks a group up by name so tests do not depend on
// the declaration order of completionGroups.
func completionGroupByName(name string) completionGroup {
	for _, g := range completionGroups {
		if g.name == name {
			return g
		}
	}
	return completionGroup{}
}
