package main

import (
	"bytes"
	"os"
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
	wantSubs := []string{"comment", "ignore", "mark", "completion", "doctor", "stats",
		"list", "export", "sessions", "send", "scopes", "summary", "review", "show", "reply", "edit", "add", "move", "resolve", "reopen", "delete",
		"check", "rules", "path", "init", "remove", "clear"}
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
	if strings.Count(fish, "-a 'completion doctor stats comment ignore mark config'") != 1 {
		t.Fatalf("fish top-level subcommand list wrong")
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
	if code, _, errs := runCompletion(t); code != 2 || !strings.Contains(errs, "usage:") {
		t.Fatalf("no args: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := runCompletion(t, "powershell"); code != 2 || !strings.Contains(errs, "usage:") || !strings.Contains(errs, "unknown shell") {
		t.Fatalf("unknown shell: code=%d stderr=%q", code, errs)
	}
	if code, out, _ := runCompletion(t, "help"); code != 0 || !strings.Contains(out, "usage:") {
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
	if !strings.Contains(usageHead, "diffwalk completion <bash|zsh|fish>") {
		t.Fatalf("usageHead missing completion line")
	}
}
