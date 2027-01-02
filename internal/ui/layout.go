package ui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/lonsty/diffwalk/internal/git"
)

const (
	hdrH  = 2 // header (title + quick block + refs) + rule
	footH = 2 // rule + footer
)

func (m model) bodyHeight() int {
	h := m.height - hdrH - footH
	if h < 1 {
		h = 1
	}
	return h
}

func (m model) View() string {
	if m.quit {
		return ""
	}
	if m.width == 0 {
		return "loading…"
	}
	if view := m.pageSpec().View; view != nil {
		return view(m)
	}
	return ""
}

// statusBarText returns the feedback shown in the bottom status bar for the
// current page, in priority order: an armed confirmation prompt, the comment
// editor discard prompt, the page's own error/loading status, then the
// transient notice. The confirmation prompt comes first so a second press never
// happens without the user seeing what it will do, even while a page-level
// error is showing. An empty string means the bar shows the page's hint
// (including mode/input context keycaps provided by the page declaration).
func (m model) statusBarText() (text, color string) {
	if text, _, ok := m.confirmPrompt(); ok {
		if m.confirmDanger() {
			return text, m.theme.Deleted
		}
		return text, m.theme.Modified
	}
	if spec := m.pageSpec(); spec.Status != nil {
		if text, color := spec.Status(m); text != "" {
			return text, color
		}
	}
	if m.notice != "" {
		return m.notice, m.noticeColor(m.notice)
	}
	return "", ""
}

// noticeColor picks the semantic colour of a transient status-bar notice
// from its text: failures are red (Deleted), refusals / no-ops / cancellations
// amber (Modified), successes green (Added), and anything else stays neutral
// (Body). The mono theme has no colours, so fg degrades to plain text.
func (m model) noticeColor(text string) string {
	// A mid-sentence refusal ("this line cannot be commented", "resolved
	// outdated comment cannot be attached") wins over a success-looking verb,
	// while a leading "cannot" is a failure (checked below).
	if strings.Contains(text, " cannot ") {
		return m.theme.Modified
	}
	// Stable leading verbs win over broad Contains checks, so a successful
	// action whose path or trailing warning mentions "error"/"failed" (e.g.
	// "exported 2 comments to clipboard; copy failed: ...") keeps its success
	// colour.
	for _, prefix := range []string{
		"copied", "exported", "cleared", "marked", "unmarked", "unreviewed",
		"bookmarked", "unbookmarked", "reattached", "updated from editor",
		"ignore rules written", "sent", "deleted", "resolved", "reopened",
		"replied", "edited", "fetch: refs updated", "fetch: up to date",
	} {
		if strings.HasPrefix(text, prefix) {
			return m.theme.Added
		}
	}
	switch {
	case strings.Contains(text, "failed") || strings.Contains(text, "error") ||
		strings.HasPrefix(text, "could not") || strings.HasPrefix(text, "cannot") ||
		strings.HasPrefix(text, "history:"):
		return m.theme.Deleted
	case strings.HasPrefix(text, "no ") || strings.HasPrefix(text, "nothing ") ||
		strings.HasPrefix(text, "already ") || strings.HasPrefix(text, "not ") ||
		strings.HasPrefix(text, "cannot ") || strings.HasPrefix(text, "does not ") ||
		strings.Contains(text, " is not ") || strings.Contains(text, " does not exist") ||
		strings.Contains(text, " not found") || strings.Contains(text, "already has") ||
		strings.HasSuffix(text, " cancelled"):
		return m.theme.Modified
	}
	return m.theme.Body
}

// confirmParts returns the structured confirmation prompt: question, confirm
// key, cancel/keep-editing tail and whether a confirmation is armed. An armed
// destructive action wins, then the editor's quit and discard confirmations.
func (m model) confirmParts() (question, key, tail string, ok bool) {
	if m.pendingConfirm != confirmNone {
		q, k, t := m.pendingConfirm.parts()
		if q == "" {
			return "", "", "", false
		}
		if m.pendingConfirm == confirmDeleteComments && len(m.commentsPage.pendingRows) > 0 {
			q = "delete " + countNoun(len(m.commentsPage.pendingRows), "comment") + "?"
		}
		return q, k, t, true
	}
	if m.editor.confirmQuit {
		return "quit diffwalk?", "Ctrl+C", "any other key keep editing", true
	}
	if m.editor.confirmDiscard {
		return "discard unsaved comment?", "Esc", "any other key keep editing", true
	}
	return "", "", "", false
}

// confirmPrompt returns the plain confirmation text and confirm key (kept
// for callers and tests that need the text form).
func (m model) confirmPrompt() (text, key string, ok bool) {
	q, k, t, armed := m.confirmParts()
	if !armed {
		return "", "", false
	}
	return q + " " + k + " confirm · " + t, k, true
}

// confirmDanger reports whether the confirmation currently armed by the
// pending action deletes user data (deletion prompts are red; the editor
// discard/quit and ignore-config confirmations are amber).
func (m model) confirmDanger() bool {
	return m.pendingConfirm != confirmNone && m.pendingConfirm.danger()
}

// confirmBadgeColor returns the colour of the [confirm] badge and prompt:
// error colour for destructive confirmations, warning colour otherwise.
func (m model) confirmBadgeColor() string {
	if m.confirmDanger() {
		return m.theme.Deleted
	}
	return m.theme.Modified
}

