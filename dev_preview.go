//go:build preview

package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// 开发用离屏预览，不进正式二进制：
//
//	go run -tags preview . <w> <h> <key>...
//
// key 支持 enter/esc/tab/space/up/down/left/right/home/end/pgup/pgdown/
// ctrl+d/ctrl+u、shift+up/shift+down/shift+tab，其余按字面 rune。
// DT_RAW=1 时把 ESC 打成 \e，便于检查颜色序列。
func main() {
	args := os.Args[1:]
	w, h := 100, 30
	if len(args) >= 2 {
		fmt.Sscan(args[0], &w)
		fmt.Sscan(args[1], &h)
		args = args[2:]
	}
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
		model, _ = model.Update(keyMsg(k))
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
