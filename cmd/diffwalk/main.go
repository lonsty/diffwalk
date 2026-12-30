// Command diffwalk reviews a change set file by file in the terminal.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
	"github.com/lonsty/diffwalk/internal/store"
	"github.com/lonsty/diffwalk/internal/ui"
)

// version is set at build time with -ldflags "-X main.version=v1.2.3".
var version = "dev"

const usageHead = `diffwalk — review a change set file by file in the terminal

usage:
  diffwalk [options] [base-ref] [head-ref]
  diffwalk comment <list|export|scopes|summary|show|add|move|reply|edit|resolve|reopen|delete> [options]

  With no argument the base ref is detected:
  origin/main, origin/master, origin/HEAD, the upstream branch,
  then a local main or master. The head is the working tree.

  Outside a git work tree diffwalk opens a repository picker that scans
  the current directory up to two group levels deep (group/subgroup/repo).

options:
  --compare MODE   two-dot (default): compare base and head directly,
                   like an IDE's branch compare
                   three-dot: compare from the merge-base to head, so
                   only head's own changes since the fork are listed
  -h, --help       this text
  -v, --version    version

`

const usageTail = `comments live in a global SQLite database at $DIFFWALK_HOME/diffwalk.db
(default ~/.diffwalk/diffwalk.db); run "diffwalk comment --help" for the
comment CLI subcommands.

low-attention files (lock files, generated code, tests) follow the rules in
$XDG_CONFIG_HOME/diffwalk/ignore (~/.config/diffwalk/ignore), using
gitignore-style syntax; without that file the built-in defaults apply.

environment:
  DIFFWALK_HOME     data directory for diffwalk.db (default ~/.diffwalk)
  DIFFWALK_BASE     initial base ref
  DIFFWALK_COMPARE  two-dot (default) or three-dot
  DIFFWALK_LAYOUT   auto (default, side-by-side at 150+ cols), unified or split
  DIFFWALK_WHITESPACE  ignore, 1 or true hides whitespace-only changes (default off)
  DIFFWALK_THEME    auto (default, detect terminal background), dark or light
  DIFFWALK_ICONS    0 turns off Nerd Font icons
  NO_COLOR          non-empty disables colour output (takes precedence over DIFFWALK_THEME)

diagnostics:
  --debug-diff [--compare MODE] [base] [head]
                                   print the resolved refs, files, scope and
                                   comment summary, no TUI
                                   (outside a repo: list the repositories found;
                                   errors go to stderr with exit code 1)
`

func main() {
	// The comment subcommand group is a non-interactive CLI: dispatch it before
	// the TUI flag parsing so `diffwalk comment ...` never starts the TUI.
	if len(os.Args) > 1 && os.Args[1] == "comment" {
		os.Exit(runCommentCLI(os.Args[2:]))
	}
	debugArgs := make([]string, 0, len(os.Args))
	for _, a := range os.Args[1:] {
		switch a {
		case "-h", "--help":
			fmt.Print(usageHead, ui.KeymapUsageText(), "\n", usageTail)
			return
		case "-v", "--version":
			fmt.Println("diffwalk " + version)
			return
		case "--debug-diff":
		default:
			debugArgs = append(debugArgs, a)
		}
	}
	for _, a := range os.Args[1:] {
		if a == "--debug-diff" {
			os.Exit(runDebugDiff(debugArgs, os.Stdout, os.Stderr, os.Getwd, git.Discover))
		}
	}

	opts := ui.OptionsFromEnv()
	positionals, compareFlag, err := parseCompareFlag(os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, "diffwalk:", err)
		os.Exit(1)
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
		base := os.Getenv("DIFFWALK_BASE")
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

// parseCompareFlag pulls --compare (with either "--compare MODE" or
// "--compare=MODE") out of the arguments and returns the remaining
// positionals.
func parseCompareFlag(args []string) (positionals []string, compare string, err error) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--compare":
			if i+1 >= len(args) {
				return nil, "", fmt.Errorf("--compare needs a mode (two-dot or three-dot)")
			}
			compare = args[i+1]
			i++
		case strings.HasPrefix(a, "--compare="):
			compare = strings.TrimPrefix(a, "--compare=")
		default:
			positionals = append(positionals, a)
		}
	}
	return positionals, compare, nil
}