// confirmMain renders the styled confirmation prompt. Its plain text is
// identical to confirmPrompt's text; only styling is added: the question in
// the warning colour, the confirm key as a bold body keycap, and the
// "confirm · <tail>" action hint faint.
func (m model) confirmMain() string {
	q, key, tail, ok := m.confirmParts()
	if !ok {
		return ""
	}
	var b strings.Builder
	b.Grow(len(q) + len(key) + len(tail) + 56)
	writeFg(&b, m.confirmBadgeColor(), q)
	b.WriteByte(' ')
	b.WriteString(bold(fg(m.theme.Body, key)))
	b.WriteByte(' ')
	writeFg(&b, m.theme.Faint, "confirm · "+tail)
	return b.String()
}

// footerBadgeColored renders the bracketed bold mode badge in colour c (the
// accent colour for ordinary badges, error/warning for confirm badges).
func (m model) footerBadgeColored(label, c string) string {
	open := sgrFgOpen(c)
	var b strings.Builder
	b.Grow(len(open)*3 + len(label) + 26)
	if open != "" {
		b.WriteString(open)
	}
	b.WriteByte('[')
	if open != "" {
		b.WriteString("\033[39m")
	}
	b.WriteString("\033[1m")
	if open != "" {
		b.WriteString(open)
	}
	b.WriteString(label)
	if open != "" {
		b.WriteString("\033[39m")
	}
	b.WriteString("\033[22m")
	if open != "" {
		b.WriteString(open)
	}
	b.WriteByte(']')
	if open != "" {
		b.WriteString("\033[39m")
	}
	return b.String()
}

// footerBadge renders the footer's left mode badge: bracketed, accent-coloured
// and bold so a mode or input context is always visible at the start of the
// status bar, independent of the hint/feedback in the middle segment.
func (m model) footerBadge(label string) string {
	return m.footerBadgeColored(label, m.theme.Accent)
}

// footerLine lays out the three-segment status bar: the left mode badge
// (empty when idle), the middle main segment (confirmation prompt, error/
// loading status, transient notice or the page's keycap hint) and the right
// position/statistics tail. Badge and tail keep their own columns; only the
// middle segment is clipped so the three never overlap and the line never
// exceeds the terminal width.
func (m model) footerLine(badgeLabel, main, tail string) string {
	return m.footerLineMode(badgeLabel, main, tail, false)
}

// footerLineMode is footerLine with optional hover clipping: chip hover text
// puts the full scope key last, so when the middle segment overflows a hover
// clips its right tail without an ellipsis, while regular hints keep their
// trailing ellipsis.
func (m model) footerLineMode(badgeLabel, main, tail string, hover bool) string {
	return m.footerLineModeColored(badgeLabel, m.theme.Accent, main, tail, hover)
}

// footerLineModeColored is footerLineMode with an explicit badge colour.
func (m model) footerLineModeColored(badgeLabel, badgeColor, main, tail string, hover bool) string {
	w := m.width
	if w < 1 {
		return ""
	}
	// The right position/statistics tail keeps its rightmost columns first;
	// when the width is too narrow for badge + tail, the badge is clipped from
	// the right before the tail is touched. Only the middle segment is
	// sacrificed to fit.
	tailSeg := ""
	if tail != "" {
		tailSeg = fg(m.theme.Dim, strings.TrimSpace(tail))
		if vw(tailSeg) > w {
			tailSeg = ansi.TruncateLeft(tailSeg, vw(tailSeg)-w, "")
		}
	}
	tailSpace := 0
	if tailSeg != "" {
		tailSpace = 1
		if vw(tailSeg)+tailSpace > w {
			tailSpace = 0
			if vw(tailSeg) > w {
				tailSeg = ansi.TruncateLeft(tailSeg, vw(tailSeg)-w, "")
			}
		}
	}
	badgeSeg := ""
	if badgeLabel != "" {
		open := sgrFgOpen(badgeColor)
		var bb strings.Builder
		bb.Grow(len(open)*3 + len(badgeLabel) + 28)
		bb.WriteByte(' ')
		bb.WriteString(m.footerBadgeColored(badgeLabel, badgeColor))
		bb.WriteByte(' ')
		badgeSeg = bb.String()
		if maxW := w - vw(tailSeg) - tailSpace; vw(badgeSeg) > maxW {
			if maxW <= 0 {
				badgeSeg = ""
			} else {
				badgeSeg = clip(badgeSeg, maxW)
			}
		}
	}
	if main != "" && badgeSeg == "" {
		main = " " + main
	}
	avail := w - vw(badgeSeg) - vw(tailSeg) - tailSpace
	if avail < 0 {
		avail = 0
	}
	if hover {
		main = trimWidth(main, avail)
	} else {
		main = clip(main, avail)
	}
	bw, bSimple := widthOfSimple(badgeSeg)
	mw, mSimple := widthOfSimple(main)
	contentW := bw + mw
	if !bSimple || !mSimple {
		// A grapheme cluster can span the badge/main boundary, so measure the
		// joined content the way the old vw(badgeSeg+main) padding did.
		contentW = vw(badgeSeg + main)
	}
	if tailSeg == "" {
		pad := w - contentW
		var b strings.Builder
		b.Grow(len(badgeSeg) + len(main) + max(0, pad))
		b.WriteString(badgeSeg)
		b.WriteString(main)
		if pad > 0 {
			b.WriteString(spaceString(pad))
		}
		return b.String()
	}
	pad := w - contentW - vw(tailSeg) - tailSpace
	if pad < 0 {
		pad = 0
	}
	var b strings.Builder
	b.Grow(len(badgeSeg) + len(main) + pad + tailSpace + len(tailSeg))
	b.WriteString(badgeSeg)
	b.WriteString(main)
	if n := pad + tailSpace; n > 0 {
		b.WriteString(spaceString(n))
	}
	b.WriteString(tailSeg)
	return b.String()
}

