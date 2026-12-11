//go:build !preview

package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	base := os.Getenv("DIFF_TUI_BASE")
	if base == "" {
		base = autoBase()
	}
	if len(os.Args) > 1 && !strings.HasPrefix(os.Args[1], "-") {
		base = os.Args[1]
	}

	m, err := newModel(base)
	if err != nil {
		fmt.Fprintln(os.Stderr, "diff-tui:", err)
		os.Exit(1)
	}

	if _, err := tea.NewProgram(m, tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "diff-tui:", err)
		os.Exit(1)
	}
}
