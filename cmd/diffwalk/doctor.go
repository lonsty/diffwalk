package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/lonsty/diffwalk/internal/claude"
	"github.com/lonsty/diffwalk/internal/config"
	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
	"github.com/lonsty/diffwalk/internal/store"
)

func doctorDoc() usageDoc {
	return usageDoc{
		Title: "diffwalk doctor — check the runtime environment (read-only)",
		Usage: []string{
			"diffwalk doctor [--json|--jsonl]",
		},
		Sections: []usageSection{
			{Heading: "OPTIONS", Lines: []string{
				usageDef("--json", "print {\"checks\":[{name,status,detail}],\"ok\":bool} instead of text"),
				usageDef("--jsonl", "print one compact {name,status,detail} object per check (no outer ok); cannot be combined with --json"),
			}},
			{Heading: "CHECKS", Lines: []string{
				usageCommand("version", "the diffwalk build version"),
				usageCommand("git", "git availability and version"),
				usageCommand("delta", "whether delta (the diff highlighter) is installed"),
				usageCommand("repo", "repository discovery, the current directory and branch"),
				usageCommand("ignore", "ignore config paths (global and repository) and whether they exist"),
				usageCommand("store", "database schema tables (warn lists missing ones from an older database)"),
				usageCommand("bookmarks", "the current repository's bookmark rows and scopes (read only, never creates the database)"),
				usageCommand("claude", "Claude Code session discovery"),
				usageCommand("env", "DIFFWALK_* and NO_COLOR environment settings in effect"),
				usageCommand("config", "global config path, whether it exists and parses, and the settings that override defaults as \"key=value (file|env)\""),
				usageCommand("history", "$DIFFWALK_HOME/history.json (absent = ok; corrupt JSON = fail; an unsupported version = warn, never overwritten)"),
			}},
			{Heading: "NOTES", Lines: usageNotes(
				"Checks run read-only in this fixed order: version, git, delta, repo, ignore, store, bookmarks, claude, env, config, history. Each line is \"<name>  <status>  <detail>\" with status ok, warn or fail. Exit code 0 when nothing failed, 1 when any check is fail, 2 on usage errors. --json prints {\"checks\":[{name,status,detail}],\"ok\":bool} instead; --jsonl prints one compact {name,status,detail} object per check (no outer ok) and cannot be combined with --json. doctor never creates the database or any directory and never runs a writing git command.",
			)},
		},
	}
}

var doctorUsage = doctorDoc().render()

func runDoctorCLI(args []string) int {
	c := &doctorCLI{stdout: os.Stdout, stderr: os.Stderr}
	if len(args) == 0 {
		return c.run(nil)
	}
	return c.run(args)
}

// doctorCLI holds the injectable environment for `diffwalk doctor`.
type doctorCLI struct {
	stdout io.Writer
	stderr io.Writer
	dir    string // working directory (empty = process cwd)
	json   bool
	jsonl  bool
}

type doctorCheck struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Detail string `json:"detail"`
}

type doctorReport struct {
	Checks []doctorCheck `json:"checks"`
	OK     bool          `json:"ok"`
}

