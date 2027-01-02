// Command diffwalk reviews a change set file by file in the terminal.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/config"
	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
	"github.com/lonsty/diffwalk/internal/store"
	"github.com/lonsty/diffwalk/internal/ui"
)

// version is set at build time with -ldflags "-X main.version=v1.2.3".
var version = "dev"

const usageHead = `diffwalk — review a change set file by file in the terminal

USAGE
  diffwalk [options] [base-ref] [head-ref]
  diffwalk <command> [subcommand] [options]
  diffwalk help [<command>...|keys]

COMMANDS
  (none)        start the TUI: review the current repository, or pick one outside a repo
  comment       add, list, edit, resolve and export review comments
  mark          manage reviewed marks for changed files
  bookmark      manage line bookmarks for the current range
  ignore        inspect and init low-attention ignore rules
  stats         print a read-only size summary of the change set
  config        show, init, set or unset configuration keys
  doctor        check the runtime environment (read-only)
  completion    print a bash, zsh or fish completion script
  help          show help for a command, the full key list (help keys) or top-level help (help ?)
  version       print the version (same as --version)

OPTIONS
  --compare MODE   comparison mode: two-dot (default), compare base and head
                   directly like an IDE's branch compare; or three-dot, compare
                   from the merge-base to head so only head's own changes since
                   the fork are listed
  --debug-diff [--json] [--compare MODE] [base] [head]
                   print the resolved refs, files, scope and comment summary
                   instead of starting the TUI (--json prints one machine-
                   readable object; outside a repo lists the repositories found;
                   errors go to stderr with exit code 1)
  -h, --help, -?   show this help (a lone "?" as the first argument does the same)
  -v, --version    show the version

  Base ref detection (no base-ref argument): origin/main, origin/master,
  origin/HEAD, the upstream branch, then a local main or master. The head is
  the working tree. Outside a git work tree diffwalk opens a repository picker
  that scans the current directory up to two group levels deep
  (group/subgroup/repo).

`

const usageTail = `ENVIRONMENT
  DIFFWALK_HOME        data directory for diffwalk.db and history.json (default ~/.diffwalk)
  DIFFWALK_BASE        initial base ref
  DIFFWALK_COMPARE     two-dot (default) or three-dot
  DIFFWALK_LAYOUT      auto (default, side-by-side at 150+ cols), unified or split
  DIFFWALK_WHITESPACE  ignore, 1 or true hides whitespace-only changes in the
                       TUI and the read-only CLIs stats, mark list and
                       comment review (default off)
  DIFFWALK_THEME       auto (default, detect terminal background), dark or light
  DIFFWALK_ICONS       0 turns off Nerd Font icons
  NO_COLOR             non-empty disables colour output (takes precedence over DIFFWALK_THEME)

FILES
  $DIFFWALK_HOME/diffwalk.db        SQLite store: marks, bookmarks, comments
  $DIFFWALK_HOME/history.json       query history across restarts
  $XDG_CONFIG_HOME/diffwalk/config  optional settings file (see config show)
  $XDG_CONFIG_HOME/diffwalk/ignore  low-attention rules, gitignore-style
                                    (built-in defaults when absent; the repo's
                                    .diffwalkignore is appended on top, so
                                    !pattern can clear a default or global rule)

  Precedence: flags > DIFFWALK_* env > config file > defaults.

EXAMPLES
  diffwalk
      review the working tree against the detected base ref
  diffwalk origin/master
      review against an explicit base ref
  diffwalk --compare three-dot main feature/x
      review head's own commits since the fork
  diffwalk comment list --json
      list review comments as JSON
  diffwalk doctor --json
      check the runtime environment as JSON
  diffwalk help keys
      full TUI key reference

Run "diffwalk <command> --help" for a command's options; "diffwalk help keys"
(or "?" inside the TUI) lists every key binding.
`

// usageTopText renders the top-level diffwalk --help text at the current
// output width: the head (USAGE/COMMANDS/OPTIONS) and tail
// (ENVIRONMENT/FILES/EXAMPLES) wrapped with formatUsage. The full key list
// lives in "diffwalk help keys" and the TUI "?" overlay.
func usageTopText() string {
	w := usageWidth()
	return formatUsage(usageHead, w) + formatUsage(usageTail, w)
}

// usageTopTextFor renders the top-level help for stream w (styled on a
// colour terminal).
func usageTopTextFor(w io.Writer) string {
	return usageColorizePlain(usageTopText(), w)
}

