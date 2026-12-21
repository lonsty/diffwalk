// Package plugin_test exercises the Claude Code plugin bundled in
// claude-plugin/. The plugin is a slash command plus a shell script; the
// tests drive the script with fake tmux, zellij, wezterm, kitten and diffwalk
// binaries so they run on any machine without a terminal multiplexer.
package plugin_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var semverRe = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

func scriptPath(t *testing.T) string {
	t.Helper()
	p, err := filepath.Abs(filepath.Join("..", "..", "claude-plugin", "scripts", "toggle-diffwalk.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p); err != nil {
		t.Fatalf("plugin script missing: %v", err)
	}
	return p
}

// pluginEnv builds a temp PATH containing fake diffwalk and terminal
// backend binaries. Each backend records its invocations into files under
// the env directory and prints canned output.
type pluginEnv struct {
	dir      string
	pathDir  string
	home     string
	tmuxArgs string
	// tmuxClients is the output of fake `tmux list-clients`.
	tmuxClients string
	// tmuxPanes is the output of fake `tmux list-panes -a`.
	tmuxPanes string
	// tmux split/list/focus invocations.
	tmuxCalled string

	zellijArgs    string
	zellijPanes   string
	zellijCalled  string
	wezArgs       string
	wezPanes      string
	wezCalled     string
	kittenArgs    string
	kittenCalled  string
	kittenFocusOK bool
}

func newPluginEnv(t *testing.T) *pluginEnv {
	t.Helper()
	base := t.TempDir()
	pathDir := filepath.Join(base, "bin")
	home := filepath.Join(base, "home")
	for _, d := range []string{pathDir, home} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	e := &pluginEnv{
		dir:          base,
		pathDir:      pathDir,
		home:         home,
		tmuxArgs:     filepath.Join(base, "tmux.args"),
		tmuxClients:  filepath.Join(base, "tmux.clients"),
		tmuxPanes:    filepath.Join(base, "tmux.panes"),
		tmuxCalled:   filepath.Join(base, "tmux.called"),
		zellijArgs:   filepath.Join(base, "zellij.args"),
		zellijPanes:  filepath.Join(base, "zellij.panes"),
		zellijCalled: filepath.Join(base, "zellij.called"),
		wezArgs:      filepath.Join(base, "wez.args"),
		wezPanes:     filepath.Join(base, "wez.panes"),
		wezCalled:    filepath.Join(base, "wez.called"),
		kittenArgs:   filepath.Join(base, "kitten.args"),
		kittenCalled: filepath.Join(base, "kitten.called"),
	}
	writeExec(t, filepath.Join(pathDir, "diffwalk"), "#!/bin/sh\nexit 0\n")

	writeExec(t, filepath.Join(pathDir, "tmux"), `#!/bin/sh
echo "$@" >> `+e.tmuxCalled+`
case "$1" in
list-clients)
  if [ -f `+e.tmuxClients+` ]; then cat `+e.tmuxClients+`; fi
  ;;
list-panes)
  if [ -f `+e.tmuxPanes+` ]; then cat `+e.tmuxPanes+`; fi
  ;;
split-window)
  printf '%s\n' "$@" > `+e.tmuxArgs+`
  printf '%%9\n'
  ;;
set-option)
  ;;
select-window|select-pane)
  ;;
kill-pane)
  exit 0
  ;;
esac
`)
	writeExec(t, filepath.Join(pathDir, "zellij"), `#!/bin/sh
echo "$@" >> `+e.zellijCalled+`
if [ "$1" = action ] && [ "$2" = list-panes ]; then
  if [ -f `+e.zellijPanes+` ]; then cat `+e.zellijPanes+`; fi
  exit 0
fi
if [ "$1" = action ] && [ "$2" = new-pane ]; then
  printf '%s\n' "$@" > `+e.zellijArgs+`
  printf 'terminal_7\n'
  exit 0
fi
if [ "$1" = action ] && [ "$2" = focus-pane-id ]; then
  exit 0
fi
if [ "$1" = action ] && [ "$2" = close-pane ]; then
  exit 0
fi
exit 1
`)
	writeExec(t, filepath.Join(pathDir, "wezterm"), `#!/bin/sh
echo "$@" >> `+e.wezCalled+`
if [ "$1" = cli ] && [ "$2" = --no-auto-start ] && [ "$3" = list ]; then
  if [ -f `+e.wezPanes+` ]; then cat `+e.wezPanes+`; fi
  exit 0
fi
if [ "$1" = cli ] && [ "$2" = --no-auto-start ] && [ "$3" = activate-pane ]; then
  exit 0
fi
if [ "$1" = cli ] && [ "$2" = --no-auto-start ] && [ "$3" = kill-pane ]; then
  exit 0
fi
if [ "$1" = cli ] && [ "$2" = split-pane ]; then
  printf '%s\n' "$@" > `+e.wezArgs+`
  printf '42\n'
  exit 0
fi
if [ "$1" = cli ] && [ "$2" = --no-auto-start ] && [ "$3" = split-pane ]; then
  shift 2
  printf '%s\n' "$@" > `+e.wezArgs+`
  printf '42\n'
  exit 0
fi
exit 1
`)
	// kitten: @ ls succeeds only when KITTY_LISTEN_ON is set; @ focus-window
	// succeeds when kittenFocusOK is true; @ launch records args.
	writeExec(t, filepath.Join(pathDir, "kitten"), `#!/bin/sh
echo "$@" >> `+e.kittenCalled+`
if [ "$1" = @ ] && [ "$2" = ls ]; then
  exit 0
fi
if [ "$1" = @ ] && [ "$2" = focus-window ]; then
  if [ -f `+filepath.Join(base, "kitten.focus")+` ]; then exit 0; fi
  exit 1
fi
if [ "$1" = @ ] && [ "$2" = close-window ]; then
  if [ -f `+filepath.Join(base, "kitten.focus")+` ]; then exit 0; fi
  exit 1
fi
if [ "$1" = @ ] && [ "$2" = launch ]; then
  printf '%s\n' "$@" > `+e.kittenArgs+`
  printf '17\n'
  exit 0
fi
exit 1
`)
	return e
}

func (e *pluginEnv) setClients(t *testing.T, output string) {
	t.Helper()
	if err := os.WriteFile(e.tmuxClients, []byte(output), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (e *pluginEnv) setTmuxPanes(t *testing.T, output string) {
	t.Helper()
	if err := os.WriteFile(e.tmuxPanes, []byte(output), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (e *pluginEnv) setZellijPanes(t *testing.T, output string) {
	t.Helper()
	if err := os.WriteFile(e.zellijPanes, []byte(output), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (e *pluginEnv) setWezPanes(t *testing.T, output string) {
	t.Helper()
	if err := os.WriteFile(e.wezPanes, []byte(output), 0o644); err != nil {
		t.Fatal(err)
	}
}

func (e *pluginEnv) setKittenFocus(t *testing.T, ok bool) {
	t.Helper()
	p := filepath.Join(e.dir, "kitten.focus")
	if ok {
		if err := os.WriteFile(p, []byte("1"), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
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
// stdout, stderr and the exit code. Backend env vars (TMUX, ZELLIJ, ...) are
// cleared so tests do not pick up the host terminal.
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

func readLines(t *testing.T, path string) []string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("file %s not written: %v", path, err)
	}
	return strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
}

func (e *pluginEnv) tmuxArgList(t *testing.T) []string { return readLines(t, e.tmuxArgs) }
func (e *pluginEnv) zellijArgList(t *testing.T) []string {
	return readLines(t, e.zellijArgs)
}
func (e *pluginEnv) wezArgList(t *testing.T) []string { return readLines(t, e.wezArgs) }
func (e *pluginEnv) kittenArgList(t *testing.T) []string {
	return readLines(t, e.kittenArgs)
}
func (e *pluginEnv) tmuxCalls(t *testing.T) string {
	raw, err := os.ReadFile(e.tmuxCalled)
	if err != nil {
		return ""
	}
	return string(raw)
}

// ---------- tmux ----------

func TestOpenInExplicitDirectory(t *testing.T) {
	e := newPluginEnv(t)
	out, errOut, code := e.run(t, e.dir, "TMUX=/tmp/tmux-1/default,1,0")
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, errOut)
	}
	if !strings.Contains(out, "opened diffwalk pane %9 at "+e.dir) {
		t.Fatalf("output should report the pane and directory: %q", out)
	}
	args := e.tmuxArgList(t)
	wantSub := []string{"split-window", "-h", "-d", "-l", "50%", "-c", e.dir}
	if !containsSeq(args, wantSub) {
		t.Fatalf("tmux args = %v, want %v", args, wantSub)
	}
	if got := args[len(args)-1]; got != "'"+filepath.Join(e.pathDir, "diffwalk")+"'" {
		t.Fatalf("diffwalk binary arg = %q, want single-quoted path", got)
	}
	// The new pane is tagged with its directory for dedup.
	if calls := e.tmuxCalls(t); !strings.Contains(calls, "set-option -p -t %9 @diffwalk_dir "+e.dir) {
		t.Fatalf("tmux should tag the new pane with @diffwalk_dir: %s", calls)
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
	if !containsSeq(args, []string{"-c", repo}) {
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

func TestOpenFallsBackToAttachedTmuxClient(t *testing.T) {
	e := newPluginEnv(t)
	e.setClients(t, "other attached\ncc attached,focused,UTF-8\n")
	out, errOut, code := e.run(t, e.dir)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, errOut)
	}
	if !strings.Contains(out, "opened diffwalk pane %9 at "+e.dir) {
		t.Fatalf("output should report the opened pane: %q", out)
	}
	args := e.tmuxArgList(t)
	wantSub := []string{"split-window", "-h", "-d", "-l", "50%", "-t", "cc", "-c", e.dir}
	if !containsSeq(args, wantSub) {
		t.Fatalf("tmux args = %v, want %v", args, wantSub)
	}
}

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

func TestOpenReusesTmuxPaneInSameDirectory(t *testing.T) {
	e := newPluginEnv(t)
	e.setClients(t, "cc attached,focused\n")
	e.setTmuxPanes(t, "%1|0|"+e.dir+"\n%2|0|/other\n")
	out, errOut, code := e.run(t, e.dir)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, errOut)
	}
	if !strings.Contains(out, "closed diffwalk pane %1 at "+e.dir) {
		t.Fatalf("output should report close: %q", out)
	}
	if _, err := os.Stat(e.tmuxArgs); err == nil {
		t.Fatal("split-window must not be called when the pane is toggled closed")
	}
	calls := e.tmuxCalls(t)
	if !strings.Contains(calls, "kill-pane -t %1\n") {
		t.Fatalf("toggle should close the existing pane: %s", calls)
	}
	// The close targets only the existing pane id: a session -t after the
	// pane target would let tmux's last -t win.
	if strings.Contains(calls, "kill-pane -t %1 -t cc") {
		t.Fatalf("close must not add the session -t after the pane target: %s", calls)
	}
}

func TestOpenForceNewSkipsTmuxReuse(t *testing.T) {
	e := newPluginEnv(t)
	e.setClients(t, "cc attached,focused\n")
	e.setTmuxPanes(t, "%1|0|"+e.dir+"\n")
	out, errOut, code := e.run(t, e.dir, "DIFFWALK_PLUGIN_NEW=1")
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, errOut)
	}
	if !strings.Contains(out, "closed diffwalk pane") {
		t.Fatalf("DIFFWALK_PLUGIN_NEW should be ignored and close the pane: %q", out)
	}
	if _, err := os.Stat(e.tmuxArgs); err == nil {
		t.Fatal("DIFFWALK_PLUGIN_NEW no longer forces a new pane")
	}
}

func TestOpenDeadTmuxPaneIsNotReused(t *testing.T) {
	e := newPluginEnv(t)
	e.setClients(t, "cc attached,focused\n")
	e.setTmuxPanes(t, "%1|1|"+e.dir+"\n")
	out, _, code := e.run(t, e.dir)
	if code != 0 || !strings.Contains(out, "opened diffwalk") {
		t.Fatalf("a dead pane must not be toggled closed: code=%d out=%q", code, out)
	}
}

func TestOpenNoTmuxFallbackPrintsHint(t *testing.T) {
	e := newPluginEnv(t)
	out, errOut, code := e.run(t, e.dir)
	if code != 0 {
		t.Fatalf("missing tmux should exit 0, got %d (stderr %q)", code, errOut)
	}
	if !strings.Contains(out, "no split-pane backend detected") || !strings.Contains(out, "cd '"+e.dir+"' && diffwalk") {
		t.Fatalf("output should explain the backend and print a copyable command: %q", out)
	}
	if _, err := os.Stat(e.tmuxArgs); err == nil {
		t.Fatal("split-window must not be called without tmux clients")
	}
}

func TestOpenTmuxSplitFailurePrintsHint(t *testing.T) {
	e := newPluginEnv(t)
	writeExec(t, filepath.Join(e.pathDir, "tmux"), "#!/bin/sh\n[ \"$1\" = split-window ] && exit 1\nexit 0\n")
	out, _, code := e.run(t, e.dir, "TMUX=/tmp/tmux-1/default,1,0")
	if code != 0 || !strings.Contains(out, "tmux split failed") {
		t.Fatalf("tmux failure should hint and exit 0: code=%d out=%q", code, out)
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

func TestOpenPaneSizeOverride(t *testing.T) {
	e := newPluginEnv(t)
	_, _, code := e.run(t, e.dir, "TMUX=/tmp/tmux-1/default,1,0", "DIFFWALK_PANE_SIZE=60%")
	if code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	args := e.tmuxArgList(t)
	if !containsSeq(args, []string{"-l", "60%"}) {
		t.Fatalf("tmux args = %v, want -l 60%%", args)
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

// ---------- zellij ----------

func TestOpenInZellij(t *testing.T) {
	e := newPluginEnv(t)
	_, errOut, code := e.run(t, e.dir, "ZELLIJ=0")
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, errOut)
	}
	args := e.zellijArgList(t)
	wantSub := []string{"action", "new-pane", "-d", "right", "--cwd", e.dir, "--name", "diffwalk", "--no-focus", "--close-on-exit", "--"}
	if !containsSeq(args, wantSub) {
		t.Fatalf("zellij args = %v, want %v", args, wantSub)
	}
}

func TestOpenZellijReusesPaneInSameDirectory(t *testing.T) {
	e := newPluginEnv(t)
	e.setZellijPanes(t, `[{"id":3,"pane_cwd":"`+e.dir+`","pane_command":"diffwalk","exited":false}]`)
	out, errOut, code := e.run(t, e.dir, "ZELLIJ=0")
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, errOut)
	}
	if !strings.Contains(out, "closed diffwalk pane terminal_3 at "+e.dir) {
		t.Fatalf("output should report close: %q", out)
	}
	if _, err := os.Stat(e.zellijArgs); err == nil {
		t.Fatal("new-pane must not run when a matching pane is toggled closed")
	}
	calls, _ := os.ReadFile(e.zellijCalled)
	if !strings.Contains(string(calls), "focus-pane-id 3") || !strings.Contains(string(calls), "close-pane") {
		t.Fatalf("close should focus and close the existing pane: %s", calls)
	}
}

func TestOpenZellijIgnoresForceNewAndCloses(t *testing.T) {
	e := newPluginEnv(t)
	e.setZellijPanes(t, `[{"id":3,"pane_cwd":"`+e.dir+`","pane_command":"diffwalk","exited":false}]`)
	out, _, code := e.run(t, e.dir, "ZELLIJ=0", "DIFFWALK_PLUGIN_NEW=1")
	if code != 0 || !strings.Contains(out, "closed diffwalk pane") {
		t.Fatalf("DIFFWALK_PLUGIN_NEW should be ignored and close the pane: code=%d out=%q", code, out)
	}
}

func TestOpenZellijIgnoresOtherDirectory(t *testing.T) {
	e := newPluginEnv(t)
	e.setZellijPanes(t, `[{"id":3,"pane_cwd":"/somewhere/else","pane_command":"diffwalk","exited":false}]`)
	out, _, code := e.run(t, e.dir, "ZELLIJ=0")
	if code != 0 || !strings.Contains(out, "opened diffwalk pane") {
		t.Fatalf("matching only by cmd must not reuse another directory: code=%d out=%q", code, out)
	}
}

// ---------- wezterm ----------

func TestOpenInWezterm(t *testing.T) {
	e := newPluginEnv(t)
	_, errOut, code := e.run(t, e.dir, "WEZTERM_PANE=5")
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, errOut)
	}
	args := e.wezArgList(t)
	wantSub := []string{"cli", "split-pane", "--right", "--cwd", e.dir}
	if !containsSeq(args, wantSub) {
		t.Fatalf("wezterm args = %v, want %v", args, wantSub)
	}
}

func TestOpenWeztermReusesPaneInSameDirectory(t *testing.T) {
	e := newPluginEnv(t)
	e.setWezPanes(t, `[{"pane_id":12,"title":"diffwalk:`+e.dir+`","cwd":"`+e.dir+`"}]`)
	out, errOut, code := e.run(t, e.dir, "WEZTERM_PANE=5")
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, errOut)
	}
	if !strings.Contains(out, "closed diffwalk pane 12 at "+e.dir) {
		t.Fatalf("output should report close: %q", out)
	}
	if _, err := os.Stat(e.wezArgs); err == nil {
		t.Fatal("split-pane must not run when the pane is toggled closed")
	}
	calls, _ := os.ReadFile(e.wezCalled)
	if !strings.Contains(string(calls), "kill-pane --pane-id 12") {
		t.Fatalf("toggle should kill the existing pane: %s", calls)
	}
}

