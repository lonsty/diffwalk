package ui

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/lonsty/diffwalk/internal/config"
	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
)

// ---------- theme ----------
//
// Colours live in one place so a different theme is a different value, not an
// edit scattered across every render function. Values are ANSI 256-colour
// indices or true-colour "#rrggbb" strings; DIFFWALK_THEME selects light or
// dark.

type Theme struct {
	Name string

	Accent string // titles, focus, links
	Dir    string // directory names
	Body   string // primary text
	Dim    string // secondary text
	Faint  string // tertiary / structural
	Rule   string // horizontal separators
	Guide  string // tree lines

	Added     string
	Deleted   string
	Modified  string
	Untracked string // untracked files (working tree only, shown as ?)

	Reviewed     string // dimmed rows that are done
	LowAttention string // low-attention files

	CommentBg       string // inline comment card / editor background (true colour)
	CommentFg       string // inline comment card / editor text
	CommentBorder   string // comment card / editor border (delta's comment-decoration-style box colour)
	CommentMeta     string // comment author / line label
	CommentFold     string // folded comment marker
	CommentLine     string // background of a code line whose comment is folded
	CommentHoverBg  string // hovered comment card background
	CommentCursorBg string // block cursor background inside the comment editor
	CommentCursorFg string // text colour on the editor's block cursor

	SelBg         string // selected row background (deeper)
	HoverBg       string // hovered row/chip background (lighter)
	Chip          string // ref chip name colour
	Hash          string // commit hashes
	Search        string // search match background
	SearchCurrent string // current match background

	// Repo picker status colours (p10k/starship-style summary).
	RepoAhead    string // commits ahead of upstream
	RepoBehind   string // commits behind upstream
	RepoEmpty    string // repository with no commits yet
	RepoDetached string // detached HEAD marker
}

var themes = map[string]Theme{
	"dark": {
		Name:            "dark",
		Accent:          "51",
		Dir:             "75",
		Body:            "252",
		Dim:             "245",
		Faint:           "240",
		Rule:            "237",
		Guide:           "237",
		Added:           "114",
		Deleted:         "203",
		Modified:        "214",
		Untracked:       "183",
		Reviewed:        "242",
		LowAttention:    "239",
		CommentBg:       "#161b22",
		CommentFg:       "#e6edf3",
		CommentBorder:   "#388bfd",
		CommentMeta:     "#79c0ff",
		CommentFold:     "#8b949e",
		CommentLine:     "60",
		CommentHoverBg:  "#21262d",
		CommentCursorBg: "#1f6feb",
		CommentCursorFg: "#ffffff",
		SelBg:           "235",
		HoverBg:         "236",
		Chip:            "51",
		Hash:            "214",
		Search:          "58",
		SearchCurrent:   "94",
		RepoAhead:       "75",
		RepoBehind:      "203",
		RepoEmpty:       "245",
		RepoDetached:    "141",
	},
	"light": {
		Name:            "light",
		Accent:          "25",
		Dir:             "31",
		Body:            "236",
		Dim:             "244",
		Faint:           "250",
		Rule:            "252",
		Guide:           "250",
		Added:           "28",
		Deleted:         "160",
		Modified:        "130",
		Untracked:       "92",
		Reviewed:        "245",
		LowAttention:    "248",
		CommentBg:       "#f6f8fa",
		CommentFg:       "#1f2328",
		CommentBorder:   "#0550ae",
		CommentMeta:     "#0969da",
		CommentFold:     "#6e7781",
		CommentLine:     "153",
		CommentHoverBg:  "#eaeef2",
		CommentCursorBg: "#0969da",
		CommentCursorFg: "#ffffff",
		SelBg:           "254",
		HoverBg:         "253",
		Chip:            "25",
		Hash:            "130",
		Search:          "229",
		SearchCurrent:   "222",
		RepoAhead:       "31",
		RepoBehind:      "160",
		RepoEmpty:       "244",
		RepoDetached:    "91",
	},
}

// Options configures the renderer explicitly instead of through package globals.
type Options struct {
	Theme   Theme
	Icons   bool
	Compare git.CompareMode
	Layout  diffLayout
	// IgnoreWhitespace starts the diff page with whitespace-only changes
	// hidden (git -w) when set (DIFFWALK_WHITESPACE or the config file).
	IgnoreWhitespace bool
	// Base is the initial base ref from DIFFWALK_BASE or the config file
	// (empty means auto-detect in the caller).
	Base string
	// ConfigErr is the configuration file load error, shown on the tree page
	// status bar; the remaining options fall back to defaults.
	ConfigErr string
	// NoColor disables colour output (NO_COLOR set): the theme carries no
	// colours and the diff renderer's ANSI output is stripped.
	NoColor bool
}

