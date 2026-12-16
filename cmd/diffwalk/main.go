// Command diffwalk reviews a change set file by file in the terminal.
package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/git"
	"github.com/lonsty/diffwalk/internal/ui"
)

// version is set at build time with -ldflags "-X main.version=v1.2.3".
var version = "dev"

const usage = `diffwalk — review a change set file by file in the terminal

usage:
  diffwalk [source-ref]

  With no argument the source ref is detected:
  origin/main, origin/master, origin/HEAD, the upstream branch,
  then a local main or master. The target is the working tree.

  Outside a git work tree diffwalk opens a repository picker that scans
  the current directory up to two group levels deep (group/subgroup/repo).

keys:
  ?    keymap          s / t  choose source / target ref
  ⏎    open diff       space  mark reviewed
  n/J  next file        N/K    previous file
  f    whole file vs changed hunks
  esc  back to the repository list (when opened from it)
  q    quit

environment:
  DIFFWALK_BASE    initial source ref
  DIFFWALK_THEME   dark (default) or light
  DIFFWALK_ICONS   0 turns off Nerd Font icons

diagnostics:
  --debug-diff [source] [target]   print the resolved refs and files, no TUI
                                   (outside a repo: list the repositories found)
`

func main() {
	for _, a := range os.Args[1:] {
		switch a {
		case "-h", "--help":
			fmt.Print(usage)
			return
		case "-v", "--version":
			fmt.Println("diffwalk " + version)
			return
		case "--debug-diff":
			debugDiff(os.Args[2:])
			return
		}
	}

	opts := ui.OptionsFromEnv()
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
		if len(os.Args) > 1 && !strings.HasPrefix(os.Args[1], "-") {
			base = os.Args[1]
		}
		sm, err := ui.New(repo, base, opts)
		if err != nil {
			fmt.Fprintln(os.Stderr, "diffwalk:", err)
			os.Exit(1)
		}
		m = sm
	}

	// WithMouseCellMotion: clicks and wheel. Cell motion (not all motion)
	// keeps plain hover from generating events.
	if _, err := tea.NewProgram(m, tea.WithAltScreen(), tea.WithMouseCellMotion()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "diffwalk:", err)
		os.Exit(1)
	}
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
	if source != "" {
		if mb, err := repo.MergeBase(source, target); err == nil {
			fmt.Printf("merge-base: %s\n", mb)
		} else {
			fmt.Printf("merge-base: error: %v\n", err)
		}
	}
	fmt.Printf("source    : %s  (rev %q)\n", srcRef.Label(), srcRef.Rev())
	fmt.Printf("target    : %s  (rev %q)\n", dstRef.Label(), dstRef.Rev())
	if rng, err := repo.DiffRange(source, target); err == nil {
		fmt.Printf("git diff  : %v\n", rng)
	} else {
		fmt.Printf("git diff  : error: %v\n", err)
	}

	files, err := repo.ListChanged(source, target)
	if err != nil {
		fmt.Printf("listChanged: error: %v\n", err)
		os.Exit(1)
	}
	hidden := 0
	for _, f := range files {
		if f.IsNoisy {
			hidden++
		}
	}
	fmt.Printf("files     : %d (%d hidden as generated)\n", len(files), hidden)
	for _, f := range files {
		mark := " "
		if f.IsNoisy {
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