func main() {
	// The comment subcommand group is a non-interactive CLI: dispatch it before
	// the TUI flag parsing so `diffwalk comment ...` never starts the TUI.
	if len(os.Args) > 1 && os.Args[1] == "comment" {
		os.Exit(runCommentCLI(os.Args[2:]))
	}
	if len(os.Args) > 1 && os.Args[1] == "ignore" {
		os.Exit(runIgnoreCLI(os.Args[2:]))
	}
	if len(os.Args) > 1 && os.Args[1] == "mark" {
		os.Exit(runMarkCLI(os.Args[2:]))
	}
	if len(os.Args) > 1 && os.Args[1] == "bookmark" {
		os.Exit(runBookmarkCLI(os.Args[2:]))
	}
	if len(os.Args) > 1 && os.Args[1] == "completion" {
		os.Exit(runCompletionCLI(os.Args[2:]))
	}
	if len(os.Args) > 1 && os.Args[1] == "doctor" {
		os.Exit(runDoctorCLI(os.Args[2:]))
	}
	if len(os.Args) > 1 && os.Args[1] == "stats" {
		os.Exit(runStatsCLI(os.Args[2:]))
	}
	if len(os.Args) > 1 && os.Args[1] == "config" {
		os.Exit(runConfigCLI(os.Args[2:]))
	}
	if len(os.Args) > 1 && os.Args[1] == "help" {
		os.Exit(runHelpCLI(os.Args[2:]))
	}
	if len(os.Args) > 1 && os.Args[1] == "version" {
		if len(os.Args) > 2 {
			fmt.Fprintf(os.Stderr, "diffwalk version: unexpected argument %q\n", os.Args[2])
			os.Exit(2)
		}
		fmt.Println("diffwalk " + version)
		return
	}
	// Scan top-level options up to "--" (a ref starting with "-" can follow
	// it). Help and version win immediately; --debug-diff switches to the
	// read-only diagnostic mode with the remaining arguments.
	debugMode := false
	debugArgs := make([]string, 0, len(os.Args))
	for i := 1; i < len(os.Args); i++ {
		a := os.Args[i]
		if a == "--" {
			debugArgs = append(debugArgs, os.Args[i:]...)
			break
		}
		switch a {
		case "-h", "--help", "-?":
			// "-?" is the GNU-style alias for -h; the TUI's "?" inside the
			// terminal shows the same help, so accept it at the top level too.
			fmt.Print(usageTopTextFor(os.Stdout))
			return
		case "-v", "--version":
			fmt.Println("diffwalk " + version)
			return
		case "--debug-diff":
			debugMode = true
			debugArgs = append(debugArgs, a)
		default:
			debugArgs = append(debugArgs, a)
		}
	}
	if debugMode {
		os.Exit(runDebugDiff(debugArgs, os.Stdout, os.Stderr, os.Getwd, git.Discover))
	}

	opts := ui.OptionsFromEnv()
	positionals, compareFlag, err := parseCompareFlag(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "diffwalk:", err)
		os.Exit(2)
	}
	if len(positionals) > 0 && positionals[0] == "?" {
		// "diffwalk ?" is the question-mark spelling of --help (git/lazygit
		// style); a lone "?" is not a valid git ref, so it never shadows a
		// branch.
		fmt.Print(usageTopTextFor(os.Stdout))
		return
	}
	if compareFlag != "" {
		mode, err := git.ParseCompareMode(compareFlag)
		if err != nil {
			fmt.Fprintln(os.Stderr, "diffwalk:", err)
			os.Exit(1)
		}
		opts.Compare = mode
	}
	repo, err := git.Discover()
	var m interface {
		Init() tea.Cmd
		Update(tea.Msg) (tea.Model, tea.Cmd)
		View() string
	}
	if err != nil {
		// Not inside a git work tree: start on the repository picker rooted
		// at the current directory.
		dir, werr := os.Getwd()
		if werr != nil {
			fmt.Fprintln(os.Stderr, "diffwalk:", werr)
			os.Exit(1)
		}
		m = ui.NewRepoPicker(dir, opts)
	} else {
		if !repo.HasCommits() {
			fmt.Fprintln(os.Stderr, "diffwalk: this repository has no commits yet")
			os.Exit(1)
		}
		if len(positionals) > 0 {
			if err := checkPositionalRefs(repo, positionals); err != nil {
				fmt.Fprintln(os.Stderr, "diffwalk:", err)
				os.Exit(2)
			}
		}
		base := opts.Base
		if base == "" {
			base = repo.AutoBase()
		}
		if len(positionals) > 0 {
			base = positionals[0]
		}
		var head string
		if len(positionals) > 1 {
			head = positionals[1]
		}
		sm, err := ui.New(repo, base, opts)
		if err != nil {
			fmt.Fprintln(os.Stderr, "diffwalk:", err)
			os.Exit(1)
		}
		if head != "" {
			sm.SetHead(head)
			if err := sm.Reload(); err != nil {
				fmt.Fprintln(os.Stderr, "diffwalk:", err)
				os.Exit(1)
			}
		}
		m = sm
	}

	// WithMouseAllMotion delivers hover motion events for the light hover
	// highlight; clicks and the wheel still work on terminals that fall back
	// to cell-motion mode.
	//
	// Enable enhanced keyboard reporting (kitty keyboard protocol and xterm
	// modifyOtherKeys) so Shift+Enter in the comment editor is distinguishable
	// from Enter. Terminals that do not support them ignore the sequences; the
	// paired disable restores the terminal state on exit.
	fmt.Print(ui.KeyboardEnable)
	p := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseAllMotion())
	// Wire the program's Send into the model's status dispatcher so temporary
	// status-bar notices (e.g. export results) dismiss themselves after a few
	// seconds even when the user does nothing.
	if b, ok := m.(interface{ BindStatusSender(func(tea.Msg)) }); ok {
		b.BindStatusSender(p.Send)
	}
	_, runErr := p.Run()
	// Mouse motion reports can already be queued in the tty input buffer when
	// the program stops reading but before the terminal has processed the
	// mouse-off sequences. Discard them so the shell does not echo a report
	// such as "35;60;48M" at the prompt after exit.
	flushTTYInput()
	fmt.Print(ui.KeyboardDisable)
	if runErr != nil {
		fmt.Fprintln(os.Stderr, "diffwalk:", runErr)
		os.Exit(1)
	}
}