func (m model) rule() string { return fg(m.theme.Rule, repeatRule(m.width)) }

// writeFg writes fg(c, s) into b without building an intermediate string: the
// cached colour prefix, s and the foreground reset, or just s when the colour
// has no SGR form (mono theme).
func writeFg(b *strings.Builder, c, s string) {
	if open := sgrFgOpen(c); open != "" {
		b.WriteString(open)
		b.WriteString(s)
		b.WriteString("\033[39m")
		return
	}
	b.WriteString(s)
}

// keyHint formats one keycap + description pair for footer hints: the key is
// bright bold body text, the description is dim (btop-style key bar). The
// whole hint is written into one pre-sized builder (the same bytes as
// bold(fg(Body, keys)) + " " + fg(Dim, desc)).
func (m model) keyHint(keys, desc string) string {
	bodyOpen := sgrFgOpen(m.theme.Body)
	dimOpen := ""
	if desc != "" {
		dimOpen = sgrFgOpen(m.theme.Dim)
	}
	size := len(bodyOpen) + len(keys) + len(dimOpen) + len(desc) + 24
	var b strings.Builder
	b.Grow(size)
	b.WriteString("\033[1m")
	if bodyOpen != "" {
		b.WriteString(bodyOpen)
	}
	b.WriteString(keys)
	if bodyOpen != "" {
		b.WriteString("\033[39m")
	}
	b.WriteString("\033[22m")
	if desc == "" {
		return b.String()
	}
	b.WriteByte(' ')
	if dimOpen != "" {
		b.WriteString(dimOpen)
	}
	b.WriteString(desc)
	if dimOpen != "" {
		b.WriteString("\033[39m")
	}
	return b.String()
}

// hintGroup joins formatted key-hint groups with two spaces. Page hints now
// build the same bytes in one builder through hintGroupItems; hintGroup (with
// hintFor/hintDescFor/keyHint) stays as the byte-exact reference the tests
// compare against.
func hintGroup(groups ...string) string {
	return strings.Join(groups, "  ")
}

// hintItem is one footer hint entry: a keymap id with an optional state
// description override (desc "" uses the keymap's Short), or raw pre-styled
// text (raw non-empty) written verbatim.
type hintItem struct {
	id      string
	desc    string
	hasDesc bool // desc overrides the keymap's Short even when empty
	raw     bool // text is pre-styled text written verbatim
	text    string
	skip    bool // omitted entirely (neither content nor separator)
}

// hint builds a hintItem for a keymap id using the table's Short description.
func hint(id string) hintItem { return hintItem{id: id} }

// hintWithDesc builds a hintItem whose description overrides the keymap's
// Short (for state-dependent hints such as show/hide or fold/reviewed); an
// empty desc renders the bare keycap like hintDescFor did.
func hintWithDesc(id, desc string) hintItem { return hintItem{id: id, desc: desc, hasDesc: true} }

// hintRawText builds a hintItem that writes already-styled text verbatim,
// including an empty string (it never falls back to a keymap lookup).
func hintRawText(text string) hintItem { return hintItem{raw: true, text: text} }

// hintGroupItems renders all hint items into one builder, separated by two
// spaces, with the same bytes as hintGroup of the individual keyHint calls.
func (m model) hintGroupItems(items ...hintItem) string {
	if len(items) == 0 {
		return ""
	}
	// Drop skipped items first so neither their content nor their separator
	// is written; the caller's slice is not mutated.
	var kept []hintItem
	for _, it := range items {
		if !it.skip {
			kept = append(kept, it)
		}
	}
	items = kept
	if len(items) == 0 {
		return ""
	}
	bodyOpen := sgrFgOpen(m.theme.Body)
	dimOpen := sgrFgOpen(m.theme.Dim)
	size := len(items) * 2
	for _, it := range items {
		if it.raw {
			size += len(it.text)
			continue
		}
		desc := it.desc
		if !it.hasDesc {
			desc = hintDesc(it.id)
		}
		size += len(bodyOpen) + len(hintKey(it.id)) + len(dimOpen) + len(desc) + 24
	}
	var b strings.Builder
	b.Grow(size)
	for i, it := range items {
		if i > 0 {
			b.WriteString("  ")
		}
		if it.raw {
			b.WriteString(it.text)
			continue
		}
		desc := it.desc
		if !it.hasDesc {
			desc = hintDesc(it.id)
		}
		writeHintPair(&b, bodyOpen, dimOpen, hintKey(it.id), desc)
	}
	return b.String()
}

// writeHintPair writes one keycap + description pair into b: bold body key,
// a space, the dim description (omitted when desc is empty).
func writeHintPair(b *strings.Builder, bodyOpen, dimOpen, keys, desc string) {
	b.WriteString("\033[1m")
	if bodyOpen != "" {
		b.WriteString(bodyOpen)
	}
	b.WriteString(keys)
	if bodyOpen != "" {
		b.WriteString("\033[39m")
	}
	b.WriteString("\033[22m")
	if desc == "" {
		return
	}
	b.WriteByte(' ')
	if dimOpen != "" {
		b.WriteString(dimOpen)
	}
	b.WriteString(desc)
	if dimOpen != "" {
		b.WriteString("\033[39m")
	}
}

