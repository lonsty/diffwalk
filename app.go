//go:build !preview

package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// version is set at build time with -ldflags "-X main.version=v1.2.3".
var version = "dev"

const usage = `diffwalk — review a change set file by file in the terminal

usage:
  diffwalk [source-ref]

  With no argument the source ref is detected:
  origin/main, origin/master, origin/HEAD, the upstream branch,
  then a local main or master. The target is the working tree.

keys:
  ?    keymap          s / t  choose source / target ref
  ⏎    open diff       space  mark reviewed
  n/J  next file        N/K    previous file
  f    whole file vs changed hunks
  q    quit

environment:
  DIFFWALK_BASE    initial source ref
  DIFFWALK_THEME   dark (default) or light
  DIFFWALK_ICONS   0 turns off Nerd Font icons

diagnostics:
  --debug-diff [source] [target]   print the resolved refs and files, no TUI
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
			// Prints what the change list resolves to, without a terminal, so
			// an environment difference can be told apart from a UI problem.
			debugDiff(os.Args[2:])
			return
		}
	}

	if rootDir() == "" {
		fmt.Fprintln(os.Stderr, "diffwalk: not inside a git work tree")
		os.Exit(1)
	}
	if _, err := gitOut("rev-parse", "--verify", "--quiet", "HEAD"); err != nil {
		fmt.Fprintln(os.Stderr, "diffwalk: this repository has no commits yet")
		os.Exit(1)
	}

	loadRemotes()
	base := os.Getenv("DIFFWALK_BASE")
	if base == "" {
		base = autoBase()
	}
	if len(os.Args) > 1 && !strings.HasPrefix(os.Args[1], "-") {
		base = os.Args[1]
	}

	m, err := newModel(base)
	if err != nil {
		fmt.Fprintln(os.Stderr, "diffwalk:", err)
		os.Exit(1)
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
	if rootDir() == "" {
		fmt.Fprintln(os.Stderr, "not inside a git work tree")
		os.Exit(1)
	}
	loadRemotes()

	source, target := "", ""
	if len(args) > 0 {
		source = args[0]
	} else {
		source = os.Getenv("DIFFWALK_BASE")
		if source == "" {
			source = autoBase()
		}
	}
	if len(args) > 1 {
		target = args[1]
	}

	srcRef := Ref{Branch: source}
	if target != "" {
		// A command-line target is a ref, so it carries a branch name.
	}
	srcRef = srcRef.resolved()
	dstRef := Ref{Branch: target}
	dstRef = dstRef.resolved()

	fmt.Printf("repo root : %s\n", rootDir())
	if source != "" {
		if mb, err := mergeBase(source, target); err == nil {
			fmt.Printf("merge-base: %s\n", mb)
		} else {
			fmt.Printf("merge-base: error: %v\n", err)
		}
	}
	fmt.Printf("source    : %s  (rev %q)\n", srcRef.Label(), srcRef.rev())
	fmt.Printf("target    : %s  (rev %q)\n", dstRef.Label(), dstRef.rev())
	if rng, err := diffRange(source, target); err == nil {
		fmt.Printf("git diff  : %v\n", rng)
	} else {
		fmt.Printf("git diff  : error: %v\n", err)
	}

	files, err := listChanged(source, target)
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
		fmt.Printf("  %s %c %s +%d -%d\n", mark, statusOf(&f), f.Path, f.Added, f.Deleted)
	}
}