// topLevelCommandNames are the subcommand words shown in the top-level help.
var topLevelCommandNames = []string{"comment", "mark", "bookmark", "ignore", "stats", "config", "doctor", "completion", "help", "version"}

// isKnownTopLevelRef reports whether arg is a valid base ref: the repository
// has a branch, tag or revision with that name. Outside a repository nothing
// resolves, so the positional is treated as a typo'd subcommand.
func isKnownTopLevelRef(repo *git.Repository, arg string, explicitRef bool) bool {
	if repo == nil {
		return false
	}
	if !explicitRef && strings.HasPrefix(arg, "-") {
		return false
	}
	if explicitRef {
		_, ok := repo.ResolveAfterDashDash(arg)
		return ok
	}
	return repo.IsRef(arg)
}

// checkPositionalRefs validates the first two positional refs (base, head)
// against repo: the first reports "unknown subcommand or ref" (with
// subcommand suggestions), the head reports "unknown ref" and must resolve to
// a single commit (git diff rejects ranges there). An empty head positional
// means the working tree and is skipped. Any positional starting with "-"
// must have followed "--" (parseCompareFlag rejects it otherwise) and is
// resolved to its commit hash before it reaches git; resolved values are
// written back into positionals. An error means the caller should exit 2.
func checkPositionalRefs(repo *git.Repository, positionals []string) error {
	for i := 0; i < len(positionals) && i < 2; i++ {
		arg := positionals[i]
		if arg == "" && i > 0 {
			continue
		}
		if i == 0 {
			if err := checkTopLevelRef(repo, arg, strings.HasPrefix(arg, "-")); err != nil {
				return err
			}
		} else if strings.HasPrefix(arg, "-") {
			if _, ok := repo.ResolveAfterDashDash(arg); !ok {
				return fmt.Errorf("%s", unknownHeadRefMessage(arg))
			}
		} else if !repo.IsCommitRef(arg) {
			return fmt.Errorf("%s", unknownHeadRefMessage(arg))
		}
		if strings.HasPrefix(arg, "-") {
			if full, ok := repo.ResolveAfterDashDash(arg); ok {
				positionals[i] = full
			}
		}
	}
	return nil
}