// modeBadge renders the compare mode as a bracketed status badge.
func (m model) modeBadge(label string) string {
	faintOpen := sgrFgOpen(m.theme.Faint)
	dimOpen := sgrFgOpen(m.theme.Dim)
	var b strings.Builder
	b.Grow(len(faintOpen)*2 + len(dimOpen) + len(label) + 17)
	if faintOpen != "" {
		b.WriteString(faintOpen)
		b.WriteString("[")
		b.WriteString("\033[39m")
	} else {
		b.WriteByte('[')
	}
	if dimOpen != "" {
		b.WriteString(dimOpen)
	}
	b.WriteString(label)
	if dimOpen != "" {
		b.WriteString("\033[39m")
	}
	if faintOpen != "" {
		b.WriteString(faintOpen)
		b.WriteString("]")
		b.WriteString("\033[39m")
	} else {
		b.WriteByte(']')
	}
	return b.String()
}

// pageTitleSeg is one segment of a header title. By default segments after
// the first render Dim; body keeps them in Body colour (page detail such as
// the diff file or mode); raw passes pre-styled markup through untouched (the
// mode badge).
type pageTitleSeg struct {
	text string
	body bool
	raw  bool
	// fixed marks a short state label (the diff mode) that is dropped whole
	// rather than truncated mid-word when the title is clipped.
	fixed bool
	// badge marks a fixed state badge (the compare mode); when a title is
	// clipped to fit the terminal it survives after the page context while
	// statistics and detail segments are dropped first.
	badge bool
}

// pageTitle is the left half of every page's title bar. The first segment is
// the page context (bold body); the rest are secondary statistics/detail
// (dim), joined with one separator. The application name is no longer
// prefixed: each page starts with where the user is.
func (m model) pageTitle(segs ...pageTitleSeg) string {
	bodyOpen := sgrFgOpen(m.theme.Body)
	faintOpen := sgrFgOpen(m.theme.Faint)
	dimOpen := sgrFgOpen(m.theme.Dim)
	size := 16
	first := true
	for _, seg := range segs {
		if seg.text == "" {
			continue
		}
		if first {
			size += len(seg.text) + len(bodyOpen) + 16
			first = false
			continue
		}
		size += len(seg.text) + len(faintOpen) + len(dimOpen) + len(bodyOpen) + 24
	}
	var b strings.Builder
	b.Grow(size)
	first = true
	for _, seg := range segs {
		if seg.text == "" {
			continue
		}
		if first {
			b.WriteByte(' ')
			b.WriteString("\033[1m")
			if bodyOpen != "" {
				b.WriteString(bodyOpen)
			}
			b.WriteString(seg.text)
			if bodyOpen != "" {
				b.WriteString("\033[39m")
			}
			b.WriteString("\033[22m")
			first = false
			continue
		}
		if faintOpen != "" {
			b.WriteString(faintOpen)
			b.WriteString(" › ")
			b.WriteString("\033[39m")
		} else {
			b.WriteString(" › ")
		}
		switch {
		case seg.raw:
			b.WriteString(seg.text)
		case seg.body:
			if bodyOpen != "" {
				b.WriteString(bodyOpen)
			}
			b.WriteString(seg.text)
			if bodyOpen != "" {
				b.WriteString("\033[39m")
			}
		default:
			if dimOpen != "" {
				b.WriteString(dimOpen)
			}
			b.WriteString(seg.text)
			if dimOpen != "" {
				b.WriteString("\033[39m")
			}
		}
	}
	if first {
		return " "
	}
	return b.String()
}

// renderTitleSeg styles one non-first title segment.
func (m model) renderTitleSeg(seg pageTitleSeg) string {
	switch {
	case seg.raw:
		return seg.text
	case seg.body:
		return fg(m.theme.Body, seg.text)
	default:
		return fg(m.theme.Dim, seg.text)
	}
}

// fitPageTitle renders segs within budget columns. When the full title does
// not fit, it keeps the page context and any badge segments and sheds the
// middle segments from the right: a detail (body) segment is truncated with
// an ellipsis when only it overflows, and trailing statistics segments are
// dropped whole. The badge survives unless even the context plus badge cannot
// fit, in which case the result is clipped as a last resort.
func (m model) fitPageTitle(budget int, segs []pageTitleSeg) string {
	full := m.pageTitle(segs...)
	if budget <= 0 {
		return ""
	}
	if vw(full) <= budget {
		return full
	}
	var first *pageTitleSeg
	var mids, badges []pageTitleSeg
	for _, seg := range segs {
		if seg.text == "" {
			continue
		}
		if first == nil {
			s := seg
			first = &s
			continue
		}
		if seg.badge {
			badges = append(badges, seg)
		} else {
			mids = append(mids, seg)
		}
	}
	if first == nil {
		return clip(full, budget)
	}
	sep := fg(m.theme.Faint, " › ")
	sepW := vw(sep)
	firstText := first.text
	bodyOpen := sgrFgOpen(m.theme.Body)
	faintOpen := sgrFgOpen(m.theme.Faint)
	build := func(kept []string, badgeParts []string) string {
		// Fixed bytes: leading space (1), bold open/reset (8), body fg
		// open/close (len(bodyOpen)+5), and per appended segment the
		// separator (len(faintOpen)+10 when coloured, 5 otherwise).
		sepBytes := 5
		if faintOpen != "" {
			sepBytes = len(faintOpen) + 5 + 5
		}
		size := len(firstText) + len(bodyOpen)*2 + 24
		for _, k := range kept {
			size += len(k) + sepBytes
		}
		for _, b := range badgeParts {
			size += len(b) + sepBytes
		}
		var sb strings.Builder
		sb.Grow(size)
		sb.WriteByte(' ')
		sb.WriteString("\033[1m")
		if bodyOpen != "" {
			sb.WriteString(bodyOpen)
		}
		sb.WriteString(firstText)
		if bodyOpen != "" {
			sb.WriteString("\033[39m")
		}
		sb.WriteString("\033[22m")
		writeSep := func() {
			if faintOpen != "" {
				sb.WriteString(faintOpen)
				sb.WriteString(" › ")
				sb.WriteString("\033[39m")
			} else {
				sb.WriteString(" › ")
			}
		}
		for _, k := range kept {
			writeSep()
			sb.WriteString(k)
		}
		for _, b := range badgeParts {
			writeSep()
			sb.WriteString(b)
		}
		return sb.String()
	}
	badgeParts := make([]string, 0, len(badges))
	for _, b := range badges {
		badgeParts = append(badgeParts, m.renderTitleSeg(b))
	}
	base := build(nil, badgeParts)
	// When several badges do not fit side by side, drop them from the right
	// so the leading (compare-mode) badge keeps surviving as before.
	for len(badgeParts) > 1 && vw(base) > budget {
		badgeParts = badgeParts[:len(badgeParts)-1]
		base = build(nil, badgeParts)
	}
	if vw(base) > budget {
		// Even context plus badge cannot fit (a very narrow terminal): drop
		// the badge and clip the context as a last resort.
		return clip(build(nil, nil), budget)
	}
	rem := budget - vw(base)
	var kept []string
	for _, seg := range mids {
		cost := sepW + vw(seg.text)
		if cost <= rem {
			kept = append(kept, m.renderTitleSeg(seg))
			rem -= cost
			continue
		}
		if seg.body && !seg.fixed && rem-sepW >= 6 {
			// A detail segment shrinks with an ellipsis instead of vanishing;
			// measure and truncate through ansi so emoji and combining
			// graphemes count the same way vw does. Too little room only
			// shows "…" and is omitted.
			avail := rem - sepW
			if vw(seg.text) > avail {
				truncated := ansi.Truncate(seg.text, avail, "…")
				if w := vw(truncated); w >= 4 && w <= avail {
					kept = append(kept, fg(m.theme.Body, truncated))
				}
			}
		}
		break
	}
	return build(kept, badgeParts)
}

