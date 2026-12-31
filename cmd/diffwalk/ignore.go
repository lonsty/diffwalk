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
	dir    string // working directory used for repository discovery / path resolution
}

const ignoreUsage = `usage:
  diffwalk ignore check PATH... [--json]
  diffwalk ignore rules [--json]
  diffwalk ignore path [--json]
  diffwalk ignore init

check reports whether each path is a low-attention file under the active
ignore rules and which rule line matched (exit 0 when at least one path is
low-attention, 1 when none are, 2 on a usage or path error). Paths may be
relative to the current directory or the repository root, or absolute inside
the repository.
rules lists the active rules (the user config file when present, otherwise
the built-in defaults) with their source line numbers.
path prints the global ignore config path and whether it exists.
init writes the commented default rules to the global ignore config; it never
overwrites an existing file and exits 1 when one is already there.

The ignore config path is $XDG_CONFIG_HOME/diffwalk/ignore, or
~/.config/diffwalk/ignore when XDG_CONFIG_HOME is unset.
`

func runIgnoreCLI(args []string) int {
	c := &ignoreCLI{stdout: os.Stdout, stderr: os.Stderr}
	if len(args) == 0 {
		fmt.Fprint(c.stderr, ignoreUsage)
		return 2
	}
	return c.run(args)
}

func (c *ignoreCLI) run(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(c.stderr, ignoreUsage)
		return 2
	}
	sub := args[0]
	rest := args[1:]
	switch sub {
	case "help", "-h", "--help":
		fmt.Fprint(c.stdout, ignoreUsage)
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
		fmt.Fprintf(c.stderr, "diffwalk ignore: unknown subcommand %q\n\n%s", sub, ignoreUsage)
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
	pf, err := parseFlags(args, nil, []string{"json"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk ignore check: %v\n", err)
		return 2
	}
	if len(pf.pos) == 0 {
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
	rules, err := diff.LoadIgnoreRules(src.Path)
	if err != nil {
		// An unreadable config must not be reported as if its rules came from
		// the file: fail instead of silently evaluating the defaults.
		fmt.Fprintf(c.stderr, "diffwalk ignore check: %v\n", err)
		return 2
	}
	items := make([]ignoreCheckItem, 0, len(pf.pos))
	any := false
	for _, arg := range pf.pos {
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
		items = append(items, ignoreCheckItem{
			Path: rel, LowAttention: low, Matched: ok,
			Line: m.Line, Pattern: m.Pattern, Source: src.Source,
		})
	}
	if pf.bools["json"] {
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(items); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk ignore check: %v\n", err)
			return 2 // 1 means "no low-attention path", so an I/O failure must differ
		}
	} else {
		for _, it := range items {
			switch {
			case it.LowAttention:
				fmt.Fprintf(c.stdout, "%s  low-attention  line %d: %s\n", it.Path, it.Line, it.Pattern)
			case it.Matched:
				fmt.Fprintf(c.stdout, "%s  not low-attention  line %d: %s\n", it.Path, it.Line, it.Pattern)
			default:
				fmt.Fprintf(c.stdout, "%s  normal\n", it.Path)
			}
		}
	}
	if any {
		return 0
	}
	return 1
}

// ignoreRulesResult is the --json shape of `ignore rules`.
type ignoreRulesResult struct {
	Source string                `json:"source"`
	Path   string                `json:"path"`
	Exists bool                  `json:"exists"`
	Rules  []diff.IgnoreRuleInfo `json:"rules"`
}

func (c *ignoreCLI) cmdRules(args []string) int {
	pf, err := parseFlags(args, nil, []string{"json"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk ignore rules: %v\n", err)
		return 2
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
	rules, err := diff.LoadIgnoreRules(src.Path)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk ignore rules: %v\n", err)
		return 1
	}
	infos := rules.Rules()
	if infos == nil {
		infos = []diff.IgnoreRuleInfo{}
	}
	if pf.bools["json"] {
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(ignoreRulesResult{Source: src.Source, Path: src.Path, Exists: src.Exists, Rules: infos}); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk ignore rules: %v\n", err)
			return 1
		}
		return 0
	}
	fmt.Fprintf(c.stdout, "source: %s\n", src.Source)
	fmt.Fprintf(c.stdout, "path: %s\n", src.Path)
	for _, r := range infos {
		fmt.Fprintf(c.stdout, "%d: %s\n", r.Line, r.Pattern)
	}
	return 0
}

type ignorePathResult struct {
	Path   string `json:"path"`
	Exists bool   `json:"exists"`
	Source string `json:"source"`
}

func (c *ignoreCLI) cmdPath(args []string) int {
	pf, err := parseFlags(args, nil, []string{"json"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk ignore path: %v\n", err)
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
	if pf.bools["json"] {
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(ignorePathResult{Path: src.Path, Exists: src.Exists, Source: src.Source}); err != nil {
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
	return 0
}

func (c *ignoreCLI) cmdInit(args []string) int {
	pf, err := parseFlags(args, nil, nil)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk ignore init: %v\n", err)
		return 2
	}
	if len(pf.pos) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk ignore init: unexpected argument %q\n", pf.pos[0])
		return 2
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
