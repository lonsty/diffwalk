package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

// ---------- 颜色 ----------
//
// 自己拼 ANSI 而不用 lipgloss.Render：lipgloss 每次渲染都追加 \033[0m，
// 会把外层的背景色一起抹掉。这里只复位对应的那一位（39 前景 / 49 背景 /
// 22 亮度），嵌套时才能叠出「选中行背景 + 彩色文件名」。

const (
	cAccent = "51"  // 青色：标题、光标
	cDir    = "75"  // 蓝色：目录（eza 的约定）
	cGreen  = "114" // 新增
	cRed    = "203" // 删除
	cYellow = "214" // 修改
	cSeen   = "242" // 已看：整行压暗
	cNoisy  = "239" // 自动生成文件
	cGuide  = "237" // 树线
	cDim    = "245" // 次要信息
	cBody   = "252" // 正文
	cSelBg  = "235" // 选中行背景（比树线暗一档，压暗的已读文字仍可读）
)

func fg(c, s string) string  { return "\033[38;5;" + c + "m" + s + "\033[39m" }
func bgc(c, s string) string { return "\033[48;5;" + c + "m" + s + "\033[49m" }
func bold(s string) string   { return "\033[1m" + s + "\033[22m" }
func faint(s string) string  { return "\033[2m" + s + "\033[22m" }

// ---------- 图标（Nerd Font，词表取自 eza） ----------

const (
	iconDirOpen  = ""  // nf-fa-folder_open
	iconDirShut  = ""  // nf-fa-folder
	iconDefault  = ""  // nf-fa-file
	iconGo       = ""  // nf-seti-go
	iconMarkdown = ""  // nf-oct-markdown
	iconJSON     = ""  // nf-seti-json
	iconYAML     = ""  // nf-seti-yml
	iconShell    = ""  // nf-oct-terminal
	iconPython   = ""  // nf-seti-python
	iconJS       = ""  // nf-dev-javascript
	iconTS       = ""  // nf-seti-typescript
	iconTSX      = ""  // nf-dev-react
	iconCSS      = ""  // nf-dev-css3
	iconHTML     = ""  // nf-fa-html5
	iconSQL      = ""  // nf-fa-database
	iconTOML     = ""  // nf-seti-config
	iconLock     = ""  // nf-fa-lock
	iconDocker   = ""  // nf-seti-docker
	iconMake     = ""  // nf-seti-makefile
	iconGit      = "2" // nf-md-git
)

var iconByExt = map[string]string{
	".go": iconGo, ".md": iconMarkdown, ".json": iconJSON,
	".yaml": iconYAML, ".yml": iconYAML, ".sh": iconShell, ".bash": iconShell,
	".zsh": iconShell, ".py": iconPython, ".js": iconJS, ".mjs": iconJS,
	".ts": iconTS, ".tsx": iconTSX, ".jsx": iconTSX, ".css": iconCSS,
	".html": iconHTML, ".sql": iconSQL, ".toml": iconTOML, ".lock": iconLock,
}

var iconByName = map[string]string{
	"Dockerfile": iconDocker, "Makefile": iconMake, ".gitignore": iconGit,
	".gitattributes": iconGit, "go.mod": iconGo, "go.sum": iconGo,
}

// useIcons 终端字体没有 Nerd Font 时可关掉：DIFF_TUI_ICONS=0 diff-tui
var useIcons = os.Getenv("DIFF_TUI_ICONS") != "0"

func iconFor(path string) string {
	if !useIcons {
		return " "
	}
	name := filepath.Base(path)
	if ic, ok := iconByName[name]; ok {
		return ic
	}
	if ic, ok := iconByExt[strings.ToLower(filepath.Ext(name))]; ok {
		return ic
	}
	return iconDefault
}

// ---------- 宽度 ----------

// vw 可见宽度（剥 ANSI，CJK 按 2 计，Nerd Font 图标按 1 计）
func vw(s string) int { return ansi.StringWidth(s) }

// fill 右侧补空格到指定宽度
func fill(s string, width int) string {
	if w := vw(s); w < width {
		return s + strings.Repeat(" ", width-w)
	}
	return s
}

// clip 截断到指定宽度（保留 ANSI 状态）
func clip(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if vw(s) <= width {
		return s
	}
	return ansi.Truncate(s, width, "…")
}

// statusOf 返回状态字母：A 新增 / D 删除 / M 修改
func statusOf(f *FileEntry) byte {
	if f.IsNew {
		return 'A'
	}
	if f.IsDeleted {
		return 'D'
	}
	return 'M'
}

func statusColor(f *FileEntry) string {
	switch statusOf(f) {
	case 'A':
		return cGreen
	case 'D':
		return cRed
	}
	return cYellow
}
