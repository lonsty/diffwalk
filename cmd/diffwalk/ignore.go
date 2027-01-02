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

	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
)

// ignoreCLI holds the injectable environment for `diffwalk ignore`.
type ignoreCLI struct {
	stdout io.Writer
	stderr io.Writer
	stdin  io.Reader // used by check --stdin
	dir    string    // working directory used for repository discovery / path resolution
}

var ignoreSubSummaries = [][2]string{{"check", "classify paths as low-attention or not"}, {"rules", "list the active ignore rules"}, {"path", "print the ignore config paths"}, {"init", "write the default ignore config (never overwrites)"}}

var ignoreUsage = legacyGroupDoc("diffwalk ignore — inspect low-attention ignore rules", legacyIgnoreUsage, ignoreSubSummaries)

// IgnoreSubDoc is the per-subcommand help document (same text as ignore <sub> --help).
func ignoreSubDoc(sub string) usageDoc {
	return legacySubDoc("ignore", "diffwalk ignore "+sub+" — "+subUsageSummary(ignoreSubSummaries, sub), legacyIgnoreUsage, sub, subNames(ignoreSubSummaries))
}

const legacyIgnoreUsage = `usage:
  diffwalk ignore check [PATH...] [--stdin] [--null] [--json|--jsonl] [--quiet]
  diffwalk ignore rules [--json|--jsonl|--count [--json]] [--source default|global|repo]...
  diffwalk ignore path [--json|--jsonl]
  diffwalk ignore init [--repo]

check reports whether each path is a low-attention file under the active
ignore rules and which rule line matched (exit 0 when at least one path is
low-attention, 1 when none are, 2 on a usage or path error). Paths may be
relative to the current directory or the repository root, or absolute inside
the repository. --stdin reads more paths from standard input (one per line, or
NUL-separated with --null), after any positional ones; --jsonl prints one JSON
object per path; --null switches both the --stdin input separator and the
output record terminator to NUL instead of a newline (not with --json);
--quiet prints nothing and only sets the exit code.
rules lists the active rules (the user config file when present, otherwise
the built-in defaults) with their source line numbers; --source default|global|repo
(repeatable, comma-separated) keeps only rules from those sources (the --json
metadata fields stay complete); --count prints "<N> rules" and with --json
{total,negated,default,global,repo} over the filtered set (rejected with
--jsonl); --jsonl prints one compact rule object per line.
path prints the global ignore config path and whether it exists; --jsonl
prints the same object as one compact line. Both reject --jsonl with --json
(exit 2).
init writes the commented default rules to the global ignore config; it never
overwrites an existing file and exits 1 when one is already there. With --repo
it writes the commented repository template to .diffwalkignore in the current
repository root instead (exit 2 outside a repository; it never overwrites an
existing file).

The global ignore config path is $XDG_CONFIG_HOME/diffwalk/ignore, or
~/.config/diffwalk/ignore when XDG_CONFIG_HOME is unset. A .diffwalkignore
file at the repository root is layered on top of it: its rules are appended
after the global (or built-in default) rules, so a local rule can override a
global one with !pattern. checks, rules and path report the local file when
run inside a repository; init without --repo only writes the global config.

Every subcommand accepts -h/--help and prints this usage on stdout (exit 0).
`

func runIgnoreCLI(args []string) int {
	c := &ignoreCLI{stdout: os.Stdout, stderr: os.Stderr, stdin: os.Stdin}
	if len(args) == 0 {
		fmt.Fprint(c.stderr, usageTextFor(c.stderr, ignoreUsage))
		return 2
	}
	return c.run(args)
}

func (c *ignoreCLI) run(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(c.stderr, usageTextFor(c.stderr, ignoreUsage))
		return 2
	}
	sub := args[0]
	rest := args[1:]
	switch sub {
	case "help", "-h", "--help", "-?":
		fmt.Fprint(c.stdout, usageTextFor(c.stdout, ignoreUsage))
		return 0
	case "check":
		return c.cmdCheck(rest)
	case "rules":
		return c.cmdRules(rest)
	case "path":
		return c.cmdPath(rest)
	case "init":
		return c.cmdInit(rest)
	default:
		fmt.Fprintf(c.stderr, "diffwalk ignore: unknown subcommand %q%s\n\n%s", sub, suggestNote(sub, append(subNames(ignoreSubSummaries), "help")), usageTextFor(c.stderr, ignoreUsage))
		return 2
	}
}

