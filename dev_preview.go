//go:build preview

package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// Offline preview for tuning. Not part of the shipped binary:
//
//	go run -tags preview . <w> <h> <key>...
//
// Keys: enter/esc/tab/space/up/down/left/right/home/end/pgup/pgdown,
// ctrl+d/ctrl+u, shift+up/shift+down/shift+tab; anything else is literal.
// Set DT_RAW=1 to escape ANSI sequences for inspection.
func main() {
	args := os.Args[1:]
	w, h := 100, 30
	if len(args) >= 2 {
		fmt.Sscan(args[0], &w)
		fmt.Sscan(args[1], &h)
		args = args[2:]
	}
	loadRemotes()
	base := os.Getenv("DT_BASE")
	if base == "" {
		base = autoBase()
	}
	mm, err := newModel(base)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	model := tea.Model(mm)
	model, _ = model.Update(tea.WindowSizeMsg{Width: w, Height: h})
	for _, k := range args {
		var cmd tea.Cmd
		model, cmd = model.Update(keyMsg(k))
		// run commands synchronously so async diff loads show up
		for cmd != nil {
			msg := cmd()
			if msg == nil {
				break
			}
			model, cmd = model.Update(msg)
		}
	}
	out := model.View()
	if os.Getenv("DT_RAW") == "1" {
		fmt.Println(strings.ReplaceAll(out, "\033", "\\e"))
	} else {
		fmt.Println(out)
	}
}

func keyMsg(k string) tea.KeyMsg {
	special := map[string]tea.KeyType{
		"enter": tea.KeyEnter, "esc": tea.KeyEsc, "tab": tea.KeyTab,
		"space": tea.KeySpace, "up": tea.KeyUp, "down": tea.KeyDown,
		"left": tea.KeyLeft, "right": tea.KeyRight, "home": tea.KeyHome,
		"end": tea.KeyEnd, "pgup": tea.KeyPgUp, "pgdown": tea.KeyPgDown,
		"shift+up": tea.KeyShiftUp, "shift+down": tea.KeyShiftDown,
		"shift+tab": tea.KeyShiftTab,
	}
	if t, ok := special[k]; ok {
		return tea.KeyMsg{Type: t}
	}
	if strings.HasPrefix(k, "ctrl+") && len(k) == 6 {
		return tea.KeyMsg{Type: tea.KeyType(k[5] - 0x60)}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
}