// checkTopLevelRef rejects a first positional that is not a resolvable ref
// (for example a misspelled subcommand such as "commet") with a diffwalk-owned
// error that suggests the nearest subcommand, instead of letting git print its
// "ambiguous argument ... unknown revision" message with a git usage hint.
// A name that exists as a local branch or tag is accepted because it is a
// valid base ref: a branch may share a name with a subcommand.
func checkTopLevelRef(repo *git.Repository, arg string, explicitRef bool) error {
	if isKnownTopLevelRef(repo, arg, explicitRef) {
		return nil
	}
	return fmt.Errorf("%s", unknownRefMessage(arg))
}

// unknownRefMessage formats the diffwalk-owned error for a first positional
// that is not a resolvable ref: the argument, a did-you-mean suggestion over
// the top-level subcommand names, and the help hint.
func unknownRefMessage(arg string) string {
	suffix := ""
	if hits := suggestNearest(arg, topLevelCommandNames, 2); len(hits) > 0 {
		for i, h := range hits {
			hits[i] = fmt.Sprintf("%q", h)
		}
		suffix = " (did you mean " + strings.Join(hits, " or ") + "?)"
	}
	return fmt.Sprintf("unknown subcommand or ref: %q%s\nRun \"diffwalk --help\" for usage.", arg, suffix)
}

// unknownHeadRefMessage formats the diffwalk-owned error for a non-first
// positional (head ref) that is not a resolvable git ref: "unknown ref"
// plus the same did-you-mean suggestion over the subcommand names and the
// help hint.
func unknownHeadRefMessage(arg string) string {
	suffix := ""
	if hits := suggestNearest(arg, topLevelCommandNames, 2); len(hits) > 0 {
		for i, h := range hits {
			hits[i] = fmt.Sprintf("%q", h)
		}
		suffix = " (did you mean " + strings.Join(hits, " or ") + "?)"
	}
	return fmt.Sprintf("unknown ref: %q%s\nRun \"diffwalk --help\" for usage.", arg, suffix)
}

// topLevelOptionCandidates lists the top-level flags the did-you-mean
// suggester compares unknown options against, without the leading dashes.
var topLevelOptionCandidates = []string{"h", "help", "?", "v", "version", "compare", "debug-diff", "json"}

// unknownTopLevelOptionError builds the diffwalk-owned error for an unknown
// top-level option: the option name plus a did-you-mean suggestion. The
// argument is never forwarded to git.
func unknownTopLevelOptionError(arg string) error {
	base := strings.TrimLeft(arg, "-")
	suffix := ""
	hits := suggestNearest(base, topLevelOptionCandidates, 2)
	if len(hits) == 0 {
		lower := strings.ToLower(base)
		// A single-dash long option (-version/-help) has an exact bare-name
		// match; suggestNearest skips exact matches, so add the canonical form.
		for _, c := range topLevelOptionCandidates {
			if len(c) > 1 && c == lower {
				hits = []string{c}
				break
			}
		}
	}
	if len(hits) == 0 {
		lower := strings.ToLower(base)
		if len(base) == 1 {
			// suggestNearest needs two characters; a single-letter flag still
			// gets its case-insensitive short option and long counterpart.
			for _, c := range topLevelOptionCandidates {
				if len(c) == 1 && c == lower {
					hits = append(hits, c)
					if c == "v" {
						hits = append(hits, "version")
					} else if c == "h" {
						hits = append(hits, "help")
					}
					break
				}
			}
		}
	}
	if len(hits) > 0 {
		for i, h := range hits {
			prefix := "--"
			if len(h) == 1 {
				prefix = "-"
			}
			hits[i] = prefix + h
		}
		suffix = " (did you mean " + strings.Join(hits, " or ") + "?)"
	}
	return fmt.Errorf("unknown option: %s%s\nRun \"diffwalk --help\" for usage.", arg, suffix)
}

// parseCompareFlag pulls --compare (with either "--compare MODE" or
// "--compare=MODE") out of the arguments and returns the remaining
// positionals. Unknown top-level options are rejected with a did-you-mean
// error instead of being passed to git as refs; "--" ends option parsing and
// the remaining arguments are positionals even when they start with "-".
func parseCompareFlag(args []string) (positionals []string, compare string, err error) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			positionals = append(positionals, args[i+1:]...)
			return positionals, compare, nil
		}
		switch {
		case a == "--compare":
			if i+1 >= len(args) {
				return nil, "", fmt.Errorf("--compare needs a mode (two-dot or three-dot)")
			}
			compare = args[i+1]
			i++
		case strings.HasPrefix(a, "--compare="):
			compare = strings.TrimPrefix(a, "--compare=")
			if compare == "" {
				return nil, "", fmt.Errorf("--compare needs a mode (two-dot or three-dot)")
			}
		case a == "-h" || a == "--help" || a == "-?" || a == "-v" || a == "--version" || a == "--debug-diff":
			// Handled by main's earlier flag scan; ignore here so both paths
			// accept the same option set.
		case a == "--json":
			// --json is only meaningful with --debug-diff (runDebugDiff strips
			// it before calling parseCompareFlag); reaching it here is an error.
			return nil, "", fmt.Errorf("--json requires --debug-diff")
		case len(a) > 1 && a[0] == '-':
			return nil, "", unknownTopLevelOptionError(a)
		default:
			positionals = append(positionals, a)
		}
	}
	return positionals, compare, nil
}