// ignoreSource describes where the active rules came from.
type ignoreSource struct {
	Path   string
	Exists bool
	Source string // "file" or "default"
}

// activeIgnoreSource reports whether the config file exists. A stat error
// other than "not exist" (for example a permission error on the config
// directory, or the path being a directory) is returned so callers can
// report it instead of silently claiming the defaults.
func activeIgnoreSource() (ignoreSource, error) {
	path := diff.IgnoreConfigPath()
	src := ignoreSource{Path: path, Source: "default"}
	if path == "" {
		return src, nil
	}
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return src, nil
		}
		return src, err
	}
	if info.IsDir() {
		return src, fmt.Errorf("ignore config %s is a directory", path)
	}
	src.Exists = true
	src.Source = "file"
	return src, nil
}

// repoIgnoreSource checks the repository-local .diffwalkignore file. A missing
// file is not an error (Source "missing"); an unreadable path or a directory
// is returned as an error.
func repoIgnoreSource(repo *git.Repository) (ignoreSource, error) {
	if repo == nil {
		return ignoreSource{}, nil
	}
	return repoIgnoreSourceDir(repo.Dir)
}

// repoIgnoreSourceDir is repoIgnoreSource for a work tree directory.
func repoIgnoreSourceDir(repoDir string) (ignoreSource, error) {
	path := diff.RepoIgnorePath(repoDir)
	src := ignoreSource{Path: path, Source: "missing"}
	if path == "" {
		return src, nil
	}
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return src, nil
		}
		return src, err
	}
	if info.IsDir() {
		return src, fmt.Errorf("repo ignore config %s is a directory", path)
	}
	src.Exists = true
	src.Source = "repo"
	return src, nil
}

// ignoreCheckItem is one --json entry of `ignore check`.
type ignoreCheckItem struct {
	Path         string `json:"path"`
	LowAttention bool   `json:"lowAttention"`
	Matched      bool   `json:"matched"`
	Line         int    `json:"line,omitempty"`
	Pattern      string `json:"pattern,omitempty"`
	Source       string `json:"source"`
}

// repoRelativePath resolves arg (absolute, or relative to dir / the repository
// root) to a slash-separated path relative to repo.Dir. A path outside the
// repository is an error.
func repoRelativePath(repo *git.Repository, dir, arg string) (string, error) {
	if arg == "" {
		return "", fmt.Errorf("empty path")
	}
	abs := arg
	if !filepath.IsAbs(abs) {
		base := dir
		if base == "" {
			var err error
			base, err = os.Getwd()
			if err != nil {
				return "", err
			}
		}
		abs = filepath.Join(base, arg)
	}
	abs = filepath.Clean(abs)
	root := repo.Dir
	if realRoot, err := filepath.EvalSymlinks(root); err == nil {
		if realAbs, err := evalSymlinksExisting(abs); err == nil {
			root, abs = realRoot, realAbs
		}
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%s is outside the repository", arg)
	}
	return filepath.ToSlash(rel), nil
}

// evalSymlinksExisting resolves symlinks for abs, falling back to resolving
// the longest existing ancestor so paths that do not exist yet (like go.sum in
// a fresh repo) still resolve through symlinked directories.
func evalSymlinksExisting(abs string) (string, error) {
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		return resolved, nil
	}
	dir, base := filepath.Split(abs)
	dir = filepath.Clean(dir)
	if dir == abs {
		return abs, nil
	}
	resolvedDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return abs, err
	}
	return filepath.Join(resolvedDir, base), nil
}

// discoverFromDir locates the repository containing dir (or the process cwd
// when dir is empty) by running `git rev-parse --show-toplevel` with the
// directory as the command's working directory, so the process cwd is never
// changed.
func discoverFromDir(dir string) (*git.Repository, error) {
	base := dir
	if base == "" {
		var err error
		base, err = os.Getwd()
		if err != nil {
			return nil, err
		}
	}
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	cmd.Dir = base
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("not inside a git work tree")
	}
	root := strings.TrimRight(string(out), "\n")
	if root == "" {
		return nil, fmt.Errorf("not inside a git work tree")
	}
	return git.Open(root), nil
}

