package ui

import (
	"reflect"
	"testing"
)

// TestAddColoredMatchesFgAdd checks lineBuilder.addColored emits the exact
// bytes and width of add(fg(c, s)) across theme colours and arbitrary colour
// forms, including plain text with wide/icon/combining/emoji characters.
func TestAddColoredMatchesFgAdd(t *testing.T) {
	themeList := []Theme{themes["dark"], themes["light"], monoTheme}
	var colors []string
	for _, th := range themeList {
		colors = append(colors, themeColors(th)...)
	}
	colors = append(colors, "0", "196", "255", "#000000", "#ffffff", "#012345", "", "notacolor", "#8800")
	texts := []string{
		"", "plain", "├─ ", "│  ", "中文两列", "mixed 中文 and ascii",
		"\uf00d file.go", "e\u0301", "👍", "👍🏽", "\U0001F1E6\U0001F1E8",
		" 3/5", "+12 -7", "✓",
	}
	for _, c := range colors {
		for _, s := range texts {
			var want, got lineBuilder
			want.add(fg(c, s))
			got.addColored(c, s)
			if got.String() != want.String() {
				t.Fatalf("addColored(%q, %q) = %q, want %q", c, s, got.String(), want.String())
			}
			if got.Width() != want.Width() {
				t.Fatalf("addColored(%q, %q) width = %d, want %d", c, s, got.Width(), want.Width())
			}
		}
	}
}

// TestAddColoredSequencesMatchesAddAdd checks mixed colored/plain sequences
// accumulate the same total width and bytes as the fg-based builder.
func TestAddColoredSequencesMatchesAddAdd(t *testing.T) {
	th := themes["dark"]
	var want, got lineBuilder
	parts := []struct {
		c string
		s string
	}{
		{th.Guide, "├─ "},
		{th.Body, "pkg"},
		{th.Dim, "/"},
		{th.Body, "file.go"},
		{th.Added, "+"},
		{th.Deleted, "-"},
		{th.Reviewed, "✓ "},
		{th.LowAttention, "中文"},
	}
	for _, p := range parts {
		want.add(fg(p.c, p.s))
		got.addColored(p.c, p.s)
	}
	if got.String() != want.String() || got.Width() != want.Width() {
		t.Fatalf("sequence mismatch: got %q (w=%d), want %q (w=%d)",
			got.String(), got.Width(), want.String(), want.Width())
	}
	// append plain text without colour
	want.add(" tail")
	got.add(" tail")
	if got.String() != want.String() || got.Width() != want.Width() {
		t.Fatalf("plain append mismatch: got %q (w=%d), want %q (w=%d)",
			got.String(), got.Width(), want.String(), want.Width())
	}
}

// TestSGRPrefixCacheMatchesRaw verifies the init-filled caches agree with the
// uncached formatters for every theme colour and common non-theme values.
func TestSGRPrefixCacheMatchesRaw(t *testing.T) {
	var colors []string
	for _, th := range themes {
		colors = append(colors, themeColors(th)...)
	}
	colors = append(colors, themeColors(monoTheme)...)
	colors = append(colors, "0", "42", "255", "#000000", "#abcdef", "", "notacolor", "#12")
	for _, c := range colors {
		if got, want := sgrFgOpen(c), sgrFgOpenRaw(c); got != want {
			t.Fatalf("sgrFgOpen(%q) = %q, want %q", c, got, want)
		}
		if got, want := sgrBgOpenSeq(c), sgrBgOpenRaw(c); got != want {
			t.Fatalf("sgrBgOpenSeq(%q) = %q, want %q", c, got, want)
		}
	}
}

// TestThemeColorsCoversThemeFields guards that themeColors lists every string
// field of Theme (except the Name identifier), so a new colour field can never
// silently bypass the init-filled SGR prefix cache.
func TestThemeColorsCoversThemeFields(t *testing.T) {
	rt := reflect.TypeOf(Theme{})
	// Use a Theme whose fields all differ so each listed value maps to a field.
	probe := Theme{}
	pv := reflect.ValueOf(&probe).Elem()
	for i := 0; i < rt.NumField(); i++ {
		f := rt.Field(i)
		if f.Type.Kind() != reflect.String || f.Name == "Name" {
			continue
		}
		pv.Field(i).SetString("probe-" + f.Name)
	}
	got := map[string]bool{}
	for _, c := range themeColors(probe) {
		got[c] = true
	}
	for i := 0; i < rt.NumField(); i++ {
		f := rt.Field(i)
		if f.Type.Kind() != reflect.String || f.Name == "Name" {
			continue
		}
		if !got["probe-"+f.Name] {
			t.Fatalf("themeColors is missing field %s", f.Name)
		}
	}
}

// TestRenderRowUnchangedByAddColored checks the tree row renderer still fills
// the full row width after switching its colour calls to addColored.
func TestRenderRowUnchangedByAddColored(t *testing.T) {
	m := testModel(3)
	m.width, m.height = 100, 30
	if len(m.rows) == 0 {
		t.Skip("no rows")
	}
	row := m.renderRow(m.rows[0], false, false, 100)
	if vw(row) != 100 {
		t.Fatalf("renderRow width = %d, want 100", vw(row))
	}
}