func TestOpenWeztermNeverAutoStartsMux(t *testing.T) {
	e := newPluginEnv(t)
	// No WEZTERM_PANE: wezterm must not be probed or started.
	out, _, code := e.run(t, e.dir)
	if code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	if !strings.Contains(out, "no split-pane backend detected") {
		t.Fatalf("should fall back to the manual hint: %q", out)
	}
	if _, err := os.Stat(e.wezCalled); err == nil {
		t.Fatal("wezterm CLI must not be called without WEZTERM_PANE")
	}
}

// ---------- kitty ----------

func TestOpenInKitty(t *testing.T) {
	e := newPluginEnv(t)
	_, errOut, code := e.run(t, e.dir, "KITTY_LISTEN_ON=unix:/tmp/kitty.sock")
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, errOut)
	}
	args := e.kittenArgList(t)
	wantSub := []string{"@", "launch", "--location=vsplit", "--cwd", e.dir, "--title", "diffwalk:" + e.dir, "--keep-focus", "--"}
	if !containsSeq(args, wantSub) {
		t.Fatalf("kitten args = %v, want %v", args, wantSub)
	}
}

func TestOpenKittyReusesExistingWindow(t *testing.T) {
	e := newPluginEnv(t)
	e.setKittenFocus(t, true)
	out, errOut, code := e.run(t, e.dir, "KITTY_LISTEN_ON=unix:/tmp/kitty.sock")
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, errOut)
	}
	if !strings.Contains(out, "closed diffwalk pane at "+e.dir) {
		t.Fatalf("output should report close: %q", out)
	}
	if _, err := os.Stat(e.kittenArgs); err == nil {
		t.Fatal("launch must not run when the diffwalk window is toggled closed")
	}
}