// scaffold assembles a page. Every page uses it, so the chrome — title bar,
// separators, footer, and their heights — cannot drift apart.
//
// The body is forced to exactly bodyHeight() lines. A page that returned one
// line too many would push the lower rule and footer down, which is visible
// as a jump when switching pages.
func (m model) scaffold(body string) string {
	return m.scaffoldLines(strings.Split(body, "\n"))
}

// scaffoldLines assembles a page frame from its body lines. Pages hand their
// line slice straight in so a frame does not join and re-split the body.
func (m model) scaffoldLines(lines []string) string {
	return m.scaffoldLinesMode(lines, true)
}

// scaffoldLinesBounded is scaffoldLines for pages that already guarantee
// every body row fits within the terminal width (the tree): it skips the
// per-row trimWidth scan. Newline expansion and fixed-height padding still
// run, so the frame shape is identical to scaffoldLines.
func (m model) scaffoldLinesBounded(lines []string) string {
	return m.scaffoldLinesMode(lines, false)
}

func (m model) scaffoldLinesMode(lines []string, trim bool) string {
	spec := m.pageSpec()
	title := ""
	if spec.Title != nil {
		title = spec.Title(m)
	}
	hint, tail := "", ""
	if spec.Hint != nil {
		hint = spec.Hint(m)
	}
	if spec.Tail != nil {
		tail = spec.Tail(m)
	}
	bodyH := m.bodyHeight()
	// A row that embeds a newline (e.g. a multi-line git error message) must
	// still become separate physical rows, matching the old Join+Split path;
	// split only when needed so the common newline-free frame stays allocation
	// free beyond the line slice itself.
	hasNL := false
	for _, ln := range lines {
		if strings.ContainsRune(ln, '\n') {
			hasNL = true
			break
		}
	}
	if hasNL {
		expanded := make([]string, 0, len(lines))
		for _, ln := range lines {
			expanded = append(expanded, strings.Split(ln, "\n")...)
		}
		lines = expanded
	}
	if len(lines) != bodyH {
		fixed := make([]string, bodyH)
		for i := range fixed {
			if i < len(lines) {
				fixed[i] = lines[i]
			}
		}
		lines = fixed
	}
	// Keep every body row within the terminal width. Short rows are left
	// short: bubbletea's renderer appends an erase-to-end-of-line sequence
	// when it paints them, so padding them with spaces only inflates the
	// bytes sent per frame (most noticeably over SSH). Rows that carry a
	// selection or hover background pad themselves so the highlight spans
	// the full width.
	if trim {
		for i, ln := range lines {
			lines[i] = trimWidth(ln, m.width)
		}
	}

	// Footer middle segment precedence: confirmation prompts and page
	// status/notices come from statusBarText; only when it is empty does the
	// chip hover text replace the page hint. Hover text is clipped from the
	// right (its scope key is the long tail) so narrow terminals lose the
	// scope text before the badge or the tail.
	main := hint
	hoverMode := false
	confirming := false
	if status, statusColor := m.statusBarText(); status != "" {
		main = fg(statusColor, status)
		if _, _, _, ok := m.confirmParts(); ok {
			confirming = true
			main = m.confirmMain()
		}
	} else if m.hoverChip == 1 || m.hoverChip == 2 {
		if text := m.chipHoverText(m.hoverChip); text != "" {
			main = fg(m.theme.Dim, text)
			hoverMode = true
		}
	}
	badgeLabel := ""
	badgeColor := m.theme.Accent
	if confirming {
		badgeLabel = "confirm"
		badgeColor = m.confirmBadgeColor()
	} else if spec.Badge != nil {
		badgeLabel = spec.Badge(m)
	}
	hintLine := m.footerLineModeColored(badgeLabel, badgeColor, main, tail, hoverMode)
	// Assemble the whole frame into one pre-sized builder instead of joining
	// the body into an intermediate string and concatenating the segments.
	header := m.renderHeaderWithTitle(title)
	rule := m.rule()
	approx := len(header) + len(rule)*2 + len(hintLine) + bodyH + 3
	for _, ln := range lines {
		approx += len(ln)
	}
	var b strings.Builder
	b.Grow(approx)
	b.WriteString(header)
	b.WriteByte('\n')
	b.WriteString(rule)
	b.WriteByte('\n')
	for _, ln := range lines {
		b.WriteString(ln)
		b.WriteByte('\n')
	}
	if len(lines) == 0 {
		// strings.Join of an empty slice yields "", which the old expression
		// still terminated with a newline; keep that byte-for-byte.
		b.WriteByte('\n')
	}
	b.WriteString(rule)
	b.WriteByte('\n')
	b.WriteString(hintLine)
	return b.String()
}

