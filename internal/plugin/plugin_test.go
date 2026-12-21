// Package plugin_test exercises the Claude Code plugin bundled in
// claude-plugin/. The plugin is a slash command plus a shell script; the
// tests drive the script with fake tmux and diffwalk binaries so they run on
// any machine without a terminal multiplexer.
package plugin_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func scriptPath(t *testing.T) string {
	t.Helper()
	p, err := filepath.Abs(filepath.Join("..", "..", "claude-plugin", "scripts", "open-diffwalk.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("plugin script missing: %v", err)
	}
	return p
}

// pluginEnv builds a temp PATH containing fake diffwalk and tmux scripts.
// tmux records split-window argv (one arg per line) into tmuxArgs and prints
// paneID; list-clients prints the contents of tmuxClients (when present).
type pluginEnv struct {
	dir         string
	pathDir     string
	tmuxArgs    string
	tmuxClients string
	home        string
}

func newPluginEnv(t *testing.T) *pluginEnv {
	t.Helper()
	base := t.TempDir()
	pathDir := filepath.Join(base, "bin")
	home := filepath.Join(base, "home")
	if err := os.MkdirAll(pathDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	tmuxArgs := filepath.Join(base, "tmux.args")
	tmuxClients := filepath.Join(base, "tmux.clients")
	tmuxScript := "#!/bin/sh\n" +
		"case \"$1\" in\n" +
		"list-clients)\n" +
		"  if [ -f " + tmuxClients + " ]; then cat " + tmuxClients + "; fi\n" +
		"  ;;\n" +
		"split-window)\n" +
		"  printf '%s\\n' \"$@\" > " + tmuxArgs + "\n" +
		"  printf '%%9\\n'\n" +
		"  ;;\n" +
		"esac\n"
	writeExec(t, filepath.Join(pathDir, "diffwalk"), "#!/bin/sh\nexit 0\n")
	writeExec(t, filepath.Join(pathDir, "tmux"), tmuxScript)
	return &pluginEnv{dir: base, pathDir: pathDir, tmuxArgs: tmuxArgs, tmuxClients: tmuxClients, home: home}
}

// setClients configures what the fake tmux list-clients prints.
func (e *pluginEnv) setClients(t *testing.T, output string) {
	t.Helper()
	if err := os.WriteFile(e.tmuxClients, []byte(output), 0o644); err != nil {
		t.Fatal(err)
	}
}

func writeExec(t *testing.T, path, body string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
}

// run executes the plugin script with a controlled environment and returns
// stdout, stderr and the exit code.
func (e *pluginEnv) run(t *testing.T, cwd string, extraEnv ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command("bash", scriptPath(t))
	cmd.Dir = cwd
	env := []string{
		"PATH=" + e.pathDir + ":/usr/bin:/bin",
		"HOME=" + e.home,
		"PWD=" + cwd,
	}
	env = append(env, extraEnv...)
	cmd.Env = env
	var out, errOut strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("run script: %v", err)
		}
	}
	return out.String(), errOut.String(), code
}

func (e *pluginEnv) tmuxArgList(t *testing.T) []string {
	t.Helper()
	raw, err := os.ReadFile(e.tmuxArgs)
	if err != nil {
		t.Fatalf("fake tmux did not run: %v", err)
	}
	lines := strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
	return lines
}

func TestOpenInExplicitDirectory(t *testing.T) {
	e := newPluginEnv(t)
	out, errOut, code := e.run(t, e.dir, "TMUX=/tmp/tmux-1/default,1,0")
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, errOut)
	}
	if !strings.Contains(out, "opened diffwalk in pane %9 at "+e.dir) {
		t.Fatalf("output should report the pane and directory: %q", out)
	}
	// Without an argument the current directory is used (not a git repo).
	args := e.tmuxArgList(t)
	wantSub := []string{"split-window", "-h", "-d", "-l", "50%", "-c", e.dir}
	if !containsSeq(args, wantSub) {
		t.Fatalf("tmux args = %v, want %v", args, wantSub)
	}
	if got := args[len(args)-1]; got != "'"+filepath.Join(e.pathDir, "diffwalk")+"'" {
		t.Fatalf("diffwalk binary arg = %q, want single-quoted path", got)
	}
}