// JSON shapes for --debug-diff --json (camelCase, matching the comment CLI).
type debugFileJSON struct {
	Path         string `json:"path"`
	OldPath      string `json:"oldPath,omitempty"`
	Status       string `json:"status"`
	Added        int    `json:"added"`
	Deleted      int    `json:"deleted"`
	LowAttention bool   `json:"lowAttention"`
}

type debugRefJSON struct {
	Label string `json:"label"`
	Rev   string `json:"rev"`
}

type debugScopeJSON struct {
	Key  string `json:"key"`
	Kind string `json:"kind"`
}

type debugStoreJSON struct {
	Path      string `json:"path"`
	Available bool   `json:"available"`
	Error     string `json:"error,omitempty"`
}

type debugFileCountsJSON struct {
	Path     string `json:"path"`
	Total    int    `json:"total"`
	Open     int    `json:"open"`
	Resolved int    `json:"resolved"`
	Outdated int    `json:"outdated"`
}

type debugCommentsJSON struct {
	Total    int                   `json:"total"`
	Open     int                   `json:"open"`
	Resolved int                   `json:"resolved"`
	Outdated int                   `json:"outdated"`
	Files    []debugFileCountsJSON `json:"files"`
	Error    string                `json:"error,omitempty"`
}

type debugIgnoreJSON struct {
	Path       string `json:"path"`
	RepoPath   string `json:"repoPath,omitempty"`
	RepoExists bool   `json:"repoExists,omitempty"`
	Error      string `json:"error,omitempty"`
}

type debugRepoJSON struct {
	Rel    string `json:"rel"`
	Branch string `json:"branch"`
}

type debugReport struct {
	RepoRoot  *string            `json:"repoRoot"`
	Repos     *[]debugRepoJSON   `json:"repos,omitempty"`
	Compare   string             `json:"compare,omitempty"`
	MergeBase string             `json:"mergeBase,omitempty"`
	Base      debugRefJSON       `json:"base"`
	Head      debugRefJSON       `json:"head"`
	GitDiff   []string           `json:"gitDiff,omitempty"`
	Ignore    debugIgnoreJSON    `json:"ignore"`
	Files     []debugFileJSON    `json:"files"`
	Scope     debugScopeJSON     `json:"scope"`
	Store     *debugStoreJSON    `json:"store,omitempty"`
	Comments  *debugCommentsJSON `json:"comments,omitempty"`
}

func writeDebugJSON(stdout io.Writer, rep debugReport) int {
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(rep); err != nil {
		return 1
	}
	return 0
}

