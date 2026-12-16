//go:build preview

package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/git"
	"github.com/lonsty/diffwalk/internal/ui"
)

// Offline preview for tuning and screenshots. Not part of the shipped binary:
//
//	go run -tags preview . <w> <h> <key>...
//
// Keys: enter/esc/tab/space/backspace/up/down/left/right/home/end/pgup/pgdown,
// ctrl+a..z, shift+up/shift+down/shift+tab, shift+enter, alt+enter; anything else is literal.
// Mouse: click:X,Y / dclick:X,Y / hover:X,Y / wheelup:Y / wheeldown:Y, where X and Y are
// 1-based screen cells.
//
//	DW_RAW=1     escape ANSI sequences instead of printing them
//	DW_BASE=ref  source ref to preview (default: auto-detected)
//
// Outside a git work tree it opens the repository picker, like the real binary.
func main() {
	args := os.Args[1:]
	w, h := 100, 30
	if len(args) >= 2 {
		fmt.Sscan(args[0], &w)
		fmt.Sscan(args[1], &h)
		args = args[2:]
	}
	repo, derr := git.Discover()
	var mm tea.Model
	if derr != nil {
		dir, _ := os.Getwd()
		mm = ui.NewRepoPicker(dir, ui.OptionsFromEnv())
	} else {
		if !repo.HasCommits() {
			fmt.Println("this repository has no commits yet")
			os.Exit(1)
		}
		base := os.Getenv("DW_BASE")
		if base == "" {
			base = repo.AutoBase()
		}
		sm, err := ui.New(repo, base, ui.OptionsFromEnv())
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		mm = sm
	}
	model := tea.Model(mm)
	model, _ = model.Update(tea.WindowSizeMsg{Width: w, Height: h})
	// Run Init commands synchronously so an initial async scan or load lands
	// before any key is applied.
	for cmd := model.Init(); cmd != nil; {
		msg := cmd()
		if msg == nil {
			break
		}
		model, cmd = model.Update(msg)
	}
	for _, k := range args {
		var cmd tea.Cmd
		if strings.HasPrefix(k, "wheelup:") || strings.HasPrefix(k, "wheeldown:") ||
			strings.HasPrefix(k, "click:") || strings.HasPrefix(k, "dclick:") ||
			strings.HasPrefix(k, "hover:") {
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

// parseMouse lets the preview drive clicks and hover: "click:X,Y" (1-based
// screen cell), "dclick:X,Y" for a second click on the same spot, "hover:X,Y"
// for a movement event, "wheelup:Y".
func parseMouse(s string) tea.MouseMsg {
	verb, rest, _ := strings.Cut(s, ":")
	if strings.HasPrefix(verb, "wheel") {
		y, _ := strconv.Atoi(rest)
		btn := tea.MouseButtonWheelUp
		if verb == "wheeldown" {
			btn = tea.MouseButtonWheelDown
		}
		return tea.MouseMsg{Action: tea.MouseActionPress, Button: btn, X: 0, Y: y - 1}
	}
	x, y, _ := strings.Cut(rest, ",")
	xi, _ := strconv.Atoi(x)
	yi, _ := strconv.Atoi(y)
	if verb == "hover" {
		return tea.MouseMsg{Action: tea.MouseActionMotion, Button: tea.MouseButtonNone, X: xi - 1, Y: yi - 1}
	}
	btn := tea.MouseButtonLeft
	if verb == "dclick" {
		previewDouble = true
	}
	// Docs specify 1-based screen cells; bubbletea MouseMsg is 0-based.
	return tea.MouseMsg{Action: tea.MouseActionPress, Button: btn, X: xi - 1, Y: yi - 1}
}

func keyMsg(k string) tea.KeyMsg {
	if k == "alt+enter" {
		return tea.KeyMsg{Type: tea.KeyEnter, Alt: true}
	}
	if k == "shift+enter" {
		return tea.KeyMsg{Type: tea.KeyEnter, Alt: true}
	}
	special := map[string]tea.KeyType{
		"enter": tea.KeyEnter, "esc": tea.KeyEsc, "tab": tea.KeyTab,
		"space": tea.KeySpace, "backspace": tea.KeyBackspace,
		"up": tea.KeyUp, "down": tea.KeyDown,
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