func (c *doctorCLI) run(args []string) int {
	c.json = false
	c.jsonl = false
	rest := make([]string, 0, len(args))
	help := false
	for _, a := range args {
		switch a {
		case "help", "-h", "--help", "-?":
			help = true
		case "--json":
			c.json = true
		case "--jsonl":
			c.jsonl = true
		default:
			rest = append(rest, a)
		}
	}
	if c.json && c.jsonl {
		fmt.Fprintf(c.stderr, "diffwalk doctor: --jsonl cannot be combined with --json\n\n%s", usageTextFor(c.stderr, doctorUsage))
		return 2
	}
	if help {
		fmt.Fprint(c.stdout, usageTextFor(c.stdout, doctorUsage))
		return 0
	}
	if len(rest) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk doctor: unexpected argument %q\n\n%s", rest[0], usageTextFor(c.stderr, doctorUsage))
		return 2
	}
	rep := c.collect()
	if c.json {
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(rep); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk doctor: %v\n", err)
			return 1
		}
	} else if c.jsonl {
		enc := json.NewEncoder(c.stdout)
		for _, ch := range rep.Checks {
			if err := enc.Encode(ch); err != nil {
				fmt.Fprintf(c.stderr, "diffwalk doctor: %v\n", err)
				return 1
			}
		}
	} else {
		for _, ch := range rep.Checks {
			fmt.Fprintf(c.stdout, "%-8s  %-4s  %s\n", ch.Name, ch.Status, ch.Detail)
		}
	}
	if !rep.OK {
		return 1
	}
	return 0
}

// collect runs every environment check in the fixed order.
func (c *doctorCLI) collect() doctorReport {
	rep := doctorReport{OK: true}
	add := func(ch doctorCheck) {
		if ch.Status == "fail" {
			rep.OK = false
		}
		rep.Checks = append(rep.Checks, ch)
	}
	add(doctorCheck{"version", "ok", "diffwalk " + version})
	add(c.checkGit())
	add(c.checkDelta())
	repo, repoCheck := c.checkRepo()
	add(repoCheck)
	add(c.checkIgnore(repo))
	add(c.checkStore())
	add(c.checkBookmarks(repo))
	add(c.checkClaude())
	add(c.checkEnv())
	add(c.checkConfig())
	add(c.checkHistory())
	return rep
}

func (c *doctorCLI) lookPath(name string) (string, error) {
	return exec.LookPath(name)
}

func (c *doctorCLI) runVersion(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		return "", err
	}
	line := strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
	return line, nil
}

func (c *doctorCLI) checkGit() doctorCheck {
	path, err := c.lookPath("git")
	if err != nil {
		return doctorCheck{"git", "fail", "git not found in PATH (diffwalk needs git)"}
	}
	ver, err := c.runVersion(path, "--version")
	if err != nil || ver == "" {
		return doctorCheck{"git", "fail", fmt.Sprintf("%s: git --version failed: %v", path, err)}
	}
	return doctorCheck{"git", "ok", ver + " (" + path + ")"}
}

func (c *doctorCLI) checkDelta() doctorCheck {
	path, err := c.lookPath("delta")
	if err != nil {
		return doctorCheck{"delta", "warn", "not found in PATH (raw unified diff fallback)"}
	}
	ver, err := c.runVersion(path, "--version")
	if err != nil || ver == "" {
		return doctorCheck{"delta", "warn", fmt.Sprintf("%s: delta --version failed: %v (raw unified diff fallback)", path, err)}
	}
	return doctorCheck{"delta", "ok", ver + " (" + path + ")"}
}

func (c *doctorCLI) checkRepo() (*git.Repository, doctorCheck) {
	repo, err := discoverFromDir(c.dir)
	if err != nil {
		return nil, doctorCheck{"repo", "warn", "not a git work tree (the TUI opens the repository picker)"}
	}
	label := repo.HeadBranchName()
	if label == "" {
		// HeadBranchName returns "" for a detached HEAD; an unborn branch (a
		// fresh init with no commits) still has a symbolic HEAD ref.
		if sym, serr := repo.Out("symbolic-ref", "--short", "HEAD"); serr == nil && sym != "" {
			label = sym + " (unborn)"
		} else {
			label = "(detached)"
		}
	}
	return repo, doctorCheck{"repo", "ok", fmt.Sprintf("%s (branch %s)", repo.Dir, label)}
}

