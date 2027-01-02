package ui

import "strings"

// emptyStateBlock renders a page's empty state as three visual levels:
//   - a bold headline in headColor (the accent colour for ordinary states,
//     the error colour for failures),
//   - a dim explanation of why the page is empty,
//   - a faint action row whose keycaps are bold body text and whose
//     descriptions are faint, separated by " · ".
//
// The plain text is byte-for-byte the head, detail and actions strings, so
// tests and users keep the same copy and key names. Every line is clipped to
// width so narrow terminals never overflow; no extra rows are added, keeping
// the block height and centring contract of the pages that use it.
func (m model) emptyStateBlock(headColor, head, detail, actions string, width int) []string {
	lines := make([]string, 0, 3)
	if head != "" {
		lines = append(lines, trimWidth(bold(fg(headColor, head)), width))
	}
	if detail != "" {
		lines = append(lines, trimWidth(fg(m.theme.Dim, detail), width))
	}
	if actions != "" {
		lines = append(lines, trimWidth(m.emptyStateActions(actions), width))
	}
	return lines
}

// emptyStateLines renders an ordinary empty state with the accent headline.
func (m model) emptyStateLines(head, detail, actions string, width int) []string {
	return m.emptyStateBlock(m.theme.Accent, head, detail, actions, width)
}

// emptyStateErrorLines renders a failure block with the error headline
// colour while keeping the same title / reason / action hierarchy.
func (m model) emptyStateErrorLines(head, detail, actions string, width int) []string {
	return m.emptyStateBlock(m.theme.Deleted, head, detail, actions, width)
}

// emptyStateActions styles a "key desc · key desc" action row: each token is
// split at its first space, the key is bold body text and the rest is faint.
// The separator stays faint. Tokens without a space render as a bare keycap.
func (m model) emptyStateActions(actions string) string {
	tokens := strings.Split(actions, " · ")
	var b strings.Builder
	b.Grow(len(actions) + len(tokens)*24)
	for i, tok := range tokens {
		if i > 0 {
			writeFg(&b, m.theme.Faint, " · ")
		}
		key, desc := tok, ""
		if sp := strings.IndexByte(tok, ' '); sp >= 0 {
			key, desc = tok[:sp], tok[sp+1:]
		}
		// "type ..." is the prompt hint used by every filter input: the word
		// is a placeholder, not a keycap, so it stays faint like the rest.
		if key == "type" {
			writeFg(&b, m.theme.Faint, tok)
			continue
		}
		b.WriteString(bold(fg(m.theme.Body, key)))
		if desc != "" {
			b.WriteByte(' ')
			writeFg(&b, m.theme.Faint, desc)
		}
	}
	return b.String()
}

// emptyStateWrappedActions is the wrapping form of emptyStateActions used by
// the help no-match block. Each token is wrapped on its own (plain text
// first, then styled), and tokens are separated by a faint " · " that fits on
// the current row (or leads the next row) whenever the width allows. Every
// token's keycap stays bold body text and its description faint, including
// when a narrow width splits the keycap across rows.
func (m model) emptyStateWrappedActions(actions string, width int) []string {
	if width < 1 {
		width = 1
	}
	const sepW = 3 // " · "
	sep := fg(m.theme.Faint, " · ")
	var out []string
	cur := ""
	curW := 0
	flush := func() {
		if cur != "" {
			out = append(out, cur)
			cur, curW = "", 0
		}
	}
	for ti, tok := range strings.Split(actions, " · ") {
		key := tok
		if sp := strings.IndexByte(tok, ' '); sp >= 0 {
			key = tok[:sp]
		}
		keyRunes := len([]rune(key))
		if key == "type" {
			// Faint placeholder word, not a keycap.
			keyRunes = 0
		}
		pieces := wrapTextLines(tok, width)
		pos := 0
		pendingSep := ti > 0
		for i, piece := range pieces {
			pieceRunes := []rune(piece)
			var styled strings.Builder
			keyLen := min(len(pieceRunes), max(0, keyRunes-pos))
			if keyLen > 0 {
				styled.WriteString(bold(fg(m.theme.Body, string(pieceRunes[:keyLen]))))
			}
			if rest := string(pieceRunes[keyLen:]); strings.TrimSpace(rest) != "" {
				if keyLen > 0 {
					styled.WriteByte(' ')
					rest = strings.TrimLeft(rest, " ")
				}
				writeFg(&styled, m.theme.Faint, rest)
			}
			pieceW := vw(piece)
			if i > 0 {
				flush()
			}
			if pendingSep && i == 0 {
				pendingSep = false
				if cur != "" {
					switch {
					case curW+sepW+pieceW <= width:
						cur += sep
						curW += sepW
					case curW+sepW <= width:
						// Separator trails the previous row.
						cur += sep
						flush()
					default:
						flush()
						if sepW+pieceW <= width {
							cur += sep
							curW += sepW
						}
					}
				} else if sepW+pieceW <= width {
					// Separator leads the new row.
					cur += sep
					curW += sepW
				}
			}
			cur += styled.String()
			curW += pieceW
			if i < len(pieces)-1 {
				flush()
			}
			pos += len(pieceRunes)
		}
	}
	flush()
	return out
}
