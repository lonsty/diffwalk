package ui

import (
	"strings"
	"testing"
)

func refHelpRow(m model, k, d string) string {
	return "   " + sgrBold + fg(m.theme.Accent, fill(k, helpKeyWidth())) + sgrUnbold + fg(m.theme.Body, d)
}

func TestHelpRowMatchesReference(t *testing.T) {
	_, base := newModelRepo(t)
	keys := []string{"", "a", "↑↓ j k", "shift+↓ shift+↑", "⏎ l →", "Ctrl+← Ctrl+→", "很长的宽字符键", "e\u0301x"}
	descs := []string{"", "back", "move between rows", "移动到上一行/下一行", "emoji 🚀 description", strings.Repeat("long description ", 8)}
	themesList := []Theme{themes["dark"], themes["light"], monoTheme, {Accent: "#ff00aa", Body: "75"}, {Accent: "", Body: ""}}
	for _, th := range themesList {
		m := base
		m.theme = th
		for _, k := range keys {
			for _, d := range descs {
				if got, want := m.helpRow(k, d), refHelpRow(m, k, d); got != want {
					t.Fatalf("helpRow(%q,%q) th=%+v:\ngot  %q\nwant %q", k, d, th, got, want)
				}
			}
		}
	}
	// Every keymap entry renders identically to the reference, and the key
	// column stays aligned at the same display column.
	for i, e := range keymap {
		if e.HelpSec == "" {
			continue
		}
		m := base
		m.theme = themes["dark"]
		got, want := m.helpRow(e.Keys, e.Long), refHelpRow(m, e.Keys, e.Long)
		if got != want {
			t.Fatalf("keymap[%d] helpRow mismatch:\ngot  %q\nwant %q", i, got, want)
		}
	}
}

func TestHelpRowColumnAlignment(t *testing.T) {
	_, base := newModelRepo(t)
	m := base
	m.theme = themes["dark"]
	row := m.helpRow("a", "back")
	descStart := strings.Index(stripANSI(row), "back")
	if vw(stripANSI(row)[:descStart]) != 3+helpKeyWidth()+0 {
		t.Fatalf("description starts at %d, want %d: %q", vw(stripANSI(row)[:descStart]), 3+helpKeyWidth(), stripANSI(row))
	}
}

func benchHelpRuleModel() model {
	m := model{width: 100, height: 40, opts: DefaultOptions()}
	m.theme = m.opts.Theme
	return m
}

func BenchmarkHelpRow(b *testing.B) {
	m := benchHelpRuleModel()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = m.helpRow("shift+↓ shift+↑", "expand all / collapse all")
	}
}

func BenchmarkRefHelpRow(b *testing.B) {
	m := benchHelpRuleModel()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = refHelpRow(m, "shift+↓ shift+↑", "expand all / collapse all")
	}
}

func TestAddColoredPaddedMatchesReference(t *testing.T) {
	_, base := newModelRepo(t)
	for _, th := range []Theme{themes["dark"], themes["light"], monoTheme, {Accent: "#ff00aa"}} {
		for _, c := range []string{th.Accent, th.Body, ""} {
			for _, s := range []string{"", "a", "↑↓ j k", "中文"} {
				for _, pad := range []int{0, 1, 5} {
					var b lineBuilder
					m := base
					m.theme = th
					b.addColoredPadded(c, s, pad)
					want := fg(c, s)
					if pad > 0 {
						want = fg(c, s+strings.Repeat(" ", pad))
					}
					if got := b.String(); got != want {
						t.Fatalf("addColoredPadded(%q,%q,%d) th=%+v:\ngot  %q\nwant %q", c, s, pad, th, got, want)
					}
				}
			}
		}
	}
}