func (c *doctorCLI) checkIgnore(repo *git.Repository) doctorCheck {
	path := diff.IgnoreConfigPath()
	if path == "" {
		return doctorCheck{"ignore", "warn", "cannot resolve the ignore config path (HOME and XDG_CONFIG_HOME unset); built-in defaults apply"}
	}
	var base doctorCheck
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			base = doctorCheck{"ignore", "ok", "defaults (no config at " + path + ")"}
		} else {
			return doctorCheck{"ignore", "fail", fmt.Sprintf("%s: %v", path, err)}
		}
	} else if _, err := diff.LoadIgnoreRules(path); err != nil {
		return doctorCheck{"ignore", "fail", fmt.Sprintf("%s: %v", path, err)}
	} else {
		base = doctorCheck{"ignore", "ok", "config: " + path}
	}
	if repo == nil {
		return base
	}
	repoPath := diff.RepoIgnorePath(repo.Dir)
	info, err := os.Stat(repoPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return base
		}
		return doctorCheck{"ignore", "fail", fmt.Sprintf("%s: %v", repoPath, err)}
	}
	if info.IsDir() {
		return doctorCheck{"ignore", "fail", fmt.Sprintf("%s is a directory", repoPath)}
	}
	if _, err := os.ReadFile(repoPath); err != nil {
		return doctorCheck{"ignore", "fail", fmt.Sprintf("%s: %v", repoPath, err)}
	}
	return doctorCheck{"ignore", "ok", base.Detail + "; repo: " + repoPath}
}

func (c *doctorCLI) checkStore() doctorCheck {
	path := filepath.Join(store.HomeDir(), "diffwalk.db")
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return doctorCheck{"store", "ok", "not created yet (" + path + ")"}
		}
		return doctorCheck{"store", "fail", fmt.Sprintf("%s: %v", path, err)}
	}
	db, err := store.OpenReadOnly(nil)
	if err != nil {
		return doctorCheck{"store", "fail", fmt.Sprintf("%s: %v", path, err)}
	}
	if db != nil {
		// sql.Open is lazy: ping and read sqlite_master so a corrupt file, an
		// unreadable file or a directory at the path is reported as fail.
		if perr := db.Ping(); perr != nil {
			db.Close()
			return doctorCheck{"store", "fail", fmt.Sprintf("%s: %v", path, perr)}
		}
		if qerr := db.QuickCheck(); qerr != nil {
			db.Close()
			return doctorCheck{"store", "fail", fmt.Sprintf("%s: %v", path, qerr)}
		}
		missing, merr := db.MissingTables()
		db.Close()
		if merr != nil {
			return doctorCheck{"store", "fail", fmt.Sprintf("%s: %v", path, merr)}
		}
		if len(missing) > 0 {
			return doctorCheck{"store", "warn", fmt.Sprintf("%s; missing: %s", path, strings.Join(missing, ", "))}
		}
		return doctorCheck{"store", "ok", fmt.Sprintf("%s; tables: %d/%d", path, len(store.RequiredTables), len(store.RequiredTables))}
	}
	return doctorCheck{"store", "ok", path}
}

// checkBookmarks reports the current repository's bookmark rows and the
// number of scopes holding them, read-only (a missing database or repository
// is ok with a zero state and is never created).
func (c *doctorCLI) checkBookmarks(repo *git.Repository) doctorCheck {
	if repo == nil {
		return doctorCheck{"bookmarks", "ok", "no repository"}
	}
	path := filepath.Join(store.HomeDir(), "diffwalk.db")
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return doctorCheck{"bookmarks", "ok", "not created yet"}
		}
		return doctorCheck{"bookmarks", "fail", fmt.Sprintf("%s: %v", path, err)}
	}
	db, err := store.OpenReadOnly(repo)
	if err != nil {
		return doctorCheck{"bookmarks", "fail", fmt.Sprintf("%s: %v", path, err)}
	}
	if db == nil {
		return doctorCheck{"bookmarks", "ok", "not created yet"}
	}
	defer db.Close()
	if has, herr := db.HasTable("bookmarks"); herr != nil {
		return doctorCheck{"bookmarks", "fail", fmt.Sprintf("%s: %v", path, herr)}
	} else if !has {
		return doctorCheck{"bookmarks", "warn", "not available (old store schema: missing bookmarks table)"}
	}
	rows, scopes, err := db.BookmarkCounts()
	if err != nil {
		return doctorCheck{"bookmarks", "fail", fmt.Sprintf("%s: %v", path, err)}
	}
	if rows == 0 {
		return doctorCheck{"bookmarks", "ok", "no bookmarks"}
	}
	return doctorCheck{"bookmarks", "ok", fmt.Sprintf("%d %s in %d %s", rows, pluralize(rows, "bookmark"), scopes, pluralize(scopes, "scope"))}
}