// runDebugDiff is the diagnostic behind --debug-diff. Usage:
//
//	diffwalk --debug-diff [--json] [--compare MODE] [base] [head]
//
// It prints the resolved refs, the git arguments they turn into, and every
// file git reports, answering "is the list empty, or is it failing to render"
// without a terminal. IO, the working directory and repository discovery are
// injectable so the output and exit codes can be tested; it returns the
// process exit code instead of calling os.Exit.
func runDebugDiff(args []string, stdout, stderr io.Writer, getwd func() (string, error), discover func() (*git.Repository, error)) int {
	jsonOut := false
	filtered := make([]string, 0, len(args))
	for i, a := range args {
		if a == "--" {
			filtered = append(filtered, args[i:]...)
			break
		}
		if a == "--json" {
			jsonOut = true
			continue
		}
		filtered = append(filtered, a)
	}
	args = filtered
	// Validate top-level options before any repository discovery so unknown
	// flags fail the same way inside and outside a work tree.
	pos, compare, perr := parseCompareFlag(args)
	if perr != nil {
		fmt.Fprintln(stderr, "diffwalk:", perr)
		return 2
	}
	args = pos
	repo, err := discover()
	if err != nil {
		// Outside a git work tree, report what the repository picker would
		// scan so discovery can be checked without a terminal.
		dir, werr := getwd()
		if werr != nil {
			fmt.Fprintln(stderr, "diffwalk:", werr)
			return 1
		}
		infos := git.DiscoverRepos(dir)
		if jsonOut {
			empty := []debugRepoJSON{}
			rep := debugReport{RepoRoot: nil, Repos: &empty}
			for _, info := range infos {
				st := git.StatusSummary(info.Path)
				branch := st.Branch
				if st.Empty {
					branch = "(no commits)"
				} else if st.Detached {
					branch = "@" + st.DetachedShort
				}
				*rep.Repos = append(*rep.Repos, debugRepoJSON{Rel: info.Rel, Branch: branch})
			}
			return writeDebugJSON(stdout, rep)
		}
		fmt.Fprintf(stdout, "repo root : (none — %s is not a git work tree)\n", dir)
		fmt.Fprintf(stdout, "repos     : %d\n", len(infos))
		for _, info := range infos {
			st := git.StatusSummary(info.Path)
			branch := st.Branch
			if st.Empty {
				branch = "(no commits)"
			} else if st.Detached {
				branch = "@" + st.DetachedShort
			}
			fmt.Fprintf(stdout, "  %s  %s\n", info.Rel, branch)
		}
		return 0
	}

	// Match the TUI: an empty repository reports its own message before any
	// ref validation.
	if !repo.HasCommits() {
		fmt.Fprintln(stderr, "diffwalk: this repository has no commits yet")
		return 1
	}
	// Validate the positional refs (base, head) before any diff runs: a
	// misspelled subcommand or unknown head ref gets the diffwalk-owned error
	// and exit 2 instead of git's ambiguous-argument message. A dash-prefixed
	// ref (given after "--") is resolved to its commit hash first.
	if len(args) > 0 {
		pos := args
		if len(pos) > 2 {
			pos = pos[:2]
		}
		if err := checkPositionalRefs(repo, pos); err != nil {
			fmt.Fprintln(stderr, "diffwalk:", err)
			return 2
		}
		if len(pos) <= len(args) {
			copy(args, pos)
		}
	}
	cfg, cfgErr := config.Load()
	if cfgErr != nil {
		fmt.Fprintln(stderr, "diffwalk:", cfgErr)
		return 1
	}
	if compare == "" {
		// Match the TUI and the comment CLI: DIFFWALK_COMPARE (or the config
		// file) selects the mode when --compare is not given.
		compare = envOrConfig("DIFFWALK_COMPARE", cfg.Compare)
	}
	mode, merr := git.ParseCompareMode(compare)
	if merr != nil {
		fmt.Fprintln(stderr, "diffwalk:", merr)
		return 1
	}
	base, head := "", ""
	if len(args) > 0 {
		base = args[0]
	} else {
		base = envOrConfig("DIFFWALK_BASE", cfg.Base)
		if base == "" {
			base = repo.AutoBase()
		}
	}
	if len(args) > 1 {
		head = args[1]
	}

	baseRef := git.Ref{Branch: base}.Resolved(repo)
	headRef := git.Ref{Branch: head}.Resolved(repo)

	dirCopy := repo.Dir
	rep := debugReport{
		RepoRoot: &dirCopy,
		Compare:  mode.String(),
		Base:     debugRefJSON{Label: baseRef.Label(), Rev: baseRef.Rev()},
		Head:     debugRefJSON{Label: headRef.Label(), Rev: headRef.Rev()},
		Files:    []debugFileJSON{},
	}
	out := stdout
	if jsonOut {
		stdout = io.Discard // text-mode bytes are built but never written
	}
	writeAll := func(format string, a ...any) { fmt.Fprintf(stdout, format, a...) }
	writeAll("repo root : %s\n", repo.Dir)
	writeAll("compare   : %s\n", mode)
	if base != "" {
		if mb, err := repo.MergeBase(base, head); err == nil {
			rep.MergeBase = mb
			writeAll("merge-base: %s\n", mb)
		} else {
			writeAll("merge-base: error: %v\n", err)
		}
	}
	writeAll("base      : %s  (rev %q)\n", baseRef.Label(), baseRef.Rev())
	writeAll("head      : %s  (rev %q)\n", headRef.Label(), headRef.Rev())
	if rng, err := repo.DiffRange(mode, base, head); err == nil {
		rep.GitDiff = rng
		writeAll("git diff  : %v\n", rng)
	} else {
		writeAll("git diff  : error: %v\n", err)
	}

	ignorePath := diff.IgnoreConfigPath()
	repoIgnore := diff.RepoIgnorePath(repo.Dir)
	repoExists := false
	if info, err := os.Stat(repoIgnore); err == nil && !info.IsDir() {
		repoExists = true
	}
	rep.Ignore = debugIgnoreJSON{Path: ignorePath, RepoPath: repoIgnore, RepoExists: repoExists}
	rules, ierr := diff.LoadEffectiveIgnoreRules(ignorePath, repo.Dir)
	if ierr != nil {
		rep.Ignore.Error = ierr.Error()
		writeAll("ignore    : error: %v\n", ierr)
	} else {
		writeAll("ignore    : %s\n", ignorePath)
		if repoExists {
			writeAll("ignore repo: %s\n", repoIgnore)
		}
	}
	files, err := repo.ListChanged(mode, base, head, rules.Match)
	if err != nil {
		fmt.Fprintf(stdout, "listChanged: error: %v\n", err)
		fmt.Fprintln(stderr, "diffwalk:", err)
		return 1
	}
	hidden := 0
	for _, f := range files {
		if f.LowAttention {
			hidden++
		}
	}
	writeAll("files     : %d (%d low-attention)\n", len(files), hidden)
	for _, f := range files {
		mark := " "
		if f.LowAttention {
			mark = "h"
		}
		status := byte('M')
		if f.Status != 0 {
			status = byte(f.Status)
		}
		extra := ""
		if f.OldPath != "" {
			extra = " <- " + f.OldPath
		}
		writeAll("  %s %c %s%s +%d -%d\n", mark, status, f.Path, extra, f.Added, f.Deleted)
		rep.Files = append(rep.Files, debugFileJSON{
			Path: f.Path, OldPath: f.OldPath, Status: string(status),
			Added: f.Added, Deleted: f.Deleted, LowAttention: f.LowAttention,
		})
	}
	scopeSummary := writeDebugScopeSummary(stdout, repo, mode, base, head, baseRef, headRef, files)
	rep.Scope = scopeSummary.Scope
	rep.Store = scopeSummary.Store
	rep.Comments = scopeSummary.Comments
	if jsonOut {
		return writeDebugJSON(out, rep)
	}
	return 0
}