// refChipZones returns the 0-based column ranges occupied by the two ref chips
// in the rendered header row, so a click on the row can open the matching
// picker. Chips are the rightmost block; the quick block (when shown) sits to
// their left. The zones are derived from the same header layout that renders
// the row, so they match the drawn columns at every width.
func (m model) refChipZones() (srcLo, srcHi, dstLo, dstHi int) {
	z := m.refChipLayout()
	return z.srcLo, z.srcHi, z.dstLo, z.dstHi
}

// refChipLayout holds the rendered 0-based column ranges of the two clickable
// header chip pieces: the base span and the head span. The identity
// separator between them is decorative and has no hit zone.
type refChipLayout struct {
	srcLo, srcHi int
	dstLo, dstHi int
}

func (m model) refChipLayout() refChipLayout {
	hl := m.computeHeader(m.headerTitle())
	rbw := hl.rightBlockW
	chipsStart := hl.start
	if hl.shown > 0 {
		// The right block also holds the quick buttons and a separator; the
		// chips sit at its tail.
		chipsStart = hl.start + rbw - vw(hl.right)
	}
	if rbw > m.width-1 {
		// renderHeaderWithTitle clips the right block from the right edge and
		// drops the title; chips start at its left edge (column 0).
		chipsStart = 0
	}
	avail := max(0, m.width-1)
	base, sep, head := m.chipRenderedSpans()
	srcW := vw(base)
	sepW := vw(sep)
	dstW := vw(head)
	clamp := func(v int) int { return max(0, min(v, avail)) }
	dstStart := chipsStart + srcW + 1 + sepW + 1
	return refChipLayout{
		srcLo: clamp(chipsStart),
		srcHi: clamp(chipsStart + srcW),
		dstLo: clamp(dstStart),
		dstHi: clamp(dstStart + dstW),
	}
}

// isMR reports whether the current comparison is a branch-pair MR. It delegates
// to the shared branch-name rule without resolving commits, so rendering and
// hover never spawn git just to classify the range.
func (m model) isMR() bool {
	return reviewIsMR(m.base, m.head, m.headBranchName())
}

// chipSeparatorText is the identity separator between the chips: "..." for a
// branch-pair MR, ".." for an exact range. It does not follow the compare
// mode; the mode lives in the title badge and the c key.
func (m model) chipSeparatorText() string {
	if m.isMR() {
		return "..."
	}
	return ".."
}

// chipPart is one end of a chip as rendered: the identity inside angle
// brackets, an optional MR view suffix outside them, and the working-tree
// state suffix on the head.
type chipPart struct {
	name    string // identity inside ‹›: branch name, short hash, unset or working-tree label
	hash    string // identity hash inside ‹› (range endpoints)
	behind  int    // ⇣N inside ‹› for range endpoints
	view    bool   // MR pinned commit viewed in this comparison
	vhash   string // view suffix hash outside ‹› (MR only)
	vbehind int    // ⇣N in the view suffix
	wt      bool   // working-tree state suffix (head only)
	unset   bool   // base not chosen
}

// chipParts builds the display model for one side. The separator decides MR
// versus range: a branch-pair MR keeps branch names as identity inside ‹› and
// expresses a pinned commit as an outside view suffix; a range shows exact
// endpoints inside ‹›. A working-tree head always carries the WT suffix and
// prefers the checked-out branch name, falling back to "detached".
func (m model) chipParts(ref git.Ref, which string) chipPart {
	mr := m.isMR()
	workingTree := ref.Branch == "" && ref.Commit == ""
	atTip := func(r git.Ref) bool {
		if r.Commit == "" {
			return true
		}
		return r.AtTip || (m.headInfo.Hash != "" && r.Commit == m.headInfo.Hash && r.Branch == m.headInfo.Branch)
	}
	if mr {
		if which == "head" && workingTree {
			br := m.headBranchName()
			if br == "" {
				br = "detached"
			}
			return chipPart{name: br, wt: true}
		}
		part := chipPart{name: ref.Branch}
		if ref.Commit != "" && !atTip(ref) {
			part.view = true
			part.vhash = refShort(ref)
			part.vbehind = ref.Behind
		}
		return part
	}
	// Range: exact endpoints inside ‹›. A commit endpoint (pinned historical
	// commit, pure hash, or a branch pinned away from its tip) always shows
	// its short hash so the range identity is explicit; a branch at its tip
	// shows only the branch name.
	if workingTree {
		if which == "base" {
			return chipPart{name: "unset"}
		}
		br := m.headBranchName()
		if br == "" {
			br = "detached"
		}
		return chipPart{name: br, wt: true}
	}
	if ref.Branch == "" {
		return chipPart{name: refShort(ref)}
	}
	part := chipPart{name: ref.Branch}
	if ref.Commit != "" && !atTip(ref) {
		part.hash = refShort(ref)
		part.behind = ref.Behind
	}
	return part
}