func TestOpenKittyFocusMatchDoesNotReuseOtherDirectory(t *testing.T) {
	e := newPluginEnv(t)
	e.setKittenFocus(t, true)
	_, _, code := e.run(t, e.dir, "KITTY_LISTEN_ON=unix:/tmp/kitty.sock")
	if code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	calls, _ := os.ReadFile(e.kittenCalled)
	// The match expression anchors the cwd with ^...$ and quotes it, so a
	// sibling directory with a shared prefix does not match. The exact
	// escaping of regex metacharacters depends on sed's dialect, so assert
	// the anchors and the quoted directory.
	wantMatch := `cwd:"^` + e.dir + `$"`
	if !strings.Contains(string(calls), wantMatch) {
		// Dots in the temp path may be escaped; fall back to a looser check
		// that the anchors and title condition are present.
		if !strings.Contains(string(calls), `cwd:"^`) || !strings.Contains(string(calls), `$" and title:^diffwalk:`) {
			t.Fatalf("kitty match must be anchored to the directory: %s", calls)
		}
	}
}

// TestOpenKittyRemoteControlDisabledPrintsHint guards the kitty branch when
// remote control is not enabled: ls fails and the script falls back to the
// manual hint instead of attempting a launch.
func TestOpenKittyRemoteControlDisabledPrintsHint(t *testing.T) {
	e := newPluginEnv(t)
	writeExec(t, filepath.Join(e.pathDir, "kitten"), "#!/bin/sh\nexit 1\n")
	out, _, code := e.run(t, e.dir, "KITTY_LISTEN_ON=unix:/tmp/kitty.sock")
	if code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	if !strings.Contains(out, "no split-pane backend detected") {
		t.Fatalf("output should fall back to the manual hint: %q", out)
	}
	if _, err := os.Stat(e.kittenArgs); err == nil {
		t.Fatal("launch must not run when remote control ls fails")
	}
}