// debugScopeSummary is the structured scope/store/comment summary shared by
// the text renderer and the --json report.
type debugScopeSummary struct {
	Scope    debugScopeJSON
	Store    *debugStoreJSON
	Comments *debugCommentsJSON
}

// writeDebugScopeSummary writes the read-only scope, store and comment
// summary lines to stdout and returns the same data for the JSON report: the
// current review identity key and kind, the comment store state and the
// current scope's three-type comment counts overall and per commented file
// (path-sorted). Store failures are reported in the output without changing
// the exit code.
func writeDebugScopeSummary(stdout io.Writer, repo *git.Repository, mode git.CompareMode, baseArg, headArg string, baseRef, headRef git.Ref, files []diff.FileEntry) debugScopeSummary {
	key := ""
	kind := ""
	scopeBase, scopeHead := baseRef, headRef
	if scopeBase.Rev() != "" || scopeBase.Branch != "" {
		// The scope key uses the same ref resolution as the comment CLI:
		// branch names stay branch refs, tags and commit hashes become pinned
		// commits, so the debug summary looks at the same scope the CLI/TUI
		// writes to.
		if r, rerr := resolveRefArg(repo, baseArg); rerr == nil {
			scopeBase = r
		}
		if headArg != "" {
			if r, rerr := resolveRefArg(repo, headArg); rerr == nil {
				scopeHead = r
			}
		} else {
			scopeHead = git.Ref{}
		}
		hb := repo.HeadBranchName()
		var mr bool
		key, mr = store.ReviewIdentity(repo, mode, scopeBase, scopeHead, hb)
		kind = "range"
		if mr {
			kind = "mr"
		}
		fmt.Fprintf(stdout, "scope     : %s (%s)\n", key, kind)
	} else {
		fmt.Fprintln(stdout, "scope     : (unavailable)")
	}
	res := debugScopeSummary{Scope: debugScopeJSON{Key: key, Kind: kind}}
	db, err := store.Open(repo)
	if err != nil {
		res.Store = &debugStoreJSON{Path: filepath.Join(store.HomeDir(), "diffwalk.db"), Available: false, Error: err.Error()}
		fmt.Fprintf(stdout, "store     : unavailable: %v\n", err)
		return res
	}
	defer db.Close()
	dbPath := filepath.Join(store.HomeDir(), "diffwalk.db")
	res.Store = &debugStoreJSON{Path: dbPath, Available: true}
	fmt.Fprintf(stdout, "store     : %s\n", dbPath)
	if key == "" {
		fmt.Fprintln(stdout, "comments  : (scope unavailable)")
		return res
	}
	comments, err := db.LoadCommentsChecked(key)
	if err != nil {
		res.Comments = &debugCommentsJSON{Files: []debugFileCountsJSON{}, Error: err.Error()}
		fmt.Fprintf(stdout, "comments  : unavailable: %v\n", err)
		return res
	}
	if len(comments) == 0 {
		res.Comments = &debugCommentsJSON{Files: []debugFileCountsJSON{}}
		fmt.Fprintln(stdout, "comments  : 0")
		return res
	}
	outdated := debugOutdated(repo, mode, scopeBase, scopeHead, files, comments)
	total := comment.Counts{}
	type fileCount struct {
		path   string
		counts comment.Counts
	}
	perFile := make([]fileCount, 0, len(comments))
	for path, byID := range comments {
		cnt := comment.Count(byID, outdated[path])
		total.Open += cnt.Open
		total.Resolved += cnt.Resolved
		total.Outdated += cnt.Outdated
		perFile = append(perFile, fileCount{path: path, counts: cnt})
	}
	if total.Outdated > 0 {
		fmt.Fprintf(stdout, "comments  : %d (open %d, resolved %d, outdated %d)\n", total.Total(), total.Open, total.Resolved, total.Outdated)
	} else {
		fmt.Fprintf(stdout, "comments  : %d (open %d, resolved %d)\n", total.Total(), total.Open, total.Resolved)
	}
	sort.Slice(perFile, func(i, j int) bool { return perFile[i].path < perFile[j].path })
	jf := make([]debugFileCountsJSON, 0, len(perFile))
	for _, fc := range perFile {
		fmt.Fprintf(stdout, "  %s  total %d · open %d · resolved %d · outdated %d\n",
			fc.path, fc.counts.Total(), fc.counts.Open, fc.counts.Resolved, fc.counts.Outdated)
		jf = append(jf, debugFileCountsJSON{
			Path: fc.path, Total: fc.counts.Total(), Open: fc.counts.Open,
			Resolved: fc.counts.Resolved, Outdated: fc.counts.Outdated,
		})
	}
	res.Comments = &debugCommentsJSON{
		Total: total.Total(), Open: total.Open, Resolved: total.Resolved, Outdated: total.Outdated, Files: jf,
	}
	return res
}

