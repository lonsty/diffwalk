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
	cAccent   = "51"  // 青色：标题、光标
	cDir      = "75"  // 蓝色：目录（eza 的约定）
	cGreen    = "114" // 新增
	cRed      = "203" // 删除
	cYellow   = "214" // 修改
	cReviewed = "242" // 已看：整行压暗
	cNoisy    = "239" // 自动生成文件
	cGuide    = "237" // 树线
	cDim      = "245" // 次要信息
	cBody     = "252" // 正文
	cSelBg    = "235" // 选中行背景
	cDimBg    = "234" // 非焦点栏的选中行背景（比树线暗一档，压暗的已读文字仍可读）
)

func fg(c, s string) string     { return "\033[38;5;" + c + "m" + s + "\033[39m" }
func bgc(c, s string) string    { return "\033[48;5;" + c + "m" + s + "\033[49m" }
func bold(s string) string      { return "\033[1m" + s + "\033[22m" }
func faint(s string) string     { return "\033[2m" + s + "\033[22m" }
func underline(s string) string { return "\033[4m" + s + "\033[24m" }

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
	iconBranch   = ""  // nf-fa-code_fork
	iconCommit   = ""  // nf-oct-git_commit
	iconTree     = ""  // nf-fa-tree
	iconPlus     = ""  // nf-fa-plus
	iconPencil   = ""  // nf-fa-pencil
	iconTrash    = ""  // nf-fa-trash
	iconDot      = ""  // nf-fa-circle
	iconCheck    = ""  // nf-fa-check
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

// widthOf is the hot-path width measure used by lineBuilder.
//
// ansi.StringWidth runs a full grapheme-cluster (uniseg) pass over the
// input, which is the bulk of render time. Here the inputs are short
// fragments we generate ourselves: ASCII text, our own SGR escapes, and
// Nerd Font PUA glyphs (all width 1). That makes a single pass enough.
func widthOf(s string) int {
	n := 0
	inEsc := false
	for _, r := range s {
		if inEsc {
			if r == 'm' {
				inEsc = false
			}
			continue
		}
		switch {
		case r == 0x1b:
			inEsc = true
		case r < 0x20:
			// control char, no width
		case r < 0x7f:
			n++
		case r >= 0xE000 && r <= 0xF8FF:
			n++ // private use area: Nerd Font icons render single width
		case isWide(r):
			n += 2
		default:
			n++
		}
	}
	return n
}

// isWide reports East Asian Wide/Fullwidth for the ranges we may print.
func isWide(r rune) bool {
	switch {
	case r >= 0x1100 && r <= 0x115F, // Hangul Jamo
		r >= 0x2E80 && r <= 0x303E, // CJK radicals, punctuation
		r >= 0x3041 && r <= 0x33FF, // Hiragana..CJK compatibility
		r >= 0x3400 && r <= 0x4DBF, // CJK ext A
		r >= 0x4E00 && r <= 0x9FFF, // CJK unified
		r >= 0xA000 && r <= 0xA4CF, // Yi
		r >= 0xAC00 && r <= 0xD7A3, // Hangul syllables
		r >= 0xF900 && r <= 0xFAFF, // CJK compatibility ideographs
		r >= 0xFE30 && r <= 0xFE6F, // CJK compatibility forms
		r >= 0xFF00 && r <= 0xFF60, // Fullwidth forms
		r >= 0xFFE0 && r <= 0xFFE6,
		r >= 0x1F300 && r <= 0x1F64F, // emoji
		r >= 0x1F900 && r <= 0x1F9FF,
		r >= 0x20000 && r <= 0x3FFFD: // CJK ext B+
		return true
	}
	return false
}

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

// lineBuilder accumulates a row while tracking its display width.
//
// Calling ansi.StringWidth on the whole accumulated string repeated for
// every right-aligned column is what made fast cursor movement laggy:
// it re-parses all the ANSI written so far on each call. Width is
// additive, so measure only the segment being appended.
type lineBuilder struct {
	sb strings.Builder
	w  int
}

func (l *lineBuilder) add(s string) {
	l.sb.WriteString(s)
	l.w += widthOf(s)
}

func (l *lineBuilder) String() string { return l.sb.String() }
func (l *lineBuilder) Width() int     { return l.w }

// padTo emits spaces so the line's visible width becomes target.
// Does nothing when the line is already at or past target.
func (l *lineBuilder) padTo(target int) {
	if d := target - l.w; d > 0 {
		l.sb.WriteString(strings.Repeat(" ", d))
		l.w += d
	}
}

// rightAlign places suffix flush against limit, jumping there if the gap
// is wide. Returns whether the suffix was written.
func (l *lineBuilder) rightAlign(suffix string, limit int) bool {
	sw := widthOf(suffix)
	pad := limit - l.w - sw
	if pad < 0 {
		return false
	}
	l.padTo(l.w + pad)
	l.add(suffix)
	return true
}

// statusGlyph returns the icon for a change status, falling back to letters.
func statusGlyph(st byte) string {
	if !useIcons {
		return string(st)
	}
	switch st {
	case 'A':
		return iconPlus
	case 'D':
		return iconTrash
	}
	return iconPencil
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