func (c *ignoreCLI) cmdCheck(args []string) int {
	pf, err := parseFlags(args, nil, []string{"json", "jsonl", "quiet", "stdin", "null"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk ignore check: %v\n", err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageDocTextFor(c.stdout, ignoreSubDoc("check")))
		return 0
	}
	jsonOut, jsonl := pf.bools["json"], pf.bools["jsonl"]
	quiet, nullOut := pf.bools["quiet"], pf.bools["null"]
	switch {
	case jsonOut && jsonl:
		fmt.Fprintln(c.stderr, "diffwalk ignore check: --json and --jsonl are mutually exclusive")
		return 2
	case nullOut && jsonOut:
		fmt.Fprintln(c.stderr, "diffwalk ignore check: --null cannot be combined with --json")
		return 2
	case quiet && (jsonOut || jsonl || nullOut):
		fmt.Fprintln(c.stderr, "diffwalk ignore check: --quiet cannot be combined with --json, --jsonl or --null")
		return 2
	}
	paths := append([]string(nil), pf.pos...)
	if pf.bools["stdin"] {
		if c.stdin == nil {
			fmt.Fprintln(c.stderr, "diffwalk ignore check: --stdin needs a standard input stream")
			return 2
		}
		data, rerr := io.ReadAll(c.stdin)
		if rerr != nil {
			fmt.Fprintf(c.stderr, "diffwalk ignore check: read standard input: %v\n", rerr)
			return 2
		}
		paths = append(paths, splitStdinPaths(string(data), nullOut)...)
	}
	if len(paths) == 0 {
		fmt.Fprintln(c.stderr, "diffwalk ignore check: need at least one path")
		return 2
	}
	repo, err := discoverFromDir(c.dir)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk ignore check: %v\n", err)
		return 2
	}
	src, serr := activeIgnoreSource()
	if serr != nil {
		fmt.Fprintf(c.stderr, "diffwalk ignore check: %v\n", serr)
		return 2
	}
	if _, rserr := repoIgnoreSource(repo); rserr != nil {
		fmt.Fprintf(c.stderr, "diffwalk ignore check: %v\n", rserr)
		return 2
	}
	rules, err := diff.LoadEffectiveIgnoreRules(src.Path, repo.Dir)
	if err != nil {
		// An unreadable config must not be reported as if its rules came from
		// the file: fail instead of silently evaluating the defaults.
		fmt.Fprintf(c.stderr, "diffwalk ignore check: %v\n", err)
		return 2
	}
	items := make([]ignoreCheckItem, 0, len(paths))
	any := false
	for _, arg := range paths {
		rel, err := repoRelativePath(repo, c.dir, arg)
		if err != nil {
			fmt.Fprintf(c.stderr, "diffwalk ignore check: %v\n", err)
			return 2
		}
		m, ok := rules.MatchInfo(rel)
		low := ok && !m.Negate
		if low {
			any = true
		}
		source := m.Source
		if source == "" {
			source = src.Source
		}
		items = append(items, ignoreCheckItem{
			Path: rel, LowAttention: low, Matched: ok,
			Line: m.Line, Pattern: m.Pattern, Source: source,
		})
	}
	switch {
	case quiet:
		// No output: the exit code carries the answer.
	case jsonOut:
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(items); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk ignore check: %v\n", err)
			return 2 // 1 means "no low-attention path", so an I/O failure must differ
		}
	case jsonl:
		sep := "\n"
		if nullOut {
			sep = "\x00"
		}
		for _, it := range items {
			raw, merr := json.Marshal(it)
			if merr != nil {
				fmt.Fprintf(c.stderr, "diffwalk ignore check: %v\n", merr)
				return 2
			}
			if _, werr := io.WriteString(c.stdout, string(raw)+sep); werr != nil {
				fmt.Fprintf(c.stderr, "diffwalk ignore check: %v\n", werr)
				return 2
			}
		}
	default:
		for _, it := range items {
			var line string
			switch {
			case it.LowAttention:
				line = fmt.Sprintf("%s  low-attention  line %d: %s", it.Path, it.Line, it.Pattern)
			case it.Matched:
				line = fmt.Sprintf("%s  not low-attention  line %d: %s", it.Path, it.Line, it.Pattern)
			default:
				line = it.Path + "  normal"
			}
			if nullOut {
				line += "\x00"
			} else {
				line += "\n"
			}
			if _, werr := io.WriteString(c.stdout, line); werr != nil {
				fmt.Fprintf(c.stderr, "diffwalk ignore check: %v\n", werr)
				return 2
			}
		}
	}
	if any {
		return 0
	}
	return 1
}