func (c *doctorCLI) checkClaude() doctorCheck {
	base := claude.ConfigDir("")
	if base == "" {
		return doctorCheck{"claude", "warn", "cannot resolve the Claude config directory"}
	}
	dir := filepath.Join(base, "sessions")
	if st, err := os.Stat(dir); err == nil && st.IsDir() {
		return doctorCheck{"claude", "ok", dir}
	}
	return doctorCheck{"claude", "warn", dir + " not found (comment sessions/send unavailable)"}
}

// doctorEnvVars are the environment overrides worth reporting, in a stable
// order.
var doctorEnvVars = []string{
	"DIFFWALK_HOME", "DIFFWALK_BASE", "DIFFWALK_COMPARE", "DIFFWALK_THEME",
	"DIFFWALK_LAYOUT", "DIFFWALK_WHITESPACE", "DIFFWALK_ICONS", "NO_COLOR",
	"DIFFWALK_PANE_SIZE", "DIFFWALK_PLUGIN_NEW",
}

func (c *doctorCLI) checkEnv() doctorCheck {
	var set []string
	for _, k := range doctorEnvVars {
		if v, ok := os.LookupEnv(k); ok && v != "" {
			set = append(set, k+"="+v)
		}
	}
	baseDetail := "defaults (no DIFFWALK_* overrides set)"
	if len(set) > 0 {
		baseDetail = "set: " + strings.Join(set, " ")
	}
	// The config file is checked alongside the env overrides: a readable file
	// is named in the detail; an unreadable or malformed one is a warn so a
	// broken file is visible without failing doctor. The IO error is kept
	// path-prefixed like the ignore check.
	path := config.Path()
	if path == "" {
		return doctorCheck{"env", "ok", baseDetail}
	}
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return doctorCheck{"env", "ok", baseDetail}
		}
		return doctorCheck{"env", "warn", baseDetail + "; config invalid: " + fmt.Sprintf("%s: %v", path, err)}
	}
	if _, err := config.LoadFile(path); err != nil {
		return doctorCheck{"env", "warn", baseDetail + "; config invalid: " + err.Error()}
	}
	return doctorCheck{"env", "ok", baseDetail + "; config: " + path}
}

// doctorConfigKeys are the config file keys reported by checkConfig, in a
// stable order. Each maps to its DIFFWALK_* environment override.
var doctorConfigKeys = []struct{ key, env string }{
	{"base", "DIFFWALK_BASE"},
	{"compare", "DIFFWALK_COMPARE"},
	{"layout", "DIFFWALK_LAYOUT"},
	{"theme", "DIFFWALK_THEME"},
	{"icons", "DIFFWALK_ICONS"},
	{"whitespace", "DIFFWALK_WHITESPACE"},
}

