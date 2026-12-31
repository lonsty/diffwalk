# Design: diffwalk doctor

## Decisions

1. New file `cmd/diffwalk/doctor.go`, `runDoctorCLI(args []string) int`, `doctorCLI{stdout, stderr, dir, env func(string) string, lookPath func(string) (string,error), runCmd func(name string, args ...string) (string, error)}`.
2. Check struct: `doctorCheck{Name, Status, Detail string}` with `status` in `ok|warn|fail`. Result: `doctorReport{Checks []doctorCheck `json:"checks"`, OK bool `json:"ok"`}`.
3. Checks in fixed order: version, git, delta, repo, ignore, store, claude, env.
   - version: `version` variable; detail `diffwalk <version>`.
   - git: `lookPath("git")` + run `git --version`; missing/failing → fail.
   - delta: `lookPath("delta")` + `delta --version`; missing → warn "not found (raw unified diff fallback)".
   - repo: discoverFromDir(dir): fail? no — not in work tree is warn "not a git work tree (TUI opens the repository picker)"; inside: ok "<root> (branch <branch>)".
   - ignore: `diff.IgnoreConfigPath()`; `diff.LoadIgnoreRules(path)`: err → fail; else check `os.Stat`: not exist → ok "defaults (no config file)" ; exists → ok "config: <path>".
   - store: path `filepath.Join(store.HomeDir(), "diffwalk.db")`; stat: not exist → ok "not created yet"; else `store.OpenReadOnly(nil)` (no repo needed; nil repo allowed) → error → fail; success → ok "<path>".
   - claude: `claude.ConfigDir("")` + `/sessions`; exists dir → ok; missing → warn.
   - env: report non-empty DIFFWALK_HOME / DIFFWALK_BASE / DIFFWALK_COMPARE / DIFFWALK_THEME / DIFFWALK_LAYOUT / DIFFWALK_WHITESPACE / DIFFWALK_ICONS / NO_COLOR; none → ok "defaults"; some → ok with list.
4. Text: one line per check `<name padded 10> <STATUS padded 4> <detail>`; then no summary line (exit code conveys). JSON: two-space indent object.
5. Exit: any fail → 1, else 0.
6. `--json` only flag; positional args → exit 2.