// debugOutdated derives outdated state for the scope's comments against the
// current comparison (read-only): the baseline commit plus the head/base
// blob hashes of the change set.
func debugOutdated(repo *git.Repository, mode git.CompareMode, baseRef, headRef git.Ref, files []diff.FileEntry, comments map[string]map[string]comment.Comment) map[string]map[string]bool {
	baseCommit := store.BaselineCommit(repo, mode, baseRef, headRef)
	headPaths := make([]string, 0, len(files))
	basePaths := make([]string, 0, len(files))
	for i := range files {
		headPaths = append(headPaths, files[i].Path)
		old := files[i].OldPath
		if old == "" {
			old = files[i].Path
		}
		basePaths = append(basePaths, old)
	}
	blobs := comment.AnchorBlobs{
		Head: repo.Fingerprints(headRef.Rev(), headPaths),
		Base: repo.Fingerprints(baseCommit, basePaths),
	}
	return comment.ComputeOutdated(repo, baseCommit, headRef, files, blobs, comments)
}

// flushTTYInput discards pending terminal input on the controlling tty.
func flushTTYInput() {
	flushFD(int(os.Stdin.Fd()))
	if f, err := os.OpenFile("/dev/tty", os.O_RDWR, 0); err == nil {
		flushFD(int(f.Fd()))
		_ = f.Close()
	}
}

// envOrConfig returns the environment variable when non-empty, otherwise the
// config file value.
func envOrConfig(envName, cfgValue string) string {
	if v := os.Getenv(envName); v != "" {
		return v
	}
	return cfgValue
}
