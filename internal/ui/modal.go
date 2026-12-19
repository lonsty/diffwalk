package ui

// Modal precedence helpers for the diff page. The editor, outdated processing
// mode and search are modal on top of the diff page; key dispatch, mouse
// dispatch, frame status and page hints all ask these helpers instead of
// repeating the same conditions.

// diffEditorOpen reports whether the inline comment editor is consuming
// input on the diff page.
func (m model) diffEditorOpen() bool { return m.cur == pageDiff && m.editor.open }

// diffOutdatedActive reports whether the outdated processing mode is modal on
// the diff page (help overlay stays above it).
func (m model) diffOutdatedActive() bool {
	return m.cur == pageDiff && m.reattachID != "" && !m.showHelp
}

// diffSearching reports whether the diff search input is active.
func (m model) diffSearching() bool { return m.cur == pageDiff && m.searchMode }

// diffShowing reports whether a diff file is currently loaded or loading.
func (m model) diffShowing() bool { return m.cur == pageDiff && m.diffPath != "" }
