package ui

// Modal precedence helpers for the diff page. The editor, outdated processing
// mode and search are modal on top of the diff page; key dispatch, mouse
// dispatch, frame status and page hints all ask these helpers instead of
// repeating the same conditions.

// diffEditorOpen reports whether the inline comment editor is consuming
// input on the diff page.
func (m model) diffEditorOpen() bool { return m.cur == pageDiff && m.editor.open }

// commentsEditorOpen reports whether the inline reply editor is consuming
// input on the comments overview page.
func (m model) commentsEditorOpen() bool { return m.cur == pageComments && m.editor.open }

// diffOutdatedActive reports whether the outdated processing mode is modal on
// the diff page (help overlay stays above it).
func (m model) diffOutdatedActive() bool {
	return m.cur == pageDiff && m.reattachID != "" && !m.showHelp
}

// diffSearching reports whether the diff search input is active.
func (m model) diffSearching() bool { return m.cur == pageDiff && m.searchMode }

// diffShowing reports whether a diff file is currently loaded or loading.
func (m model) diffShowing() bool { return m.cur == pageDiff && m.diffPath != "" }

// modalKind is the modal layer that owns keyboard input right now. The order
// below is the precedence order: a higher-kind modal wins when several
// conditions hold at once.
type modalKind int

const (
	modalNone      modalKind = iota
	modalHeader              // inline input for an editable header quick action
	modalTextInput           // page text input (tree filter, diff search, picker search)
	modalHelp                // help overlay
	modalOutdated            // diff page outdated-comment processing mode
	modalConfirm             // destructive action waiting for a second confirming key
	modalEditor              // diff page inline comment editor (incl. discard confirm)
)

// activeModal resolves the single modal layer that owns keyboard input. Key
// dispatch, raw-key dispatch and the confirmation/outdated helpers all ask
// this instead of re-testing the same flags in each place.
func (m model) activeModal() modalKind {
	switch {
	case m.diffEditorOpen(), m.commentsEditorOpen():
		return modalEditor
	case m.pendingConfirm != confirmNone:
		return modalConfirm
	case m.diffOutdatedActive():
		return modalOutdated
	case m.showHelp:
		return modalHelp
	case m.textInputActive():
		return modalTextInput
	case m.hdr != headerIdle:
		return modalHeader
	}
	return modalNone
}

// pointerModal resolves the modal layer that owns mouse events. Only the
// diff-page editor and outdated mode block pointer events from reaching the
// header and page; the help overlay and header input still use the normal
// mouse path (wheel scrolling, header clicks).
func (m model) pointerModal() modalKind {
	switch {
	case m.diffEditorOpen(), m.commentsEditorOpen():
		return modalEditor
	case m.diffOutdatedActive():
		return modalOutdated
	}
	return modalNone
}