// ---------- no backend ----------

func TestOpenWithoutBackendQuotesDirectory(t *testing.T) {
	e := newPluginEnv(t)
	dir := filepath.Join(e.dir, "it's a repo")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	out, _, code := e.run(t, dir)
	if code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	if !strings.Contains(out, "cd '"+strings.ReplaceAll(dir, "'", `'\''`)+"' && diffwalk") {
		t.Fatalf("hint should shell-quote the directory: %q", out)
	}
}

// ---------- plugin layout ----------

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

func TestPluginFilesAndManifest(t *testing.T) {
	root := filepath.Join("..", "..", "claude-plugin")
	for _, name := range []string{
		".claude-plugin/plugin.json",
		".claude-plugin/icon.png",
		"commands/toggle.md",
		"scripts/toggle-diffwalk.sh",
		"README.md",
	} {
		if _, err := os.Stat(filepath.Join(root, name)); err != nil {
			t.Fatalf("plugin file missing: %s", name)
		}
	}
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
	if _, err := os.Stat(filepath.Join(root, "commands", "open.md")); err == nil {
		t.Fatal("plugin must expose a single toggle command, not a separate open command")
	}
	cmd, err := os.ReadFile(filepath.Join(root, "commands", "toggle.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(cmd)
	for _, want := range []string{
		"allowed-tools: Bash(bash *)",
		"${CLAUDE_PLUGIN_ROOT}/scripts/toggle-diffwalk.sh",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("toggle.md missing %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "$ARGUMENTS") {
		t.Fatalf("toggle.md must not splice $ARGUMENTS into the dynamic shell command:\n%s", text)
	}
	// The plugin version is semantic and shared with the marketplace entry so
	// `claude plugin update` notices behavior changes.
	manifest, err := os.ReadFile(filepath.Join(root, ".claude-plugin", "plugin.json"))
	if err != nil {
		t.Fatal(err)
	}
	var pj struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(manifest, &pj); err != nil {
		t.Fatalf("plugin.json invalid: %v", err)
	}
	if !semverRe.MatchString(pj.Version) {
		t.Fatalf("plugin version %q is not semantic (MAJOR.MINOR.PATCH)", pj.Version)
	}
	if pj.Version != "0.0.1" {
		t.Fatalf("plugin version = %q, want 0.0.1 before the first release", pj.Version)
	}
	var mj struct {
		Plugins []struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"plugins"`
	}
	if err := json.Unmarshal(market, &mj); err != nil {
		t.Fatalf("marketplace.json invalid: %v", err)
	}
	found := false
	for _, p := range mj.Plugins {
		if p.Name != "diffwalk" {
			continue
		}
		found = true
		if p.Version != "" && p.Version != pj.Version {
			t.Fatalf("marketplace version %q != plugin.json version %q", p.Version, pj.Version)
		}
	}
	if !found {
		t.Fatal("marketplace.json does not list the diffwalk plugin")
	}
	readme, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if words := len(strings.Fields(string(readme))); words < 40 {
		t.Fatalf("plugin README has %d words, want at least 40", words)
	}
}