// monoTheme is the colourless theme used when NO_COLOR is set. Every colour
// field is empty so fg/bgc emit plain text.
var monoTheme = Theme{Name: "mono"}

// DefaultOptions returns the dark theme with Nerd Font icons enabled and the
// two-dot compare mode (the two ends compared directly).
func DefaultOptions() Options {
	return Options{Theme: themes["dark"], Icons: true, Compare: git.CompareTwoDot}
}

// terminalIsDark probes the terminal's default background. termenv queries
// OSC 11 once (bubbletea's package init already warms this cache before the
// program owns the terminal), then falls back to COLORFGBG and finally to a
// dark background. It is a variable so tests can substitute the probe.
var terminalIsDark = func() bool { return termenv.HasDarkBackground() }

// themeForValue resolves a DIFFWALK_THEME value to a theme. Empty and "auto"
// pick dark or light from the terminal background; "dark" and "light" are
// explicit; anything unknown falls back to dark.
func themeForValue(v string) Theme {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "light":
		return themes["light"]
	case "dark":
		return themes["dark"]
	case "", "auto":
		if terminalIsDark() {
			return themes["dark"]
		}
		return themes["light"]
	}
	return themes["dark"]
}

// OptionsFromEnv reads NO_COLOR, DIFFWALK_THEME, DIFFWALK_ICONS,
// DIFFWALK_COMPARE, DIFFWALK_LAYOUT and DIFFWALK_WHITESPACE. NO_COLOR takes precedence over DIFFWALK_THEME and selects
// the colourless theme.
func OptionsFromEnv() Options {
	opts := DefaultOptions()
	cfg, cfgErr := config.Load()
	if cfgErr != nil {
		opts.ConfigErr = cfgErr.Error()
		cfg = config.Config{}
	}
	if os.Getenv("NO_COLOR") != "" {
		opts.NoColor = true
		opts.Theme = monoTheme
	} else {
		opts.Theme = themeForValue(envOr("DIFFWALK_THEME", cfg.Theme))
	}
	// icons: a non-empty DIFFWALK_ICONS wins over the config file, where "0"
	// turns icons off (the historical env rule) and the config key also
	// accepts the boolean words.
	if v := os.Getenv("DIFFWALK_ICONS"); v != "" {
		if v == "0" {
			opts.Icons = false
		}
	} else if cfg.Icons != "" && !config.BoolWord(cfg.Icons) {
		opts.Icons = false
	}
	if mode, err := git.ParseCompareMode(envOr("DIFFWALK_COMPARE", cfg.Compare)); err == nil {
		opts.Compare = mode
	}
	if layout, ok := parseDiffLayout(envOr("DIFFWALK_LAYOUT", cfg.Layout)); ok {
		opts.Layout = layout
	}
	opts.Base = envOr("DIFFWALK_BASE", cfg.Base)
	// The config-file fallback only applies to whitespace values the config
	// parser accepts (ignore/1/true/false/0); a DIFFWALK_WHITESPACE value
	// outside that set (for example "off") is still treated as off rather
	// than falling back to the file.
	if v := os.Getenv("DIFFWALK_WHITESPACE"); v != "" {
		opts.IgnoreWhitespace = config.BoolWord(v)
	} else {
		opts.IgnoreWhitespace = config.BoolWord(cfg.Whitespace)
	}
	return opts
}

// envOr returns the environment variable when set to a non-empty value,
// otherwise the configuration file value.
func envOr(envName, cfgValue string) string {
	if v := os.Getenv(envName); v != "" {
		return v
	}
	return cfgValue
}

// IgnoreWhitespaceFromEnv reports whether DIFFWALK_WHITESPACE (or, when unset,
// the whitespace key of the config file) enables the whitespace-ignoring
// view: "ignore", "1" or "true" (case-insensitive, surrounding whitespace
// trimmed). It returns false on a config load error; CLI callers that need to
// report config errors load the config explicitly.
func IgnoreWhitespaceFromEnv() bool {
	if v := os.Getenv("DIFFWALK_WHITESPACE"); v != "" {
		return config.BoolWord(v)
	}
	cfg, err := config.Load()
	if err != nil {
		return false
	}
	return config.BoolWord(cfg.Whitespace)
}

// parseHexColor splits a "#rrggbb" colour into its channel values.
func parseHexColor(c string) (r, g, b int, ok bool) {
	if len(c) != 7 || c[0] != '#' {
		return 0, 0, 0, false
	}
	v, err := strconv.ParseUint(c[1:], 16, 32)
	if err != nil {
		return 0, 0, 0, false
	}
	return int(v>>16) & 0xff, int(v>>8) & 0xff, int(v) & 0xff, true
}