// chipInside renders the identity inside the angle brackets.
func (p chipPart) inside() string {
	s := p.name
	if p.hash != "" {
		s += "@" + p.hash
	}
	if p.behind > 0 {
		s += "⇣" + itoa(p.behind)
	}
	return s
}

// writeChipInsideStyled writes the identity part of one chip: name in body
// colour, hash in hash colour, behind count dim, each segment wrapped in the
// cached colour prefix the same way fg does.
func (m model) writeChipInsideStyled(b *strings.Builder, p chipPart) {
	writeFg(b, m.theme.Body, p.name)
	if p.hash != "" {
		writeFg(b, m.theme.Dim, "@")
		writeFg(b, m.theme.Hash, p.hash)
	}
	if p.behind > 0 {
		dimOpen := sgrFgOpen(m.theme.Dim)
		if dimOpen != "" {
			b.WriteString(dimOpen)
		}
		b.WriteString("⇣")
		b.WriteString(itoa(p.behind))
		if dimOpen != "" {
			b.WriteString("\033[39m")
		}
	}
}

// writeChipSuffix writes the outside ‹› suffixes: the MR view suffix and the
// WT state.
func (m model) writeChipSuffix(b *strings.Builder, p chipPart, icons bool) {
	if p.view {
		b.WriteByte(' ')
		writeFg(b, m.theme.Dim, "@")
		writeFg(b, m.theme.Hash, p.vhash)
		if p.vbehind > 0 {
			dimOpen := sgrFgOpen(m.theme.Dim)
			if dimOpen != "" {
				b.WriteString(dimOpen)
			}
			b.WriteString("⇣")
			b.WriteString(itoa(p.vbehind))
			if dimOpen != "" {
				b.WriteString("\033[39m")
			}
		}
	}
	if p.wt {
		b.WriteByte(' ')
		writeFg(b, m.theme.Dim, wtGlyph(icons))
	}
}

func (m model) chipSuffixPlain(p chipPart, icons bool) string {
	out := ""
	if p.view {
		out += "@" + p.vhash
		if p.vbehind > 0 {
			out += "⇣" + itoa(p.vbehind)
		}
	}
	if p.wt {
		if out != "" {
			out += " "
		}
		out += wtGlyph(icons)
	}
	return out
}

// shrunk drops one rune from the identity name (adding an ellipsis the first
// time it is truncated) so the shrink loop always makes progress.
func (p chipPart) shrunk() chipPart {
	r := []rune(p.name)
	if len(r) == 0 {
		return p
	}
	if len(r) == 1 {
		return p
	}
	// Name is already truncated as "<prefix>…"; drop one prefix rune.
	if r[len(r)-1] == '…' {
		if len(r) <= 2 {
			p.name = string(r[:1])
			return p
		}
		p.name = string(r[:len(r)-2]) + "…"
		return p
	}
	p.name = string(r[:len(r)-1]) + "…"
	return p
}

// chipRenderedSpans builds the three rendered header chip pieces (base span,
// separator, head span) with the narrow-terminal fallback: drop the MR view
// suffixes first, then shorten the longer branch name a rune at a time while
// keeping the WT suffix. All chip rendering, layout and hit zones go through
// this one function so the drawn columns and clickable columns never drift.
func (m model) chipRenderedSpans() (base, sep, head string) {
	bp := m.chipParts(m.base, "base")
	hp := m.chipParts(m.head, "head")
	sepText := m.chipSeparatorText()
	render := func(b, h chipPart) (string, string, string) {
		bs := m.chipSpanStyledParts(b, "base")
		hs := m.chipSpanStyledParts(h, "head")
		return bs, sepText, hs
	}
	base, sep, head = render(bp, hp)
	budget := m.width - 1
	if m.width <= 0 || vw(base)+1+vw(sep)+1+vw(head) <= budget {
		return
	}
	// 1. Drop the view suffixes (MR pinned commits).
	bp.view, bp.vhash, bp.vbehind = false, "", 0
	hp.view, hp.vhash, hp.vbehind = false, "", 0
	base, sep, head = render(bp, hp)
	if vw(base)+1+vw(sep)+1+vw(head) <= budget {
		return
	}
	// 2. Shorten the longer branch name while any name has more than one rune.
	for m.chipSpansWidth(bp, hp, sepText) > budget {
		rb, rh := []rune(bp.name), []rune(hp.name)
		canB, canH := len(rb) > 1, len(rh) > 1
		if !canB && !canH {
			break
		}
		if canB && (!canH || len(rb) >= len(rh)) {
			bp = bp.shrunk()
		} else {
			hp = hp.shrunk()
		}
	}
	base, sep, head = render(bp, hp)
	return
}

// chipSpansWidth measures the three chip pieces without ANSI escapes so the
// shrink loop and the width tests agree with the rendered spans.
func (m model) chipSpansWidth(bp, hp chipPart, sep string) int {
	bs := m.chipSpanStyledPartsPlain(bp, "base")
	hs := m.chipSpanStyledPartsPlain(hp, "head")
	return vw(bs) + 1 + vw(sep) + 1 + vw(hs)
}

