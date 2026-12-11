//go:build preview

package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// Offline preview for tuning and screenshots. Not part of the shipped binary:
//
//	go run -tags preview . <w> <h> <key>...
//
// Keys: enter/esc/tab/space/up/down/left/right/home/end/pgup/pgdown,
// ctrl+d/ctrl+u, shift+up/shift+down/shift+tab; anything else is literal.
// Mouse: click:X,Y / dclick:X,Y / wheelup:Y / wheeldown:Y, where X and Y are
// 1-based screen cells.
//
//	DW_RAW=1     escape ANSI sequences instead of printing them
//	DW_BASE=ref  source ref to preview (default: auto-detected)
//
// It also refuses to run outside a work tree, like the real binary.
func main() {
	if rootDir() == "" {
		fmt.Println("not inside a git work tree")
		os.Exit(1)
	}
	if _, err := gitOut("rev-parse", "--verify", "--quiet", "HEAD"); err != nil {
		fmt.Println("this repository has no commits yet")
		os.Exit(1)
	}
	args := os.Args[1:]
	w, h := 100, 30
	if len(args) >= 2 {
		fmt.Sscan(args[0], &w)
		fmt.Sscan(args[1], &h)
		args = args[2:]
	}
	loadRemotes()
	base := os.Getenv("DW_BASE")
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
		if strings.HasPrefix(k, "wheelup:") || strings.HasPrefix(k, "wheeldown:") ||
			strings.HasPrefix(k, "click:") || strings.HasPrefix(k, "dclick:") {
			model, cmd = model.Update(parseMouse(k))
			if previewDouble {
				previewDouble = false
				model, cmd = model.Update(parseMouse(k))
			}
		} else {
			model, cmd = model.Update(keyMsg(k))
		}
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
	if os.Getenv("DW_RAW") == "1" {
		fmt.Println(strings.ReplaceAll(out, "\033", "\\e"))
	} else {
		fmt.Println(out)
	}
}

var previewDouble bool

// parseMouse lets the preview drive clicks: "click:X,Y" (1-based screen cell),
// "dclick:X,Y" for a second click on the same spot, "wheelup:Y".
func parseMouse(s string) tea.MouseMsg {
	verb, rest, _ := strings.Cut(s, ":")
	if strings.HasPrefix(verb, "wheel") {
		y, _ := strconv.Atoi(rest)
		btn := tea.MouseButtonWheelUp
		if verb == "wheeldown" {
			btn = tea.MouseButtonWheelDown
		}
		return tea.MouseMsg{Action: tea.MouseActionPress, Button: btn, X: 1, Y: y}
	}
	x, y, _ := strings.Cut(rest, ",")
	xi, _ := strconv.Atoi(x)
	yi, _ := strconv.Atoi(y)
	btn := tea.MouseButtonLeft
	if verb == "dclick" {
		// bubbletea has no double-click; the app infers it from timing, so
		// two presses in a row are what the preview has to emit.
		previewDouble = true
	}
	return tea.MouseMsg{Action: tea.MouseActionPress, Button: btn, X: xi, Y: yi}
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
