package ui

import (
	"strings"
	"testing"
)

func TestNoticeColorClassification(t *testing.T) {
	_, m := newModelRepo(t)
	m.theme = themes["dark"]
	cases := []struct {
		text string
		want string
	}{
		// errors
		{"delete comment failed: boom", m.theme.Deleted},
		{"send to alpha failed: x", m.theme.Deleted},
		{"editor failed: exit status 1", m.theme.Deleted},
		{"history: corrupt", m.theme.Deleted},
		{"could not write ignore rules: x", m.theme.Deleted},
		{"cannot start", m.theme.Deleted},
		// refusals / no-ops / cancels
		{"no comment on this line", m.theme.Modified},
		{"nothing to copy on this line", m.theme.Modified},
		{"already at last hunk", m.theme.Modified},
		{"delete cancelled", m.theme.Modified},
		{"ignore generation cancelled", m.theme.Modified},
		{"line 9 is not in this diff", m.theme.Modified},
		{"HEAD~9 does not exist", m.theme.Modified},
		{"no match in diff · showing whole file", m.theme.Modified},
		{"this line cannot be commented", m.theme.Modified},
		{"line already has a comment", m.theme.Modified},
		{"resolved outdated comment cannot be attached", m.theme.Modified},
		{"comment not found", m.theme.Modified},
		// successes
		{"copied a.txt:3 (12 chars)", m.theme.Added},
		{"exported 2 comments → ~/x.md", m.theme.Added},
		{"marked 2 files reviewed", m.theme.Added},
		{"bookmarked a.txt:4", m.theme.Added},
		{"unmarked a.txt:4", m.theme.Added},
		{"reattached c1 to new 5", m.theme.Added},
		{"updated from editor", m.theme.Added},
		{"ignore rules written to ~/.config/diffwalk/ignore", m.theme.Added},
		{"sent 2 comments to alpha", m.theme.Added},
		{"sent to alpha", m.theme.Added},
		{"cleared 2 reviewed marks", m.theme.Added},
		{"fetch: refs updated, reloading", m.theme.Added},
		{"fetch: up to date", m.theme.Added},
		{"exported 2 comments (filtered) to clipboard; copy failed: x", m.theme.Added},
		{"ignore rules written to /home/error/.config/diffwalk/ignore", m.theme.Added},
		{"sent to /path/error: ok", m.theme.Added},
		// neutral
		{"saved", m.theme.Body},
		{"temp notice", m.theme.Body},
	}
	for _, c := range cases {
		m.notice = c.text
		got, color := m.statusBarText()
		if got != c.text {
			t.Fatalf("statusBarText text = %q, want %q", got, c.text)
		}
		if color != c.want {
			t.Fatalf("notice %q color = %q, want %q", c.text, color, c.want)
		}
	}
}

func TestNoticeSeverityRenderedAndMono(t *testing.T) {
	_, m := newModelRepo(t)
	m.width, m.height = 100, 20
	m.theme = themes["dark"]
	for _, tc := range []struct {
		text, color string
	}{
		{"delete comment failed: boom", m.theme.Deleted},
		{"no comment on this line", m.theme.Modified},
		{"exported 1 comment → ~/x.md", m.theme.Added},
	} {
		m.setNotice(tc.text)
		raw := strings.Split(m.View(), "\n")
		foot := raw[len(raw)-1]
		if !strings.Contains(foot, fg(tc.color, tc.text)) {
			t.Fatalf("footer for %q missing colour %q: %q", tc.text, tc.color, foot)
		}
		if vw(stripANSI(foot)) > m.width {
			t.Fatalf("footer overflows: %q", stripANSI(foot))
		}
	}
	// Mono theme emits no colour escapes but keeps the text.
	m.theme = monoTheme
	m.setNotice("delete comment failed: boom")
	raw := strings.Split(m.View(), "\n")
	foot := raw[len(raw)-1]
	if strings.Contains(foot, "\x1b[3") || strings.Contains(foot, "\x1b[9") {
		t.Fatalf("mono footer carries colour: %q", foot)
	}
	if !strings.Contains(stripANSI(foot), "delete comment failed: boom") {
		t.Fatalf("mono footer lost notice text: %q", stripANSI(foot))
	}
}