func TestOpenUsesGitWorkTree(t *testing.T) {
	e := newPluginEnv(t)
	repo := filepath.Join(e.dir, "repo")
	sub := filepath.Join(repo, "pkg", "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("git", "init", "-q")
	cmd.Dir = repo
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}
	_, errOut, code := e.run(t, sub, "TMUX=/tmp/tmux-1/default,1,0")
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, errOut)
	}
	args := e.tmuxArgList(t)
	wantSub := []string{"-c", repo}
	if !containsSeq(args, wantSub) {
		t.Fatalf("tmux args = %v, want -c %s", args, repo)
	}
}

func TestOpenFallsBackToClaudeProjectDir(t *testing.T) {
	e := newPluginEnv(t)
	proj := filepath.Join(e.dir, "proj")
	if err := os.MkdirAll(proj, 0o755); err != nil {
		t.Fatal(err)
	}
	_, errOut, code := e.run(t, e.dir, "TMUX=/tmp/tmux-1/default,1,0", "CLAUDE_PROJECT_DIR="+proj)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, errOut)
	}
	args := e.tmuxArgList(t)
	if !containsSeq(args, []string{"-c", proj}) {
		t.Fatalf("tmux args = %v, want -c %s", args, proj)
	}
}

func TestOpenExplicitDirectoryArg(t *testing.T) {
	e := newPluginEnv(t)
	repo := filepath.Join(e.dir, "explicit")
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	// The plugin command passes the directory as "$ARGUMENTS" after the
	// script path; run the script directly with the same positional form.
	cmd := exec.Command("bash", scriptPath(t), repo)
	cmd.Dir = e.dir
	cmd.Env = []string{
		"PATH=" + e.pathDir + ":/usr/bin:/bin",
		"HOME=" + e.home,
		"PWD=" + e.dir,
		"TMUX=/tmp/tmux-1/default,1,0",
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("script with dir arg failed: %v\n%s", err, out)
	}
	args := e.tmuxArgList(t)
	if !containsSeq(args, []string{"-c", repo}) {
		t.Fatalf("tmux args = %v, want -c %s", args, repo)
	}
}

func TestOpenInvalidDirectoryArg(t *testing.T) {
	e := newPluginEnv(t)
	cmd := exec.Command("bash", scriptPath(t), filepath.Join(e.dir, "missing"))
	cmd.Dir = e.dir
	cmd.Env = []string{"PATH=" + e.pathDir + ":/usr/bin:/bin", "HOME=" + e.home, "PWD=" + e.dir}
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("missing dir arg should fail: %s", out)
	}
	if !strings.Contains(string(out), "not a directory") {
		t.Fatalf("error should name the bad directory: %s", out)
	}
}

func TestOpenWithoutTmuxPrintsHint(t *testing.T) {
	e := newPluginEnv(t)
	out, errOut, code := e.run(t, e.dir)
	if code != 0 {
		t.Fatalf("missing tmux should exit 0, got %d (stderr %q)", code, errOut)
	}
	if !strings.Contains(out, "tmux is needed") || !strings.Contains(out, e.dir) {
		t.Fatalf("output should explain tmux and the directory: %q", out)
	}
	if _, err := os.Stat(e.tmuxArgs); err == nil {
		t.Fatal("split-window must not be called without tmux clients")
	}
}