// splitStdinPaths splits standard-input paths: NUL-separated with null,
// otherwise one per line. In NUL mode paths are kept verbatim (whitespace is
// significant, so names with leading/trailing spaces survive) and only empty
// entries are skipped; in newline mode surrounding whitespace (including a
// trailing CR) is trimmed and blank lines are skipped.
func splitStdinPaths(data string, null bool) []string {
	var parts []string
	if null {
		parts = strings.Split(data, "\x00")
	} else {
		parts = strings.Split(data, "\n")
	}
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if null {
			if p != "" {
				out = append(out, p)
			}
			continue
		}
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// ignoreRulesResult is the --json shape of `ignore rules`.
type ignoreRulesResult struct {
	Source     string                `json:"source"`
	Path       string                `json:"path"`
	Exists     bool                  `json:"exists"`
	Rules      []diff.IgnoreRuleInfo `json:"rules"`
	RepoPath   string                `json:"repoPath,omitempty"`
	RepoExists *bool                 `json:"repoExists,omitempty"`
	RepoRules  []diff.IgnoreRuleInfo `json:"repoRules,omitempty"`
}

// ignoreRuleSource maps a user-facing --source word to the RuleInfo.Source
// value ("file" is the user config file, "default" the built-in defaults,
// "repo" the repository .diffwalkignore). ok is false for unknown words.
func ignoreRuleSource(word string) (string, bool) {
	switch word {
	case "default", "global", "repo":
		return map[string]string{"default": "default", "global": "file", "repo": "repo"}[word], true
	}
	return "", false
}

// filterIgnoreRules keeps the rules whose Source is in want (all rules when
// want is empty).
func filterIgnoreRules(infos []diff.IgnoreRuleInfo, want map[string]bool) []diff.IgnoreRuleInfo {
	if len(want) == 0 {
		return infos
	}
	out := make([]diff.IgnoreRuleInfo, 0, len(infos))
	for _, r := range infos {
		if want[r.Source] {
			out = append(out, r)
		}
	}
	return out
}

// ignoreRulesCountResult is `ignore rules --count --json`.
type ignoreRulesCountResult struct {
	Total   int `json:"total"`
	Negated int `json:"negated"`
	Default int `json:"default"`
	Global  int `json:"global"`
	Repo    int `json:"repo"`
}

func (c *ignoreCLI) cmdRules(args []string) int {
	pf, err := parseFlagsMulti(args, []string{"source"}, []string{"json", "jsonl", "count"}, []string{"source"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk ignore rules: %v\n", err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageDocTextFor(c.stdout, ignoreSubDoc("rules")))
		return 0
	}
	if pf.bools["json"] && pf.bools["jsonl"] {
		fmt.Fprintln(c.stderr, "diffwalk ignore rules: --jsonl cannot be combined with --json")
		return 2
	}
	if pf.bools["count"] && pf.bools["jsonl"] {
		fmt.Fprintln(c.stderr, "diffwalk ignore rules: --count cannot be combined with --jsonl")
		return 2
	}
	if pf.bools["__seen_source"] && len(pf.multi["source"]) == 0 {
		fmt.Fprintln(c.stderr, "diffwalk ignore rules: --source needs a value (use default, global or repo)")
		return 2
	}
	wantSources := map[string]bool{}
	for _, raw := range pf.multi["source"] {
		w, ok := ignoreRuleSource(strings.ToLower(strings.TrimSpace(raw)))
		if !ok {
			fmt.Fprintf(c.stderr, "diffwalk ignore rules: unknown --source %q (use default, global or repo)\n", raw)
			return 2
		}
		wantSources[w] = true
	}
	if len(pf.pos) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk ignore rules: unexpected argument %q\n", pf.pos[0])
		return 2
	}
	src, serr := activeIgnoreSource()
	if serr != nil {
		fmt.Fprintf(c.stderr, "diffwalk ignore rules: %v\n", serr)
		return 1
	}
	// Optional repository context: outside a repository rules/path still
	// report the global config only. The local file is read once and merged
	// with the global rules, so the reported local rules and the combined
	// list always come from the same snapshot.
	var repoDir string
	if repo, derr := discoverFromDir(c.dir); derr == nil {
		repoDir = repo.Dir
	}
	var repoPath string
	var repoExists *bool
	layers, err := diff.LoadIgnoreLayers(src.Path, repoDir)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk ignore rules: %v\n", err)
		return 1
	}
	if repoDir != "" {
		repoPath = diff.RepoIgnorePath(repoDir)
		exists := layers.Repo != nil
		repoExists = &exists
	}
	var repoRules []diff.IgnoreRuleInfo
	if layers.Repo != nil {
		repoRules = layers.Repo.Rules()
	}
	infos := layers.Effective.Rules()
	if infos == nil {
		infos = []diff.IgnoreRuleInfo{}
	}
	infos = filterIgnoreRules(infos, wantSources)
	if pf.bools["count"] {
		cnt := ignoreRulesCountResult{Total: len(infos)}
		for _, r := range infos {
			if r.Negate {
				cnt.Negated++
			}
			switch r.Source {
			case "default":
				cnt.Default++
			case "file":
				cnt.Global++
			case "repo":
				cnt.Repo++
			}
		}
		if pf.bools["json"] {
			enc := json.NewEncoder(c.stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(cnt); err != nil {
				fmt.Fprintf(c.stderr, "diffwalk ignore rules: %v\n", err)
				return 1
			}
			return 0
		}
		noun := "rules"
		if cnt.Total == 1 {
			noun = "rule"
		}
		if _, werr := fmt.Fprintf(c.stdout, "%d %s\n", cnt.Total, noun); werr != nil {
			fmt.Fprintf(c.stderr, "diffwalk ignore rules: %v\n", werr)
			return 1
		}
		return 0
	}
	if pf.bools["json"] {
		out := ignoreRulesResult{Source: src.Source, Path: src.Path, Exists: src.Exists, Rules: infos, RepoPath: repoPath, RepoExists: repoExists, RepoRules: repoRules}
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(out); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk ignore rules: %v\n", err)
			return 1
		}
		return 0
	}
	if pf.bools["jsonl"] {
		enc := json.NewEncoder(c.stdout)
		for _, r := range infos {
			if err := enc.Encode(r); err != nil {
				fmt.Fprintf(c.stderr, "diffwalk ignore rules: %v\n", err)
				return 1
			}
		}
		return 0
	}
	exists := "no"
	if repoExists != nil && *repoExists {
		exists = "yes"
	}
	fail := func(err error) int {
		fmt.Fprintf(c.stderr, "diffwalk ignore rules: %v\n", err)
		return 1
	}
	if _, werr := fmt.Fprintf(c.stdout, "source: %s\npath: %s\n", src.Source, src.Path); werr != nil {
		return fail(werr)
	}
	if repoPath != "" {
		if _, werr := fmt.Fprintf(c.stdout, "repo: %s\nrepo exists: %s\n", repoPath, exists); werr != nil {
			return fail(werr)
		}
	}
	for _, r := range infos {
		srcTag := ""
		if r.Source == "repo" {
			srcTag = "  [repo]"
		}
		if _, werr := fmt.Fprintf(c.stdout, "%d: %s%s\n", r.Line, r.Pattern, srcTag); werr != nil {
			return fail(werr)
		}
	}
	return 0
}