// headerChips renders both ends with their shortcut keycaps. When the picker
// is open, the side being edited is boxed so the click has visible feedback.
func (m model) headerChips() string {
	base, sep, head := m.chipRenderedSpans()
	dimOpen := sgrFgOpen(m.theme.Dim)
	var b strings.Builder
	b.Grow(len(base) + len(sep) + len(head) + len(dimOpen)*2 + 8)
	b.WriteString(base)
	b.WriteByte(' ')
	if dimOpen != "" {
		b.WriteString(dimOpen)
		b.WriteString(sep)
		b.WriteString("\033[39m")
	} else {
		b.WriteString(sep)
	}
	b.WriteByte(' ')
	b.WriteString(head)
	return b.String()
}

func (m model) chipSpanStyledParts(p chipPart, which string) string {
	span := m.chipSpanParts(p, which)
	return m.chipSpanHover(span, which)
}

// chipSpanStyledPartsPlain is the unstyled measurement twin used by the shrink
// loop; it mirrors chipSpanParts without ANSI escapes for width counting.
func (m model) chipSpanStyledPartsPlain(p chipPart, which string) string {
	k := "b"
	if which == "head" {
		k = "h"
	}
	return k + " ‹" + p.inside() + "›" + func() string {
		if s := m.chipSuffixPlain(p, m.opts.Icons); s != "" {
			return " " + s
		}
		return ""
	}()
}

func (m model) chipSpanHover(span, which string) string {
	hovered := (which == "base" && m.hoverChip == 1) ||
		(which == "head" && m.hoverChip == 2)
	if hovered {
		return bgc(m.theme.HoverBg, span)
	}
	if m.cur != pagePicker {
		return span
	}
	active := (which == "base" && m.picker.editing == editBase) ||
		(which == "head" && m.picker.editing == editHead)
	if !active {
		return span
	}
	return bgc(m.theme.SelBg, span)
}

func refShort(ref git.Ref) string {
	if ref.Short != "" {
		return ref.Short
	}
	if len(ref.Commit) > 8 {
		return ref.Commit[:8]
	}
	return ref.Commit
}

// chipSpanParts renders keycap + space + chip (identity inside brackets, view
// and WT suffixes outside) for one side; the whole span is the click and
// hover zone. The whole span is written into one pre-sized builder with the
// same bytes as the layered fg/bold/underline concatenation.
func (m model) chipSpanParts(p chipPart, which string) string {
	k := "b"
	if which == "head" {
		k = "h"
	}
	var b strings.Builder
	// Worst-case fixed bytes: bold open/reset (8), keycap fg (open+5),
	// space, bracket fg (2*(open+5)), underline open/reset (8), suffix
	// spacing and fg opens/resets, and behind digits. Use a generous
	// per-colour allowance so no styled chip grows mid-write.
	openMax := len(sgrFgOpen(m.theme.Body)) + len(sgrFgOpen(m.theme.Dim)) + len(sgrFgOpen(m.theme.Faint)) + len(sgrFgOpen(m.theme.Hash))
	openMax = max(openMax, 20) + 80
	b.Grow(len(p.name) + len(p.hash) + len(p.vhash) + openMax)
	b.WriteString("\033[1m")
	writeFg(&b, m.theme.Body, k)
	b.WriteString("\033[22m")
	b.WriteByte(' ')
	writeFg(&b, m.theme.Faint, "‹")
	b.WriteString("\033[4m")
	m.writeChipInsideStyled(&b, p)
	b.WriteString("\033[24m")
	writeFg(&b, m.theme.Faint, "›")
	m.writeChipSuffix(&b, p, m.opts.Icons)
	return b.String()
}

// chipHoverText builds the footer middle segment shown while a chip is
// hovered: "角色 值 · 状态 · click to open picker · scope <完整键>".
func (m model) chipHoverText(which int) string {
	if which != 1 && which != 2 {
		return ""
	}
	role := "base"
	ref := m.base
	if which == 2 {
		role = "head"
		ref = m.head
	}
	p := m.chipParts(ref, role)
	isMR := m.isMR()
	value := p.name
	switch {
	case p.view:
		value += "@" + p.vhash
	case p.hash != "":
		value += "@" + p.hash
	}
	status := "branch tip"
	switch {
	case p.wt:
		status = "working tree"
	case p.view:
		status = "pinned " + itoa(p.vbehind) + " behind tip"
	case !isMR && p.behind > 0:
		status = "commit " + itoa(p.behind) + " behind tip"
	case !isMR && (ref.Branch == "" || p.hash != "" || p.name == "unset"):
		status = "commit"
	}
	return role + " " + value + " · " + status + " · click to open picker · scope " + m.displayScope()
}

// displayScope is the scope key of the loaded change list (and its comments),
// falling back to the live identity only before the first reload. Using the
// loaded scope keeps the hover footer and export header consistent with the
// comments and avoids resolving commits during render.
func (m model) displayScope() string {
	if m.rangeScope != "" {
		return m.rangeScope
	}
	return m.rangeKey()
}

// centerLines centres each line horizontally within width, without adding
// vertical padding. Empty states and other short blocks are centred with
// centerBlock so no list page parks its explanation at the top-left corner.
func centerLines(lines []string, width int) []string {
	out := make([]string, 0, len(lines))
	for _, ln := range lines {
		pad := max(0, (width-widthOf(ln))/2)
		out = append(out, spaceString(pad)+ln)
	}
	return out
}

// centerBlock pads a short block of lines with blank rows above and below,
// and centres each line horizontally. It is the shared empty-state layout
// for every page: the block sits in the middle of the region it belongs to.
func centerBlock(lines []string, width, height int) []string {
	out := make([]string, 0, height)
	top := max(0, (height-len(lines))/2)
	for i := 0; i < top; i++ {
		out = append(out, "")
	}
	out = append(out, centerLines(lines, width)...)
	for len(out) < height {
		out = append(out, "")
	}
	return out[:height]
}
