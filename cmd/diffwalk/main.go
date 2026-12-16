// Command diffwalk reviews a change set file by file in the terminal.
package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
	"github.com/lonsty/diffwalk/internal/ui"
)

// version is set at build time with -ldflags "-X main.version=v1.2.3".
var version = "dev"

const usage = `diffwalk — review a change set file by file in the terminal

usage:
  diffwalk [options] [source-ref] [target-ref]

  With no argument the source ref is detected:
  origin/main, origin/master, origin/HEAD, the upstream branch,
  then a local main or master. The target is the working tree.

  Outside a git work tree diffwalk opens a repository picker that scans
  the current directory up to two group levels deep (group/subgroup/repo).

options:
  --compare MODE   two-dot (default): compare source and target directly,
                   like an IDE's branch compare
                   three-dot: compare from the merge-base to target, so
                   only target's own changes since the fork are listed
  -h, --help       this text
  -v, --version    version

keys:
  ?    keymap          s / t  choose source / target ref
  c    switch compare mode (two-dot / three-dot)
  ⏎    open diff       space  mark reviewed
  a    show low-attention files
  i    generate the default ignore config when missing
  n/J  next file        N/K    previous file
  f    whole file vs changed hunks
  esc  back to the repository list (when opened from it)
  q    quit

low-attention files (lock files, generated code, tests) follow the rules in
$XDG_CONFIG_HOME/diffwalk/ignore (~/.config/diffwalk/ignore), using
gitignore-style syntax; without that file the built-in defaults apply.

environment:
  DIFFWALK_BASE     initial source ref
  DIFFWALK_COMPARE  two-dot (default) or three-dot
  DIFFWALK_THEME    dark (default) or light
  DIFFWALK_ICONS    0 turns off Nerd Font icons

diagnostics:
  --debug-diff [--compare MODE] [source] [target]
                                   print the resolved refs and files, no TUI
                                   (outside a repo: list the repositories found)
`

func main() {
	debugArgs := make([]string, 0, len(os.Args))
	for _, a := range os.Args[1:] {
		switch a {
		case "-h", "--help":
			fmt.Print(usage)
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
			debugDiff(debugArgs)
			return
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
		var target string
		if len(positionals) > 1 {
			target = positionals[1]
		}
		sm, err := ui.New(repo, base, opts)
		if err != nil {
			fmt.Fprintln(os.Stderr, "diffwalk:", err)
			os.Exit(1)
		}
		if target != "" {
			sm.SetTarget(target)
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
	if _, err := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseAllMotion()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "diffwalk:", err)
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

// debugDiff is the diagnostic behind --debug-diff. Usage:
//
//	diffwalk --debug-diff [source] [target]
//
// It prints the resolved refs, the git arguments they turn into, and every
// file git reports. The goal is to answer "is the list empty, or is it failing
// to render" without a terminal.
func debugDiff(args []string) {
	repo, err := git.Discover()
	if err != nil {
		// Outside a git work tree, report what the repository picker would
		// scan so discovery can be checked without a terminal.
		dir, werr := os.Getwd()
		if werr != nil {
			fmt.Fprintln(os.Stderr, "diffwalk:", werr)
			os.Exit(1)
		}
		infos := git.DiscoverRepos(dir)
		fmt.Printf("repo root : (none — %s is not a git work tree)\n", dir)
		fmt.Printf("repos     : %d\n", len(infos))
		for _, info := range infos {
			st := git.StatusSummary(info.Path)
			branch := st.Branch
			if st.Empty {
				branch = "(no commits)"
			} else if st.Detached {
				branch = "@" + st.DetachedShort
			}
			fmt.Printf("  %s  %s\n", info.Rel, branch)
		}
		return
	}

	args, compare, perr := parseCompareFlag(args)
	if perr != nil {
		fmt.Println("diffwalk:", perr)
		os.Exit(1)
	}
	mode, merr := git.ParseCompareMode(compare)
	if merr != nil {
		fmt.Println("diffwalk:", merr)
		os.Exit(1)
	}
	source, target := "", ""
	if len(args) > 0 {
		source = args[0]
	} else {
		source = os.Getenv("DIFFWALK_BASE")
		if source == "" {
			source = repo.AutoBase()
		}
	}
	if len(args) > 1 {
		target = args[1]
	}

	srcRef := git.Ref{Branch: source}.Resolved(repo)
	dstRef := git.Ref{Branch: target}.Resolved(repo)

	fmt.Printf("repo root : %s\n", repo.Dir)
	fmt.Printf("compare   : %s\n", mode)
	if source != "" {
		if mb, err := repo.MergeBase(source, target); err == nil {
			fmt.Printf("merge-base: %s\n", mb)
		} else {
			fmt.Printf("merge-base: error: %v\n", err)
		}
	}
	fmt.Printf("source    : %s  (rev %q)\n", srcRef.Label(), srcRef.Rev())
	fmt.Printf("target    : %s  (rev %q)\n", dstRef.Label(), dstRef.Rev())
	if rng, err := repo.DiffRange(mode, source, target); err == nil {
		fmt.Printf("git diff  : %v\n", rng)
	} else {
		fmt.Printf("git diff  : error: %v\n", err)
	}

	ignorePath := diff.IgnoreConfigPath()
	rules, ierr := diff.LoadIgnoreRules(ignorePath)
	if ierr != nil {
		fmt.Printf("ignore    : error: %v\n", ierr)
	} else {
		fmt.Printf("ignore    : %s\n", ignorePath)
	}
	files, err := repo.ListChanged(mode, source, target, rules.Match)
	if err != nil {
		fmt.Printf("listChanged: error: %v\n", err)
		os.Exit(1)
	}
	hidden := 0
	for _, f := range files {
		if f.LowAttention {
			hidden++
		}
	}
	fmt.Printf("files     : %d (%d low-attention)\n", len(files), hidden)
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
		fmt.Printf("  %s %c %s%s +%d -%d\n", mark, status, f.Path, extra, f.Added, f.Deleted)
	}
}