type ignorePathResult struct {
	Path       string `json:"path"`
	Exists     bool   `json:"exists"`
	Source     string `json:"source"`
	RepoPath   string `json:"repoPath,omitempty"`
	RepoExists *bool  `json:"repoExists,omitempty"`
}

func (c *ignoreCLI) cmdPath(args []string) int {
	pf, err := parseFlags(args, nil, []string{"json", "jsonl"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk ignore path: %v\n", err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageDocTextFor(c.stdout, ignoreSubDoc("path")))
		return 0
	}
	if pf.bools["json"] && pf.bools["jsonl"] {
		fmt.Fprintln(c.stderr, "diffwalk ignore path: --jsonl cannot be combined with --json")
		return 2
	}
	if len(pf.pos) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk ignore path: unexpected argument %q\n", pf.pos[0])
		return 2
	}
	src, serr := activeIgnoreSource()
	if serr != nil {
		fmt.Fprintf(c.stderr, "diffwalk ignore path: %v\n", serr)
		return 1
	}
	var repoPath string
	var repoExists *bool
	if repo, derr := discoverFromDir(c.dir); derr == nil {
		rsrc, rserr := repoIgnoreSource(repo)
		if rserr != nil {
			fmt.Fprintf(c.stderr, "diffwalk ignore path: %v\n", rserr)
			return 1
		}
		repoPath = rsrc.Path
		exists := rsrc.Exists
		repoExists = &exists
	}
	if pf.bools["json"] || pf.bools["jsonl"] {
		res := ignorePathResult{Path: src.Path, Exists: src.Exists, Source: src.Source, RepoPath: repoPath, RepoExists: repoExists}
		enc := json.NewEncoder(c.stdout)
		if pf.bools["json"] {
			enc.SetIndent("", "  ")
		}
		if err := enc.Encode(res); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk ignore path: %v\n", err)
			return 1
		}
		return 0
	}
	exists := "no"
	if src.Exists {
		exists = "yes"
	}
	fmt.Fprintf(c.stdout, "path: %s\n", src.Path)
	fmt.Fprintf(c.stdout, "exists: %s\n", exists)
	fmt.Fprintf(c.stdout, "source: %s\n", src.Source)
	if repoPath != "" {
		rexists := "no"
		if repoExists != nil && *repoExists {
			rexists = "yes"
		}
		fmt.Fprintf(c.stdout, "repo: %s\n", repoPath)
		fmt.Fprintf(c.stdout, "repo exists: %s\n", rexists)
	}
	return 0
}