// sgrFgOpen returns the SGR foreground sequence for a 256-colour index or a
// "#rrggbb" true-colour value, or "" when c is neither. Built-in theme
// colours come from the init-filled read-only cache; any other colour is
// parsed directly so the cache never grows at runtime.
func sgrFgOpen(c string) string {
	if open, ok := sgrFgOpenCache[c]; ok {
		return open
	}
	return sgrFgOpenRaw(c)
}

// sgrFgOpenRaw computes the SGR foreground sequence for c without caching.
func sgrFgOpenRaw(c string) string {
	if r, g, b, ok := parseHexColor(c); ok {
		return "\033[38;2;" + strconv.Itoa(r) + ";" + strconv.Itoa(g) + ";" + strconv.Itoa(b) + "m"
	}
	if !isDecimalColor(c) {
		return ""
	}
	return "\033[38;5;" + c + "m"
}

// isDecimalColor reports whether c is a non-empty run of ASCII digits, the
// 256-colour index form.
func isDecimalColor(c string) bool {
	if c == "" {
		return false
	}
	for _, r := range c {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// sgrBgOpenSeq returns the SGR background sequence for a 256-colour index or
// a "#rrggbb" true-colour value, or "" when c is neither. Built-in theme
// colours come from the init-filled read-only cache; any other colour is
// parsed directly so the cache never grows at runtime. (sgrBgOpen in
// render.go returns the same sequence; keeping the colour parsing here lets
// the theme helpers stay independent of row highlighting.)
func sgrBgOpenSeq(c string) string {
	if open, ok := sgrBgOpenCache[c]; ok {
		return open
	}
	return sgrBgOpenRaw(c)
}

// sgrFgOpenCache and sgrBgOpenCache hold the SGR prefixes for every colour of
// the built-in themes, filled once at init so per-frame fg()/bgc() calls never
// re-parse the same fixed colour strings. Lookups are read-only; colours not
// in the cache (custom values) are formatted directly.
var sgrFgOpenCache, sgrBgOpenCache = buildSGRCaches()

func buildSGRCaches() (fgC, bgC map[string]string) {
	fgC = map[string]string{}
	bgC = map[string]string{}
	add := func(c string) {
		if _, ok := fgC[c]; ok {
			return
		}
		fgC[c] = sgrFgOpenRaw(c)
		bgC[c] = sgrBgOpenRaw(c)
	}
	for _, th := range themes {
		for _, c := range themeColors(th) {
			add(c)
		}
	}
	for _, c := range themeColors(monoTheme) {
		add(c)
	}
	return fgC, bgC
}

// sgrBgOpenRaw computes the SGR background sequence for c without caching.
func sgrBgOpenRaw(c string) string {
	if r, g, b, ok := parseHexColor(c); ok {
		return "\033[48;2;" + strconv.Itoa(r) + ";" + strconv.Itoa(g) + ";" + strconv.Itoa(b) + "m"
	}
	if !isDecimalColor(c) {
		return ""
	}
	return "\033[48;5;" + c + "m"
}

// themeColors lists every colour field a theme can pass to fg/bgc.
func themeColors(th Theme) []string {
	return []string{
		th.Accent, th.Dir, th.Body, th.Dim, th.Faint, th.Rule, th.Guide,
		th.Added, th.Deleted, th.Modified, th.Untracked,
		th.Reviewed, th.LowAttention,
		th.CommentBg, th.CommentFg, th.CommentBorder, th.CommentMeta,
		th.CommentFold, th.CommentLine, th.CommentHoverBg,
		th.CommentCursorBg, th.CommentCursorFg,
		th.SelBg, th.HoverBg, th.Chip, th.Hash, th.Search, th.SearchCurrent,
		th.RepoAhead, th.RepoBehind, th.RepoEmpty, th.RepoDetached,
	}
}

// coloredSmall is fg for short strings (digits): it writes the cached
// foreground prefix, s and the reset into a stack buffer, producing the same
// bytes as fg(c, s) without a temporary concatenation.
func coloredSmall(c, s string) string {
	var buf [32]byte
	out := buf[:0]
	if open := sgrFgOpen(c); open != "" {
		out = append(out, open...)
		out = append(out, s...)
		out = append(out, "\033[39m"...)
		return string(out)
	}
	if len(s) > 32 {
		return s
	}
	out = append(out, s...)
	return string(out)
}

func fg(c, s string) string {
	open := sgrFgOpen(c)
	if open == "" {
		return s
	}
	return open + s + "\033[39m"
}

func bgc(c, s string) string {
	open := sgrBgOpenSeq(c)
	if open == "" {
		return s
	}
	return open + s + "\033[49m"
}

const (
	sgrBold    = "\033[1m"
	sgrUnbold  = "\033[22m"
	sgrFaint   = "\033[2m"
	sgrUnfaint = "\033[22m"
)

func bold(s string) string      { return sgrBold + s + sgrUnbold }
func faint(s string) string     { return sgrFaint + s + sgrUnfaint }
func underline(s string) string { return "\033[4m" + s + "\033[24m" }
func italic(s string) string    { return "\033[3m" + s + "\033[23m" }

// ---------- icons ----------

// Only file-type icons are used: they carry the one piece of information text
// does not (what the file is). Status, branches and commits are shown as
// letters and words, which read more directly than a glyph.
const (
	iconDirOpen = "" // nf-fa-folder_open
	iconDirShut = "" // nf-fa-folder
	iconDefault = "" // nf-fa-file
	iconRepo    = "" // nf-cod-repo
	iconComment = "󰆉" // nf-md-comment_text_outline; status-zone comment count
	// iconWorktree marks a head chip that compares the working tree: the
	// nf-md-folder_open glyph, or the plain "wt" text when icons are off.
	iconWorktree = "󰉋" // nf-md-folder_open
)

// commentIcon returns the glyph prefixing a file's comment count: the Nerd
// Font md-comment_text_outline glyph when icons are on, a plain diamond
// otherwise (so DIFFWALK_ICONS=0 emits no PUA codepoint). It is always
// rendered with a space before the count, like every other icon in the tree.
func commentIcon(useIcons bool) string {
	if useIcons {
		return iconComment
	}
	return "◆"
}

// wtGlyph returns the working-tree suffix: the Nerd Font folder-open glyph
// when icons are on, plain "wt" otherwise.
func wtGlyph(useIcons bool) string {
	if useIcons {
		return iconWorktree
	}
	return "wt"
}

var iconByExt = map[string]string{
	".go": "", ".md": "", ".json": "",
	".yaml": "", ".yml": "", ".sh": "", ".bash": "",
	".zsh": "", ".py": "", ".js": "", ".mjs": "",
	".ts": "", ".tsx": "", ".jsx": "", ".css": "",
	".html": "", ".sql": "", ".toml": "", ".lock": "",
}

var iconByName = map[string]string{
	"Dockerfile": "", "Makefile": "", ".gitignore": "",
	".gitattributes": "", "go.mod": "", "go.sum": "",
}

// repoIcon is the leaf icon of a repository in the repository picker. It is
// deliberately not iconFor(path): a repository is a repository, whatever its
// directory name looks like.
func repoIcon(useIcons bool) string {
	if !useIcons {
		return " "
	}
	return iconRepo
}

// iconForFile returns the file icon for a tree row, reusing the per-path cache
// built on reload/rebuild and falling back to a direct lookup for models built
// without one.
func (m model) iconForFile(path string) string {
	if !m.opts.Icons {
		return " "
	}
	if ic, ok := m.iconCache[path]; ok {
		return ic
	}
	return iconFor(path, true)
}

func iconFor(path string, useIcons bool) string {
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

// ---------- width ----------

// vw measures the display width of a rendered string. Strings made only of
// runes whose width widthOf computes exactly (printable ASCII, this project's
// SGR escapes, common punctuation/box/arrow/block/check glyphs, Nerd Font
// private-use icons and CJK ideographs) take the single-pass widthOf scan
// instead of ansi.StringWidth's grapheme segmentation. Any other rune
// (combining marks, other scripts, emoji sequences, controls) falls back to
// ansi.StringWidth so the library's exact grapheme semantics are preserved.
func vw(s string) int {
	n := 0
	const (
		stText = iota
		stEsc
		stCSI
	)
	state := stText
	for _, r := range s {
		switch state {
		case stEsc:
			state = stCSI
			continue
		case stCSI:
			if r >= 0x40 && r <= 0x7e {
				state = stText
			}
			continue
		}
		switch {
		case r == 0x1b:
			state = stEsc
		case r >= 0x20 && r < 0x7f:
			n++
		case simpleWidthRune(r):
			if r >= 0xE000 && r <= 0xF8FF {
				n++
			} else if isWide(r) {
				n += 2
			} else {
				n++
			}
		default:
			return ansi.StringWidth(s)
		}
	}
	return n
}

// simpleWidthRune reports whether r is in a whitelist of ranges whose cell
// width widthOf computes exactly like ansi.StringWidth. Everything outside it
// takes the grapheme-aware fallback in vw.
func simpleWidthRune(r rune) bool {
	switch {
	case r >= 0xE000 && r <= 0xF8FF: // Nerd Font private-use glyphs
		return true
	case r >= 0xF0000 && r <= 0xFFFFD: // supplementary private use area-A (Nerd Font U+F0189 etc.)
		return true
	case r >= 0xA1 && r <= 0xFF && r != 0xAD: // Latin-1 punctuation/symbols (· etc.)
		return true
	case r >= 0x2010 && r <= 0x2027: // dashes, quotes, ellipsis
		return true
	case r >= 0x2030 && r <= 0x205E: // per-mille, angle quotes, etc.
		return true
	case r >= 0x2190 && r <= 0x21FF: // arrows
		return true
	case r >= 0x2300 && r <= 0x23FF: // technical symbols (⏎)
		return true
	case r >= 0x2500 && r <= 0x25FF: // box drawing, blocks, geometric shapes (◆)
		return true
	case r >= 0x2700 && r <= 0x27BF: // dingbats (✓)
		return true
	case r >= 0x1F3FB && r <= 0x1F3FF: // emoji skin-tone modifiers join the preceding emoji
		return false
	case isWide(r) && !(r >= 0x302A && r <= 0x302F): // CJK / fullwidth / emoji wide ranges
		return true
	}
	return false
}

// widthOf is the hot-path width measure used by lineBuilder: one pass over the
// strings we generate ourselves (ASCII, our own SGR escapes, PUA glyphs). The
// scan is byte-driven: in text state printable ASCII runs are counted in
// 8-byte chunks, ASCII bytes take the byte branches, and only high bytes call
// utf8.DecodeRuneInString for the rune-specific width. CSI/ESC states advance
// one byte at a time (a CSI terminator is always ASCII 0x40..0x7e).
func widthOf(s string) int {
	n, _ := widthOfSimple(s)
	return n
}

// widthOfSimple is widthOf that also reports whether every rune in s is in
// the simple-width set (printable ASCII, ESC, or simpleWidthRune) — the same
// condition the old separate per-rune trackWidth pass checked. One scan yields
// both the width and that flag.
func widthOfSimple(s string) (n int, simple bool) {
	simple = true
	const (
		stText = iota
		stEsc  // saw ESC
		stCSI  // inside CSI parameters; terminator is 0x40..0x7e
	)
	state := stText
	for i := 0; i < len(s); {
		if state == stText {
			if i+8 <= len(s) && plainASCII8(s[i:i+8]) {
				n += 8
				i += 8
				continue
			}
			b := s[i]
			if b < 0x80 {
				i++
				switch {
				case b == 0x1b:
					state = stEsc
				case b < 0x20:
					simple = false
				case b < 0x7f:
					n++
				default:
					// 0x7f is counted by the old rune loop's default branch
					// (+1) but is outside the simple width whitelist.
					n++
					simple = false
				}
				continue
			}
			r, size := utf8.DecodeRuneInString(s[i:])
			i += size
			if !simpleWidthRune(r) {
				simple = false
			}
			switch {
			case r >= 0xE000 && r <= 0xF8FF:
				n++
			case isZeroWidth(r):
				// Combining marks attach to the previous cell
				// (ansi.StringWidth counts the grapheme as one), so they add
				// no column.
			case isWide(r):
				n += 2
			default:
				n++
			}
			continue
		}
		// Escape states: advance exactly like the old byte machine, but still
		// decode high bytes and flag control bytes so the simple result
		// matches the old full-string rune pass (which did not know about
		// escape state).
		b := s[i]
		if b >= 0x80 {
			r, size := utf8.DecodeRuneInString(s[i:])
			i += size
			if !simpleWidthRune(r) {
				simple = false
			}
			if state == stEsc {
				// The byte machine moves to stCSI right after the byte that
				// follows ESC. Consuming the whole decoded rune skips only
				// bytes >= 0x80, none of which can be a 0x40..0x7e CSI
				// terminator, so the resulting state is the same.
				state = stCSI
			}
			continue
		}
		i++
		if (b < 0x20 && b != 0x1b) || b == 0x7f {
			simple = false
		}
		if state == stEsc {
			// Any byte after ESC moves to the CSI-skip state, which runs to
			// the first byte in 0x40..0x7e (matching the old rune loop: '[' is
			// itself 0x5B and is consumed as the state transition byte, not
			// treated as a terminator).
			state = stCSI
			continue
		}
		if b >= 0x40 && b <= 0x7e {
			state = stText
		}
	}
	return n, simple
}

// plainASCII8 reports whether chunk is exactly 8 ordinary printable ASCII
// bytes (0x20..0x7e), each one display column wide and not an escape byte.
func plainASCII8(chunk string) bool {
	if len(chunk) < 8 {
		return false
	}
	return (chunk[0]-0x20)&0xff < 0x5f && (chunk[1]-0x20)&0xff < 0x5f &&
		(chunk[2]-0x20)&0xff < 0x5f && (chunk[3]-0x20)&0xff < 0x5f &&
		(chunk[4]-0x20)&0xff < 0x5f && (chunk[5]-0x20)&0xff < 0x5f &&
		(chunk[6]-0x20)&0xff < 0x5f && (chunk[7]-0x20)&0xff < 0x5f
}

// isZeroWidth reports combining marks and format characters that occupy no
// cell of their own (matching how ansi.StringWidth measures graphemes).
func isZeroWidth(r rune) bool {
	return (r >= 0x0300 && r <= 0x036F) || // combining diacritical marks
		(r >= 0x1AB0 && r <= 0x1AFF) ||
		(r >= 0x1DC0 && r <= 0x1DFF) ||
		(r >= 0x20D0 && r <= 0x20FF) ||
		(r >= 0xFE20 && r <= 0xFE2F) ||
		(r >= 0x200B && r <= 0x200F) ||
		r == 0xFEFF
}

func isWide(r rune) bool {
	switch {
	case r >= 0x1100 && r <= 0x115F,
		r >= 0x2E80 && r <= 0x303E,
		r >= 0x3041 && r <= 0x33FF,
		r >= 0x3400 && r <= 0x4DBF,
		r >= 0x4E00 && r <= 0x9FFF,
		r >= 0xA000 && r <= 0xA4CF,
		r >= 0xAC00 && r <= 0xD7A3,
		r >= 0xF900 && r <= 0xFAFF,
		r >= 0xFE30 && r <= 0xFE6F,
		r >= 0xFF00 && r <= 0xFF60,
		r >= 0xFFE0 && r <= 0xFFE6,
		r >= 0x1F300 && r <= 0x1F64F,
		r >= 0x1F900 && r <= 0x1F9FF,
		r >= 0x20000 && r <= 0x3FFFD:
		return true
	}
	return false
}

func fill(s string, width int) string {
	if w := vw(s); w < width {
		return s + spaceString(width-w)
	}
	return s
}

// Shared repeat buffers for space padding and horizontal rules. The strings
// are immutable and only ever sliced, so common widths allocate nothing;
// widths beyond the buffer fall back to strings.Repeat.
const sharedRepeatMax = 512

var (
	sharedSpaces = strings.Repeat(" ", sharedRepeatMax)
	sharedRule   = strings.Repeat("─", sharedRepeatMax)
	sharedDash   = strings.Repeat("┄", sharedRepeatMax)
)

// Note: the rule/dash buffers hold multi-byte runes, so their slices are
// indexed by byte length (n * len(rune)).

// spaceString returns n spaces ("" for n <= 0), slicing the shared buffer for
// common widths so padding does not allocate.
func spaceString(n int) string {
	if n <= 0 {
		return ""
	}
	if n <= sharedRepeatMax {
		return sharedSpaces[:n]
	}
	return strings.Repeat(" ", n)
}

// repeatRule returns n "─" runes, slicing the shared buffer when it fits.
func repeatRule(n int) string {
	if n <= 0 {
		return ""
	}
	if n <= sharedRepeatMax {
		return sharedRule[:n*len("─")]
	}
	return strings.Repeat("─", n)
}

// repeatDash returns n "┄" runes, slicing the shared buffer when it fits.
func repeatDash(n int) string {
	if n <= 0 {
		return ""
	}
	if n <= sharedRepeatMax {
		return sharedDash[:n*len("┄")]
	}
	return strings.Repeat("┄", n)
}

// fitWidth trims or pads s to exactly width columns with a single
// measurement. Used for rows whose background must span the full terminal
// width (selection and hover highlights) and by tests.
func fitWidth(s string, width int) string {
	out, _, _ := fitWidthW(s, width)
	return out
}

// fitWidthW is fitWidth that also reports whether the result takes the simple
// width path (widthOf agrees with vw, so a following clip to the same width
// cannot change it). Callers use the flag to skip a redundant clip rescan;
// non-simple results report false and must still go through clip.
func fitWidthW(s string, width int) (string, int, bool) {
	w, simple := widthOfSimple(s)
	if w == width {
		return s, w, simple && width > 0
	}
	if w > width {
		t := ansi.Truncate(s, width, "")
		tw, tSimple := widthOfSimple(t)
		return t, tw, simple && tSimple && width > 0
	}
	return s + spaceString(width-w), width, simple && width > 0
}

// trimWidth clips s to at most width columns without padding. Body rows that
// are not highlighted use it so a frame only carries the visible text and
// escape sequences; the terminal renderer erases the rest of the line.
func trimWidth(s string, width int) string {
	w, simple := widthOfSimple(s)
	if simple {
		if w <= width {
			return s
		}
		return ansi.Truncate(s, width, "")
	}
	// widthOf undercounts some emoji/combining sequences; vw is the
	// grapheme-aware measure clip and ansi.Truncate agree with.
	if vw(s) <= width {
		return s
	}
	return ansi.Truncate(s, width, "")
}

// fillClip fits s into exactly width columns like fill(clip(s, width),
// width), measuring the string once instead of scanning it in clip and then
// again in fill: an over-wide string is truncated with an ellipsis and padded
// to width, a short one is padded, an exact one is returned as is.
func fillClip(s string, width int) string {
	if width <= 0 {
		return ""
	}
	w, simple := widthOfSimple(s)
	if !simple {
		w = vw(s)
	}
	if w > width {
		t := ansi.Truncate(s, width, "…")
		tw, tSimple := widthOfSimple(t)
		if !tSimple {
			tw = vw(t)
		}
		if tw < width {
			return t + spaceString(width-tw)
		}
		return t
	}
	if w < width {
		return s + spaceString(width-w)
	}
	return s
}

func clip(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if vw(s) <= width {
		return s
	}
	return ansi.Truncate(s, width, "…")
}

type lineBuilder struct {
	sb strings.Builder
	w  int
	// needsVW is set when a rune outside the simple whitelist was added, so
	// displayWidth must rescan with vw instead of using the widthOf total.
	needsVW bool
	// bg is the highlight background (SelBg/HoverBg) the finished row must
	// carry, or "" when the row is plain. When set, add/addColored/
	// addBoldColored/... emit background-free SGR (background parameters are
	// stripped like applyBg does, resets re-assert bg) and finish() closes
	// with the background reset, so the highlight is produced in the same
	// pass as the row instead of a second whole-line rewrite.
	bg string
}

// prealloc pre-sizes the builder as a best-effort estimate for a row of width
// columns: two bytes per column covers most SGR escapes around the text, plus
// a fixed allowance. Rows with many separately colored segments may still grow
// once mid-row, which is harmless; Grow only reduces reallocations and never
// affects the output. It is a method (not a value-returning constructor)
// because a strings.Builder must not be copied after Grow.
func (l *lineBuilder) prealloc(width int) {
	if width > 0 {
		l.sb.Grow(width*2 + 64)
	}
}

// highlighted turns on the inline highlight background for this builder:
// every later write goes through the bg-aware writers and the first output
// byte is the background open sequence (matching withHover(plainLine, ...)).
// It must be called before any content is added. Passing an empty or
// unrepresentable bg leaves the builder unchanged.
func (l *lineBuilder) highlighted(bg string) {
	if bg == "" || sgrBgOpen(bg) == "" {
		return
	}
	l.bg = bg
	l.sb.WriteString(sgrBgOpen(bg))
}

// writeText writes raw (possibly SGR-styled) text through the highlight
// machinery when l.bg is set: background parameters are stripped from SGR
// sequences, reset/empty SGR re-asserts the highlight, CSI K erase-fill is
// dropped, and a trailing \033[49m closes the row in finish. With no bg the
// text is written verbatim.
func (l *lineBuilder) writeText(s string) {
	if l.bg == "" {
		l.sb.WriteString(s)
		return
	}
	open := sgrBgOpen(l.bg)
	for i := 0; i < len(s); {
		if s[i] == '\033' && i+1 < len(s) && s[i+1] == '[' {
			end := i + 2
			for end < len(s) && (s[end] < 0x40 || s[end] > 0x7e) {
				end++
			}
			if end < len(s) {
				final := s[end]
				params := s[i+2 : end]
				switch final {
				case 'm':
					kept, reset := stripBgParams(params)
					if kept != "" {
						l.sb.WriteString("\033[")
						l.sb.WriteString(kept)
						l.sb.WriteString("m")
					} else if reset {
						l.sb.WriteString("\033[0m")
					}
					if reset {
						l.sb.WriteString(open)
					}
					i = end + 1
					continue
				case 'K':
					i = end + 1
					continue
				}
				l.sb.WriteString(s[i : end+1])
				i = end + 1
				continue
			}
		}
		l.sb.WriteByte(s[i])
		i++
	}
}

// finish closes the row: with a highlight background it appends the
// background reset \033[49m (applyBg's terminator) before returning the
// string. Call it last (like String/StringPadded).
func (l *lineBuilder) finish() string {
	if l.bg != "" {
		l.sb.WriteString("\033[49m")
	}
	return l.sb.String()
}

func (l *lineBuilder) add(s string) {
	if l.bg != "" {
		l.writeText(s)
	} else {
		l.sb.WriteString(s)
	}
	w, simple := widthOfSimple(s)
	l.w += w
	if !simple {
		// A non-simple rune may make widthOf disagree with ansi.StringWidth
		// (combining marks, ZWJ emoji, modifiers), so displayWidth must rescan
		// with vw.
		l.needsVW = true
	}
}

// addColored appends plain text s wrapped in c's cached foreground SGR
// prefix. It writes the same bytes as add(fg(c, s)) without building a
// temporary styled string or re-scanning the SGR escapes for width: the
// escapes add no columns, so only s is measured.
func (l *lineBuilder) addColored(c, s string) {
	open := sgrFgOpen(c)
	if open == "" {
		l.add(s)
		return
	}
	if l.bg != "" {
		// Same as applyBg over open+s+"\033[39m": the foreground sequence has
		// no background parameter so it stays as-is, and the 39m close
		// already keeps the highlight background, so no re-assert is needed.
		l.sb.WriteString(open)
		l.writeText(s)
		l.sb.WriteString("\033[39m")
	} else {
		l.sb.WriteString(open)
		l.sb.WriteString(s)
		l.sb.WriteString("\033[39m")
	}
	w, simple := widthOfSimple(s)
	l.w += w
	if !simple {
		l.needsVW = true
	}
}

// addColoredKnown appends plain text s wrapped in c's cached foreground SGR
// prefix. s MUST consist only of printable ASCII or other simple-width runes
// (e.g. the fixed status letter and the '+'/'-' bar cells) and w MUST be its
// exact display width; unlike addColored it skips the width scan and keeps
// needsVW false. It writes the same bytes as addColored(c, s).
func (l *lineBuilder) addColoredKnown(c, s string, w int) {
	if open := sgrFgOpen(c); open != "" {
		l.sb.WriteString(open)
		if l.bg != "" {
			l.writeText(s)
		} else {
			l.sb.WriteString(s)
		}
		l.sb.WriteString("\033[39m")
	} else if l.bg != "" {
		l.writeText(s)
	} else {
		l.sb.WriteString(s)
	}
	l.w += w
}

// addColoredPadded appends plain text s wrapped in c's cached foreground SGR
// followed by pad spaces inside the same foreground span (the same bytes as
// fg(c, s + strings.Repeat(" ", pad)) when pad > 0), with the width of s plus
// the padding accounted once. Used for fixed-width columns such as the help
// key column.
func (l *lineBuilder) addColoredPadded(c, s string, pad int) {
	open := sgrFgOpen(c)
	if open == "" {
		if l.bg != "" {
			l.writeText(s)
		} else {
			l.sb.WriteString(s)
		}
	} else {
		l.sb.WriteString(open)
		if l.bg != "" {
			l.writeText(s)
		} else {
			l.sb.WriteString(s)
		}
	}
	if pad > 0 {
		l.sb.WriteString(spaceString(pad))
	}
	if open != "" {
		l.sb.WriteString("\033[39m")
	}
	w, simple := widthOfSimple(s)
	l.w += w + max(0, pad)
	if !simple {
		l.needsVW = true
	}
}

// addBoldColored appends bold text s wrapped in c's cached foreground SGR
// prefix: the same bytes as add(bold(fg(c, s))) without the intermediate
// styled string.
func (l *lineBuilder) addBoldColored(c, s string) {
	l.sb.WriteString("\033[1m")
	l.addColored(c, s)
	l.sb.WriteString("\033[22m")
}

func (l *lineBuilder) String() string { return l.finish() }
func (l *lineBuilder) Width() int     { return l.w }

// StringPadded returns the built string padded with spaces to at least width
// columns (no padding when it already reaches width). Padding is written into
// the builder before String so the row is allocated once instead of a
// String()+Repeat concatenation. Call it last: Builder.String ends the
// builder for further writes.
func (l *lineBuilder) StringPadded(width int) string {
	l.padTo(width)
	return l.finish()
}

// displayWidth returns the width of the built string under vw's grapheme-aware
// semantics: l.w (the widthOf accumulation) whenever every rune added so far is
// in the simple whitelist, and a vw rescan when a grapheme sequence (combining
// marks, ZWJ emoji, modifiers) may make widthOf disagree with ansi.StringWidth.
func (l *lineBuilder) displayWidth() int {
	if !l.needsVW {
		return l.w
	}
	return vw(l.sb.String())
}

func (l *lineBuilder) padTo(target int) {
	if d := target - l.w; d > 0 {
		l.sb.WriteString(spaceString(d))
		l.w += d
	}
}

// zoneWidthSimple is the status-zone width measure: the shared width scan
// when every rune is simple (the common case for zone tokens and separators),
// otherwise the grapheme-aware vw fallback.
func zoneWidthSimple(s string) int {
	n, simple := widthOfSimple(s)
	if simple {
		return n
	}
	return vw(s)
}

// rightAlignWidth is rightAlign with the suffix width already known, so the
// caller does not rescan the string.
func (l *lineBuilder) rightAlignWidth(suffix string, sw, limit int) bool {
	pad := limit - l.w - sw
	if pad < 0 {
		return false
	}
	l.padTo(l.w + pad)
	l.add(suffix)
	return true
}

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

// ---------- status ----------

// statusOf returns the change letter: A added / D deleted / M modified / R renamed.
func statusOf(f *diff.FileEntry) byte {
	if f.Status == 0 {
		return 'M'
	}
	return byte(f.Status)
}

func statusColor(f *diff.FileEntry, th Theme) string {
	switch statusOf(f) {
	case 'A':
		return th.Added
	case 'D':
		return th.Deleted
	case 'R':
		return th.Modified
	case '?':
		return th.Untracked
	}
	return th.Modified
}