// TestOpenFallsBackToAttachedTmuxClient guards the background-session case:
// TMUX is unset but tmux has an attached, focused client, so the script
// targets that client's session instead of reporting missing tmux.
func TestOpenFallsBackToAttachedTmuxClient(t *testing.T) {
	e := newPluginEnv(t)
	e.setClients(t, "other attached\ncc attached,focused,UTF-8\n")
	out, errOut, code := e.run(t, e.dir)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, errOut)
	}
	if !strings.Contains(out, "opened diffwalk in pane %9 at "+e.dir) {
		t.Fatalf("output should report the opened pane: %q", out)
	}
	args := e.tmuxArgList(t)
	if !containsSeq(args, []string{"-t", "cc"}) {
		t.Fatalf("tmux args = %v, want -t cc (focused client session)", args)
	}
	wantSub := []string{"split-window", "-h", "-d", "-l", "50%", "-t", "cc", "-c", e.dir}
	if !containsSeq(args, wantSub) {
		t.Fatalf("tmux args = %v, want %v", args, wantSub)
	}
}

// TestOpenFocusedFlagNotMatchedBySessionName guards that a session whose
// name contains "focused" is not picked over the actually focused client.
func TestOpenFocusedFlagNotMatchedBySessionName(t *testing.T) {
	e := newPluginEnv(t)
	e.setClients(t, "focused-dev attached\ncc attached,focused,UTF-8\n")
	_, errOut, code := e.run(t, e.dir)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, errOut)
	}
	args := e.tmuxArgList(t)
	if !containsSeq(args, []string{"-t", "cc"}) {
		t.Fatalf("tmux args = %v, want -t cc (flags column focused)", args)
	}
}

// TestOpenAttachedClientWithoutFocusedPicksFirst guards the fallback when no
// client is marked focused: the first attached client session is used.
func TestOpenAttachedClientWithoutFocusedPicksFirst(t *testing.T) {
	e := newPluginEnv(t)
	e.setClients(t, "first attached\nsecond attached\n")
	_, errOut, code := e.run(t, e.dir)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, errOut)
	}
	args := e.tmuxArgList(t)
	if !containsSeq(args, []string{"-t", "first"}) {
		t.Fatalf("tmux args = %v, want -t first", args)
	}
}

// TestOpenNoClientsWithoutTMUXPrintsHint guards the hint when tmux has no
// attached clients at all.
func TestOpenNoClientsWithoutTMUXPrintsHint(t *testing.T) {
	e := newPluginEnv(t)
	e.setClients(t, "")
	out, errOut, code := e.run(t, e.dir)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, errOut)
	}
	if !strings.Contains(out, "tmux is needed") {
		t.Fatalf("output should explain tmux is needed: %q", out)
	}
	if _, err := os.Stat(e.tmuxArgs); err == nil {
		t.Fatal("split-window must not be called when no clients are attached")
	}
}

