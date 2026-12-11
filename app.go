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