// checkConfig reports the global config file state and every setting that
// overrides the built-in default, env first (DIFFWALK_*) then the file, as
// "key=value (env|file)". A malformed file is a warn (like the env check's
// config note) so a broken file is visible without failing doctor.
func (c *doctorCLI) checkConfig() doctorCheck {
	path := config.Path()
	if path == "" {
		return doctorCheck{"config", "warn", "cannot resolve the config path (HOME and XDG_CONFIG_HOME unset)"}
	}
	cfg, err := config.LoadFile(path)
	if _, statErr := os.Stat(path); statErr != nil && os.IsNotExist(statErr) {
		detail := "absent (" + path + ")"
		detail += doctorConfigOverridesSuffix(config.Config{})
		return doctorCheck{"config", "ok", detail}
	}
	if err != nil {
		return doctorCheck{"config", "warn", "config invalid: " + err.Error() + doctorConfigOverridesSuffix(config.Config{})}
	}
	return doctorCheck{"config", "ok", "config: " + path + doctorConfigOverridesSuffix(cfg)}
}

// doctorConfigOverridesSuffix renders "; overrides: ..." or "; defaults".
func doctorConfigOverridesSuffix(cfg config.Config) string {
	if over := doctorConfigOverrides(cfg); over != "" {
		return "; overrides: " + over
	}
	return "; defaults"
}

// doctorConfigOverrides lists the settings that differ from the built-in
// defaults using the same resolution as `config show` (resolveSetting):
// env wins over the file, an invalid env value falls back to the default
// rather than being reported as active, and NO_COLOR forces theme=mono (env).
// File values were validated on load, so they are always normalized.
func doctorConfigOverrides(cfg config.Config) string {
	var parts []string
	for _, kv := range doctorConfigKeys {
		envVal := ""
		if v := strings.TrimSpace(os.Getenv(kv.env)); v != "" {
			envVal = v
		}
		fileVal := strings.TrimSpace(cfg.Get(kv.key))
		set := resolveSetting(kv.key, envVal, fileVal)
		if set.Source == "default" && set.Value == configDefaults[kv.key] {
			continue
		}
		src := "file"
		if set.Source == "env" {
			src = "env"
		}
		parts = append(parts, kv.key+"="+set.Value+" ("+src+")")
	}
	return strings.Join(parts, " ")
}

// doctorHistoryFile mirrors $DIFFWALK_HOME/history.json (ui historyFile).
type doctorHistoryFile struct {
	Version   int                 `json:"version"`
	Histories map[string][]string `json:"histories"`
}

// checkHistory reports the persisted query-history file: a missing file is
// ok (absent), corrupt JSON is a fail (the UI reports it and starts empty), an
// unsupported version is a warn because it is never overwritten, and a valid
// file reports its input kinds and entry counts.
// doctorHistoryKinds are the history.json keys the UI actually loads
// (ui.historyKey); unknown keys are ignored at load time and not counted.
var doctorHistoryKinds = map[string]bool{
	"tree-filter": true, "diff-search": true, "picker-search": true,
	"repo-filter": true, "help-search": true, "claude-filter": true,
	"comments-filter": true,
}

func (c *doctorCLI) checkHistory() doctorCheck {
	home := store.HomeDir()
	path := filepath.Join(home, "history.json")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return doctorCheck{"history", "ok", "absent (" + path + ")"}
		}
		return doctorCheck{"history", "fail", fmt.Sprintf("%s: %v", path, err)}
	}
	var hf doctorHistoryFile
	if err := json.Unmarshal(data, &hf); err != nil {
		return doctorCheck{"history", "fail", fmt.Sprintf("%s: %v", path, err)}
	}
	if hf.Version != 1 {
		return doctorCheck{"history", "warn", fmt.Sprintf("unsupported history version %d (not overwritten): %s", hf.Version, path)}
	}
	kinds, entries := 0, 0
	for key, list := range hf.Histories {
		if !doctorHistoryKinds[key] {
			continue
		}
		n := 0
		for _, e := range list {
			if strings.TrimSpace(e) != "" {
				n++
			}
		}
		if n == 0 {
			continue
		}
		kinds++
		entries += n
	}
	return doctorCheck{"history", "ok", fmt.Sprintf("%s (%d inputs, %d entries)", path, kinds, entries)}
}
