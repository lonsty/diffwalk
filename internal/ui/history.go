package ui

// histLimit caps the per-input query history kept for one session.
const histLimit = 50

// histBrowse is one text input's Up/Down history cursor: entries are the
// committed queries (oldest first, newest last), idx == len(entries) means the
// user is typing the draft rather than browsing, and draft holds the text
// that was in the input when browsing began.
type histBrowse struct {
	entries []string
	idx     int    // current entry while browsing; len(entries) when not browsing
	draft   string // text saved when browsing started
}

// push records a committed query: blank input and a repeat of the newest
// entry are ignored; the oldest entry is dropped beyond histLimit; browsing
// ends.
func (h *histBrowse) push(q string) {
	if q == "" {
		h.reset()
		return
	}
	if len(h.entries) == 0 || h.entries[len(h.entries)-1] != q {
		h.entries = append(h.entries, q)
		if len(h.entries) > histLimit {
			h.entries = h.entries[len(h.entries)-histLimit:]
		}
	}
	h.reset()
}

func (h *histBrowse) reset() {
	h.idx = len(h.entries)
	h.draft = ""
}

// browsing reports whether the cursor is on a history entry (as opposed to
// the live draft).
func (h *histBrowse) browsing() bool { return h.idx < len(h.entries) }

// up moves to an older entry (or the newest entry on the first press, saving
// cur as the draft). When the text was edited since the last browse step,
// cur becomes the new draft and browsing restarts from the newest entry.
func (h *histBrowse) up(cur string) (string, bool) {
	if len(h.entries) == 0 {
		return cur, false
	}
	if !h.browsing() || h.entries[h.idx] != cur {
		h.draft = cur
		h.idx = len(h.entries) - 1
	} else if h.idx > 0 {
		h.idx--
	}
	next := h.entries[h.idx]
	return next, next != cur
}

// down moves to a newer entry; past the newest entry it restores the draft
// and ends browsing.
func (h *histBrowse) down(cur string) (string, bool) {
	if len(h.entries) == 0 || !h.browsing() {
		return cur, false
	}
	if h.idx+1 < len(h.entries) {
		h.idx++
		next := h.entries[h.idx]
		return next, next != cur
	}
	next := h.draft
	h.reset()
	return next, next != cur
}

// historyBrowse returns the history cursor for a text input kind, or nil for
// inputs that do not keep history (the line-number jump does not).
func (m model) historyBrowse(kind textInputKind) *histBrowse {
	if kind == inputNone || kind == inputDiffJump {
		return nil
	}
	if m.hist == nil {
		return nil
	}
	return m.hist[kind]
}

// historyFor returns the history cursor for kind, creating it on the model
// map (callers hold *model).
func (m *model) historyFor(kind textInputKind) *histBrowse {
	if kind == inputNone || kind == inputDiffJump {
		return nil
	}
	if m.hist == nil {
		m.hist = map[textInputKind]*histBrowse{}
	}
	h := m.hist[kind]
	if h == nil {
		h = &histBrowse{}
		m.hist[kind] = h
	}
	return h
}