// TestOpenMissingTmuxBinaryPrintsHint guards the minimal PATH case: TMUX is
// set but no tmux binary is reachable, so the script hints instead of
// reporting a bare split failure.
func TestOpenMissingTmuxBinaryPrintsHint(t *testing.T) {
	e := newPluginEnv(t)
	if err := os.Remove(filepath.Join(e.pathDir, "tmux")); err != nil {
		t.Fatal(err)
	}
	// The control environment has TMUX set but no tmux reachable on PATH,
	// so the missing-binary branch is exercised regardless of where tmux is
	// installed on the machine.
	cmd := exec.Command("bash", scriptPath(t))
	cmd.Dir = e.dir
	cmd.Env = []string{
		"PATH=" + e.pathDir,
		"HOME=" + e.home,
		"PWD=" + e.dir,
		"TMUX=/tmp/tmux-1/default,1,0",
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("missing tmux should exit 0: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "tmux is needed") {
		t.Fatalf("output should explain tmux is needed: %q", out)
	}
}

func TestOpenWithoutDiffwalkPrintsInstallHint(t *testing.T) {
	e := newPluginEnv(t)
	if err := os.Remove(filepath.Join(e.pathDir, "diffwalk")); err != nil {
		t.Fatal(err)
	}
	out, errOut, code := e.run(t, e.dir, "TMUX=/tmp/tmux-1/default,1,0")
	if code != 0 {
		t.Fatalf("missing diffwalk should exit 0, got %d (stderr %q)", code, errOut)
	}
	if !strings.Contains(out, "go install github.com/lonsty/diffwalk/cmd/diffwalk@latest") {
		t.Fatalf("output should show the install command: %q", out)
	}
}

func TestOpenPaneSizeOverrideAndTmuxFailure(t *testing.T) {
	e := newPluginEnv(t)
	_, _, code := e.run(t, e.dir, "TMUX=/tmp/tmux-1/default,1,0", "DIFFWALK_PANE_SIZE=60%")
	if code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	args := e.tmuxArgList(t)
	if !containsSeq(args, []string{"-l", "60%"}) {
		t.Fatalf("tmux args = %v, want -l 60%%", args)
	}
	// A failing tmux prints the manual hint and still exits 0.
	writeExec(t, filepath.Join(e.pathDir, "tmux"), "#!/bin/sh\nexit 1\n")
	out, _, code := e.run(t, e.dir, "TMUX=/tmp/tmux-1/default,1,0")
	if code != 0 || !strings.Contains(out, "tmux split failed") {
		t.Fatalf("tmux failure should hint and exit 0: code=%d out=%q", code, out)
	}
}

func TestOpenFindsGoBinDiffwalk(t *testing.T) {
	e := newPluginEnv(t)
	if err := os.Remove(filepath.Join(e.pathDir, "diffwalk")); err != nil {
		t.Fatal(err)
	}
	goBin := filepath.Join(e.home, "go", "bin")
	if err := os.MkdirAll(goBin, 0o755); err != nil {
		t.Fatal(err)
	}
	writeExec(t, filepath.Join(goBin, "diffwalk"), "#!/bin/sh\nexit 0\n")
	_, _, code := e.run(t, e.dir, "TMUX=/tmp/tmux-1/default,1,0")
	if code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	args := e.tmuxArgList(t)
	if got := args[len(args)-1]; got != "'"+filepath.Join(goBin, "diffwalk")+"'" {
		t.Fatalf("diffwalk binary arg = %q, want single-quoted %s", got, filepath.Join(goBin, "diffwalk"))
	}
}

func containsSeq(haystack, needle []string) bool {
	if len(needle) == 0 || len(needle) > len(haystack) {
		return false
	}
	for i := 0; i+len(needle) <= len(haystack); i++ {
		ok := true
		for j := range needle {
			if haystack[i+j] != needle[j] {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}

// TestPluginFilesAndManifest guards the plugin layout the Claude Code
// validator requires: manifest, command referencing the bundled script, icon
// and README word count.
func TestPluginFilesAndManifest(t *testing.T) {
	root := filepath.Join("..", "..", "claude-plugin")
	for _, name := range []string{
		".claude-plugin/plugin.json",
		".claude-plugin/icon.png",
		"commands/open.md",
		"scripts/open-diffwalk.sh",
		"README.md",
	} {
		if _, err := os.Stat(filepath.Join(root, name)); err != nil {
			t.Fatalf("plugin file missing: %s", name)
		}
	}
	// The marketplace manifest lives at the repository root so
	// `claude plugin marketplace add <repo>` works from GitHub.
	market, err := os.ReadFile(filepath.Join("..", "..", ".claude-plugin", "marketplace.json"))
	if err != nil {
		t.Fatalf("root marketplace manifest missing: %v", err)
	}
	if !strings.Contains(string(market), `"source": "./claude-plugin"`) {
		t.Fatalf("root marketplace must point at ./claude-plugin:\n%s", market)
	}
	if _, err := os.Stat(filepath.Join(root, ".claude-plugin", "marketplace.json")); err == nil {
		t.Fatal("plugin folder must not keep a duplicate marketplace manifest")
	}
	cmd, err := os.ReadFile(filepath.Join(root, "commands", "open.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(cmd)
	for _, want := range []string{
		"allowed-tools: Bash(bash *)",
		"${CLAUDE_PLUGIN_ROOT}/scripts/open-diffwalk.sh",
		"$ARGUMENTS",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("open.md missing %q:\n%s", want, text)
		}
	}
	readme, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if words := len(strings.Fields(string(readme))); words < 40 {
		t.Fatalf("plugin README has %d words, want at least 40", words)
	}
}