// runDebugDiff is the diagnostic behind --debug-diff. Usage:
//
//	diffwalk --debug-diff [--compare MODE] [base] [head]
//
// It prints the resolved refs, the git arguments they turn into, and every
// file git reports, answering "is the list empty, or is it failing to render"
// without a terminal. IO, the working directory and repository discovery are
// injectable so the output and exit codes can be tested; it returns the
// process exit code instead of calling os.Exit.
func runDebugDiff(args []string, stdout, stderr io.Writer, getwd func() (string, error), discover func() (*git.Repository, error)) int {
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

	args, compare, perr := parseCompareFlag(args)
	if perr != nil {
		fmt.Fprintln(stderr, "diffwalk:", perr)
		return 1
	}
	if compare == "" {
		// Match the TUI and the comment CLI: DIFFWALK_COMPARE selects the
		// mode when --compare is not given.
		compare = os.Getenv("DIFFWALK_COMPARE")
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
		base = os.Getenv("DIFFWALK_BASE")
		if base == "" {
			base = repo.AutoBase()
		}
	}
	if len(args) > 1 {
		head = args[1]
	}

	baseRef := git.Ref{Branch: base}.Resolved(repo)
	headRef := git.Ref{Branch: head}.Resolved(repo)

	fmt.Fprintf(stdout, "repo root : %s\n", repo.Dir)
	fmt.Fprintf(stdout, "compare   : %s\n", mode)
	if base != "" {
		if mb, err := repo.MergeBase(base, head); err == nil {
			fmt.Fprintf(stdout, "merge-base: %s\n", mb)
		} else {
			fmt.Fprintf(stdout, "merge-base: error: %v\n", err)
		}
	}
	fmt.Fprintf(stdout, "base      : %s  (rev %q)\n", baseRef.Label(), baseRef.Rev())
	fmt.Fprintf(stdout, "head      : %s  (rev %q)\n", headRef.Label(), headRef.Rev())
	if rng, err := repo.DiffRange(mode, base, head); err == nil {
		fmt.Fprintf(stdout, "git diff  : %v\n", rng)
	} else {
		fmt.Fprintf(stdout, "git diff  : error: %v\n", err)
	}

	ignorePath := diff.IgnoreConfigPath()
	rules, ierr := diff.LoadIgnoreRules(ignorePath)
	if ierr != nil {
		fmt.Fprintf(stdout, "ignore    : error: %v\n", ierr)
	} else {
		fmt.Fprintf(stdout, "ignore    : %s\n", ignorePath)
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
	fmt.Fprintf(stdout, "files     : %d (%d low-attention)\n", len(files), hidden)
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
		fmt.Fprintf(stdout, "  %s %c %s%s +%d -%d\n", mark, status, f.Path, extra, f.Added, f.Deleted)
	}
	writeDebugScopeSummary(stdout, repo, mode, base, head, baseRef, headRef, files)
	return 0
}

// writeDebugScopeSummary appends the read-only scope, store and comment
// summary to the --debug-diff output: the current review identity key and
// kind, the comment store state and the current scope's three-type comment
// counts overall and per commented file (path-sorted). Store failures are
// reported in the output without changing the exit code.
func writeDebugScopeSummary(stdout io.Writer, repo *git.Repository, mode git.CompareMode, baseArg, headArg string, baseRef, headRef git.Ref, files []diff.FileEntry) {
	key := ""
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
		kind := "range"
		if mr {
			kind = "mr"
		}
		fmt.Fprintf(stdout, "scope     : %s (%s)\n", key, kind)
	} else {
		fmt.Fprintln(stdout, "scope     : (unavailable)")
	}
	db, err := store.Open(repo)
	if err != nil {
		fmt.Fprintf(stdout, "store     : unavailable: %v\n", err)
		return
	}
	defer db.Close()
	fmt.Fprintf(stdout, "store     : %s\n", filepath.Join(store.HomeDir(), "diffwalk.db"))
	if key == "" {
		fmt.Fprintln(stdout, "comments  : (scope unavailable)")
		return
	}
	comments, err := db.LoadCommentsChecked(key)
	if err != nil {
		fmt.Fprintf(stdout, "comments  : unavailable: %v\n", err)
		return
	}
	if len(comments) == 0 {
		fmt.Fprintln(stdout, "comments  : 0")
		return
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
	for _, fc := range perFile {
		fmt.Fprintf(stdout, "  %s  total %d · open %d · resolved %d · outdated %d\n",
			fc.path, fc.counts.Total(), fc.counts.Open, fc.counts.Resolved, fc.counts.Outdated)
	}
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