func (c *ignoreCLI) cmdInit(args []string) int {
	pf, err := parseFlags(args, nil, []string{"repo"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk ignore init: %v\n", err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageDocTextFor(c.stdout, ignoreSubDoc("init")))
		return 0
	}
	if len(pf.pos) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk ignore init: unexpected argument %q\n", pf.pos[0])
		return 2
	}
	if pf.bools["repo"] {
		return c.cmdInitRepo()
	}
	path := diff.IgnoreConfigPath()
	if path == "" {
		fmt.Fprintln(c.stderr, "diffwalk ignore init: cannot determine the ignore config path")
		return 1
	}
	if err := diff.WriteDefaultIgnoreFile(path); err != nil {
		if errors.Is(err, os.ErrExist) {
			fmt.Fprintf(c.stderr, "diffwalk ignore init: ignore config already exists: %s\n", path)
			return 1
		}
		fmt.Fprintf(c.stderr, "diffwalk ignore init: %v\n", err)
		return 1
	}
	fmt.Fprintf(c.stdout, "wrote %s\n", path)
	return 0
}

// cmdInitRepo writes the commented repository template to .diffwalkignore in
// the current repository root. Outside a repository it is a usage error.
func (c *ignoreCLI) cmdInitRepo() int {
	repo, derr := discoverFromDir(c.dir)
	if derr != nil {
		fmt.Fprintf(c.stderr, "diffwalk ignore init: %v\n", derr)
		return 2
	}
	path := diff.RepoIgnorePath(repo.Dir)
	if err := diff.WriteRepoIgnoreFile(repo.Dir); err != nil {
		if errors.Is(err, os.ErrExist) {
			fmt.Fprintf(c.stderr, "diffwalk ignore init: ignore repo config already exists: %s\n", path)
			return 1
		}
		fmt.Fprintf(c.stderr, "diffwalk ignore init: %v\n", err)
		return 1
	}
	fmt.Fprintf(c.stdout, "wrote %s\n", path)
	return 0
}
