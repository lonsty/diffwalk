package ui

import (
	"errors"
	"io"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
	"github.com/lonsty/diffwalk/internal/store"
)

type page int

const (
	pageTree page = iota
	pageDiff
	pagePicker
	pageRepo
	pageClaude
	pageComments
)

// Which end of the comparison the picker edits.
type pickTarget int

const (
	editBase pickTarget = iota
	editHead
)

// ---------- async messages ----------

type diffLoadedMsg struct {
	path        string
	full        bool
	gen         int
	raw         string
	text        []string
	outdated    map[string]map[string]bool
	fingerprint string
	// opened marks a diff load triggered by opening a file (openDiff) rather
	// than a refresh (r / f / rerender). Only an opened load may auto-mark an
	// unreviewed file as reviewed; refreshes only invalidate changed marks.
	opened bool
	// scope is the comparison range the load was started for. A result whose
	// scope no longer matches the model's range is dropped.
	scope string
	err   error
}

// diffFileSearchMsg carries the head-side full file lines read for the diff
// search fallback. key identifies the file (head rev + path) and gen the
// fetch; a result whose gen, key or scope no longer matches is dropped.
type diffFileSearchMsg struct {
	key   string
	gen   int
	scope string
	lines []string
	ok    bool
}

type reloadMsg struct {
	gen          int
	files        []diff.FileEntry
	base         git.Ref
	head         git.Ref
	scope        string
	baseCommit   string
	headBranch   string
	headBranchOK bool
	baseBefore   string // recorded baseline before this load; "" when unknown
	comments     map[string]map[string]Comment
	outdated     map[string]map[string]bool
	fingerprints map[string]string
	anchorBlobs  comment.AnchorBlobs
	storedMarks  map[string]bool
	bookmarks    map[string]map[string]bool
	status       git.RepoStatus
	statusOK     bool
	// hiddenWS holds the changed files the ignore-whitespace view hid (full
	// change set minus the listed files); nil when the view is off.
	hiddenWS map[string]bool
	err      error
}

// fetchMsg reports the outcome of an explicit R-key fetch.
type fetchMsg struct {
	gen int
	err error
}

// reviewedFilter selects which files the tree shows by review state (or by
// comment presence: filterWithComments keeps files with any comment,
// filterOutdated keeps files with at least one outdated comment,
// filterBookmarked keeps files with at least one bookmark of the scope).
type reviewedFilter int

const (
	filterAll reviewedFilter = iota
	filterUnreviewed
	filterReviewed
	filterWithComments
	filterOutdated
	filterBookmarked
)

// next cycles all -> unreviewed -> reviewed -> commented -> outdated ->
// bookmarked -> all; dir -1 reverses the order.
func (f reviewedFilter) next(dir int) reviewedFilter {
	if dir < 0 {
		switch f {
		case filterAll:
			return filterBookmarked
		case filterBookmarked:
			return filterOutdated
		case filterOutdated:
			return filterWithComments
		case filterWithComments:
			return filterReviewed
		case filterReviewed:
			return filterUnreviewed
		default:
			return filterAll
		}
	}
	switch f {
	case filterAll:
		return filterUnreviewed
	case filterUnreviewed:
		return filterReviewed
	case filterReviewed:
		return filterWithComments
	case filterWithComments:
		return filterOutdated
	case filterOutdated:
		return filterBookmarked
	default:
		return filterAll
	}
}

func (f reviewedFilter) label() string {
	switch f {
	case filterUnreviewed:
		return "unreviewed"
	case filterReviewed:
		return "reviewed"
	case filterWithComments:
		return "commented"
	case filterOutdated:
		return "outdated"
	case filterBookmarked:
		return "bookmarked"
	}
	return "all"
}

// changeListState is the change list and refs feature unit: comparison ends
// and mode, fingerprints/scope, HEAD snapshot, repository status, the quick
// bar, changed files/tree/rows, tree cursor and scroll, low-attention rules
// and reload/fetch generations.
type changeListState struct {
	base         git.Ref             // what we diff from
	head         git.Ref             // what we diff to (zero value = working tree)
	compare      git.CompareMode     // two-dot (direct) or three-dot (merge-base to head)
	fingerprints map[string]string   // path -> "base:head" content fingerprint, computed in batch on load
	rangeScope   string              // review identity key of the currently loaded change list
	baseCommit   string              // resolved baseline commit of the loaded comparison
	anchorBlobs  comment.AnchorBlobs // head/baseline blob hashes for the loaded change set
	savedMarks   map[string]bool     // paths restored from the store for the current scope (for diffed saves)
	headInfo     git.HeadInfo        // one-shot HEAD snapshot taken by refreshQuickPicks
	status       git.RepoStatus      // repository status summary for the tree root line
	statusOK     bool                // status was read successfully (Err false)
	quick        []quickPick         // shared quick-bar entries, recomputed on reload
	lastN        int                 // n for the "last n" quick button, default 1
	files        []diff.FileEntry
	maxChange    int // largest Added+Deleted across all files (incl. hidden low-attention), for the diff bar scale
	tree         []*diff.TreeNode
	rows         []diff.Row
	cursor       int
	offset       int
	showAll      bool
	revFilter    reviewedFilter    // tree filter: all / unreviewed / reviewed / commented / outdated / bookmarked
	filterMode   bool              // tree path filter input is active
	filter       string            // tree path filter query (case-insensitive substring)
	filterCursor int               // rune cursor in the tree filter input
	lowerPaths   map[string]string // path -> lowercase, cached for filter matching
	iconCache    map[string]string // path -> icon rendered when icons are on
	// baseTree is the full (unfiltered) tree skeleton cached across rebuilds;
	// baseTreeKey is its fingerprint over m.files' paths and baseTreeHead is
	// the address of m.files[0] when the skeleton was built, so a replaced
	// file list (reload, test mutation or new backing array) invalidates it.
	baseTree     []*diff.TreeNode
	baseTreeKey  uint64
	baseTreeHead *diff.FileEntry
	baseTreeSort diff.SortOrder    // sort order the base skeleton was built with
	treeSort     diff.SortOrder    // tree sibling sort mode (name / changes / status / low / reviewed / unreviewed)
	ignore       *diff.IgnoreRules // low-attention rules loaded from the global ignore config
	ignoreErr    string            // last ignore config load error (shown on the tree page)
	listErr      string            // the change list failed to load; shown on the tree
	reloadGen    int
	reloading    bool
	fetching     bool   // an explicit R-key fetch is running
	fetchErr     string // last fetch failure, shown in the status bar
	fetchGen     int    // guards against stale fetch results
	// filterAnchor is the tree row the cursor was on when the path filter
	// started; clearing the filter restores the cursor there.
	filterAnchorPath string
	filterAnchorRow  int
	filterAnchorOK   bool
	// collapsedDirs remembers folded tree directories by path so rebuilding
	// the tree (filter typing/clearing, low-attention toggle, reload) keeps
	// them folded; a directory hidden by a filter stays remembered.
	collapsedDirs map[string]bool
	// rangeKeyCache memoizes rangeKey() keyed on every input it depends on, so
	// rendering, hover, comment writes and mark persistence reuse one result
	// instead of spawning rev-parse per call. It is a shared pointer because
	// model is copied by value in Update/View; a fresh model gets its own cache.
	rangeKeyCache *rangeKeyCacheEntry
}

// rangeKeyCacheEntry holds the last computed range key and the inputs it was
// derived from. valid is false until the first computation.
type rangeKeyCacheEntry struct {
	valid      bool
	repo       *git.Repository
	compare    git.CompareMode
	base       git.Ref
	head       git.Ref
	headBranch string
	key        string
}

// headerState is the transient header interaction state: the inline edit
// mode for a quick action and the digits typed into it.
type headerState struct {
	hdr            headerMode // transient header interaction mode
	headerEditKey  int        // quick action key being edited in headerEditing
	quickN         string     // digits typed in headerEditing mode
	quickNSelected bool       // the edit input's value is selected (first digit overwrites it)
}

// frameState is the frame and status-bar feedback state: terminal size,
// current page, transient notice and its expiry dispatch, confirmation state
// and help overlay scroll.
type frameState struct {
	width             int
	height            int
	cur               page
	diffFromOverview  bool // diff opened from the comments overview; Esc returns there
	notice            string
	noticeGen         int
	dispatch          *statusDispatch // shared with the running program so expiry timers post back
	pendingConfirm    confirmKind     // destructive action waiting for a second press
	showHelp          bool
	helpSearching     bool   // help overlay's keymap search input is active
	helpQuery         string // help overlay search query (kept after Enter)
	helpCursor        int    // rune cursor in the help search input
	helpOff           int
	helpTotal         int                   // cached helpLines length for the current render
	helpCache         *helpLineCache        // shared across model copies; see helpLineCache
	commentsRowsCache *commentsVisibleCache // shared across model copies; see commentsVisibleCache
}

// helpLineCache memoizes the rendered help lines for one (query, width, theme)
// key so a frame that reads the help body several times (view, hint, tail,
// scroll) does not re-filter and re-wrap the keymap each time. It is a shared
// pointer because model is copied by value in Update; invalidation is by key
// comparison, not manual clearing.
type helpLineCache struct {
	valid   bool
	query   string
	width   int
	theme   Theme
	lines   []string
	noMatch bool
}

// inputState is pointer/keyboard transient input state: list click and
// double-click tracking, hover feedback and the quick-bar double-click guard.
type inputState struct {
	// listClick is the shared double-click tracker for list rows on every
	// page (tree rows, diff display rows, picker cells as row*2+col, repo and
	// claude session rows, outdated mode code rows) and is cleared together
	// with the other transient state.
	listClick clickTracker
	// hoverRow is 1-based (0 = nothing hovered), hoverCol is the picker column
	// under the pointer, hoverChip is 1 for the base chip and 2 for the
	// head chip (0 = none).
	hoverRow   int
	hoverCol   int
	hoverChip  int
	hoverQuick int // 1-based quick-bar button under the pointer, 0 = none
	// quickClick is the double-click tracker for the header quick bar,
	// independent of list rows so a click on a quick button never collides
	// with a row double-click.
	quickClick clickTracker
}

// commentState is the comment feature unit owned by the model: stored
// comments for the current range, derived outdated state, per-view folded
// state, id allocation and the export sink. Fields are embedded in model so
// m.comments and friends keep working via field promotion.
type commentState struct {
	comments         map[string]map[string]Comment // path -> comment id -> comment thread (current range)
	loadedIDs        map[string]bool               // comment ids that came from the store or were persisted this session
	outdatedComments map[string]map[string]bool    // path -> comment id -> derived outdated state
	foldedComments   map[string]bool               // path::id -> folded (view-only, current file)
	anchorIndex      map[string][]string           // anchorKey -> comment ids for anchorIndexPath (rebuilt on comment changes)
	anchorIndexPath  string                        // file the anchorIndex was built for
	cardWrapCache    *cardWrapCache                // shared comment-card wrap memo (see cardWrapCache)
	actor            store.Actor                   // identity recorded for human writes in this repository
	clipOut          io.Writer                     // OSC 52 sink; nil means os.Stdout
	commentsDir      string                        // optional override for the exported comments.md directory (tests)
	exported         string                        // last exported text (tests)
}

// outdatedState is the outdated processing mode unit: the comment being
// processed and the pre-attach preview target.
type outdatedState struct {
	reattachID   string // outdated comment being processed in the diff view
	hasPreAttach bool   // pre-attach target anchored to preAttachOld/preAttachNew
	preAttachOld int    // logical anchor of the pre-attach preview target
	preAttachNew int
}

// diffState is the diff page feature unit: the file being shown, its raw and
// rendered lines, parsed metadata, display list, cursor/viewport, whole-file
// toggle, async load generation and the double-click code row. Embedded in
// model so m.diffPath and friends keep working via field promotion.
type diffState struct {
	diffPath    string
	diffOldPath string
	diffFile    *diff.FileEntry
	diffRaw     string
	diffLines   []string
	diffPlain   []string
	// diffHasContent is precomputed on load: whether any diffPlain line is
	// non-blank and not "(no changes)". viewDiff reads it instead of
	// rescanning diffPlain every frame.
	diffHasContent bool
	diffLower      [][]rune          // lowercase runes of each diffPlain line, built on load for search
	diffMeta       []diffLineMeta    // parsed line numbers, parallel to diffLines
	diffLineText   map[string]string // anchorKey -> complete original line text from the raw diff
	diffHunks      []int
	diffRawHunks   []string // raw unified diff hunk texts, parallel to diffHunks
	diffOff        int
	diffCur        int // current line cursor (code line index)
	diffDisplay    []diffDisplay
	diffCodePos    []int // code line index -> display row index
	// diffDisplayRebuilds counts rebuildDiffDisplay calls; tests use it to
	// assert the editor rebuilds the display list at most once per keypress.
	diffDisplayRebuilds int
	diffFull            bool            // whole file vs changed hunks only
	diffFullFallback    bool            // whole-file view was entered by the search fallback (not f)
	layout              diffLayout      // diff layout: auto / unified / split
	diffIgnoreWS        bool            // diff loaded with git -w (ignore whitespace-only changes)
	hiddenWS            map[string]bool // files hidden by the ignore-whitespace view (nil when off)
	diffLoading         bool
	diffErr             string // last diff load failure, shown in the diff body and status bar
	diffOpened          bool   // the pending diff load was triggered by opening a file
	diffAutoMarkOff     bool   // an explicit v/V toggle wins over opening-load auto-marking
	jumpOpen            bool   // diff line-number jump input is active
	jumpInput           string // digits typed in the jump input
	diffHOff            int    // horizontal scroll offset in visible columns
	diffMaxW            int    // widest rendered code line width (hunk headers excluded)
	diffGen             int    // guards against stale async results
	resizeGen           int    // coalesces terminal resize events into one deferred re-render
}

// searchState is the diff page search unit: query, matches and current match.
type searchState struct {
	// hist holds each query/filter input's Up/Down history cursor for this
	// session, keyed by textInputKind (nil until the first Enter).
	hist map[textInputKind]*histBrowse
	// bookmarks holds diff-page bookmarks per file path, keyed by anchorKey.
	// They live only in memory for this session.
	bookmarks map[string]map[string]bool
	// pendingBookmark/pendingBookmarkPath are the anchor and file a bookmark
	// jump asked to land on once that file's diff load finishes (consumed in
	// applyDiffLoaded; cleared when another file is opened or the load fails).
	pendingBookmark     string
	pendingBookmarkPath string
	pendingBookmarkSet  bool
	// historyErr is the startup load error of history.json (shown once as a
	// notice on the tree page; the UI keeps running with empty history).
	historyErr error
	// historyBlocked is set when history.json has an unsupported version: the
	// file is never overwritten so a newer build's entries survive.
	historyBlocked bool
	searchMode     bool
	searchQuery    string
	searchCursor   int   // rune cursor in the diff search input
	searchHits     []int // line indices with a match
	searchIdx      int   // index into searchHits
	// searchSpans caches the match rune ranges (start,end) for every line
	// with a hit, computed once by refreshSearch so rendering never re-runs
	// lowercasing or matching scans per frame.
	searchSpans map[int][][2]int
	// Head-side full file lines fetched for the no-diff-match fallback.
	// fileSearchKey identifies the cached file ("rev\x00path"), fileSearchReady
	// marks its lines as loaded (possibly empty), fileSearchPending marks a read
	// in flight for fileSearchKey, and fileHits/fileSearchQ cache the match
	// count for the lowercased query fileSearchQ against fileSearchLower (the
	// lowercased lines built once when the read lands).
	fileSearchKey     string
	fileSearchLines   []string
	fileSearchLower   []string
	fileSearchReady   bool
	fileSearchPending bool
	fileSearchGen     int
	fileHits          int
	fileSearchQ       string
	// fallbackOnReady remembers an Enter pressed while the whole-file read
	// was still in flight: when the read lands with matches, the fallback
	// switch happens then instead of being lost.
	fallbackOnReady bool
}

type model struct {
	repo  *git.Repository
	opts  Options
	theme Theme
	store *ReviewStore

	// Feature state units are embedded so their fields are promoted: m.files,
	// m.cursor, m.notice and friends keep working, while the top-level model
	// stays a thin shell of infrastructure and component values.
	changeListState
	headerState
	frameState
	inputState
	diffState
	searchState
	commentState
	outdatedState

	editor                commentEditor // inline comment editor (independent value type)
	picker                pickerState   // ref picker page state
	rps                   repoPickerState
	claudePage            claudeState // session picker state
	commentsOverviewState             // comments overview page state
	prevPage              page        // page to return to when the session picker closes

	// repo picker mode: when diffwalk starts outside a git work tree
	startDir   string
	fromPicker bool // this single-repo model was entered from the repo picker
	quit       bool
}

// confirmKind is the action waiting for a second confirming keypress.
type confirmKind int

const (
	confirmNone confirmKind = iota
	confirmDeleteComment
	confirmDeleteComments
	confirmIgnoreConfig
)

// prompt is the confirmation text shown in the status bar while armed.
func (c confirmKind) prompt() string {
	q, key, tail := c.parts()
	if q == "" {
		return ""
	}
	return q + " " + key + " confirm · " + tail
}

// parts returns the structured confirmation prompt: the question, the key
// that confirms it and the cancel/keep-editing hint. Renderers style the
// three pieces separately instead of parsing display text.
func (c confirmKind) parts() (question, key, tail string) {
	switch c {
	case confirmDeleteComment:
		return "delete comment?", "d", "any other key cancel"
	case confirmDeleteComments:
		return "delete comments?", "d", "any other key cancel"
	case confirmIgnoreConfig:
		return "write default ignore config?", "I", "any other key cancel"
	}
	return "", "", ""
}

// danger reports whether the armed confirmation deletes user data; danger
// confirmations get the error-coloured badge and prompt, ordinary ones get
// the warning colour.
func (c confirmKind) danger() bool {
	return c == confirmDeleteComment || c == confirmDeleteComments
}

// cancelNotice is the status-bar text shown when a confirmation is cancelled.
func (c confirmKind) cancelNotice() string {
	switch c {
	case confirmDeleteComment, confirmDeleteComments:
		return "delete cancelled"
	case confirmIgnoreConfig:
		return "ignore generation cancelled"
	}
	return ""
}

// confirmKey is the key that performs the armed action.
func (c confirmKind) confirmKey() string {
	switch c {
	case confirmDeleteComment, confirmDeleteComments:
		return "d"
	case confirmIgnoreConfig:
		return "I"
	}
	return ""
}

// statusTTL is how long a temporary status message stays on screen before it
// disappears on its own.
const statusTTL = 3 * time.Second

// statusDispatch posts expiry messages back into the running tea.Program.
type statusDispatch struct {
	send func(tea.Msg)
}

// noticeExpiredMsg clears the notice it was scheduled for, unless a newer
// notice has replaced it in the meantime.
type noticeExpiredMsg struct{ gen int }

// BindStatusSender wires the running program's Send method so temporary status
// messages can expire on their own. Tests leave it unbound and deliver
// noticeExpiredMsg directly. The receiver is a value because dispatch is a
// shared pointer: every model copy (including the one stored by tea.Program)
// sees the sender.
func (m model) BindStatusSender(send func(tea.Msg)) {
	if m.dispatch != nil {
		m.dispatch.send = send
	}
}

// setNotice replaces the transient status-bar message. Setting a new message
// resets the auto-dismiss timer; clearing it invalidates any pending timer.
func (m *model) setNotice(text string) {
	m.notice = text
	m.noticeGen++
	if text == "" || m.dispatch == nil || m.dispatch.send == nil {
		return
	}
	gen := m.noticeGen
	send := m.dispatch.send
	time.AfterFunc(statusTTL, func() { send(noticeExpiredMsg{gen: gen}) })
}

// New builds the TUI model for a repository and initial base ref.
func New(repo *git.Repository, base string, opts Options) (model, error) {
	if opts.Theme.Name == "" {
		opts.Theme = DefaultOptions().Theme
	}
	m := model{
		repo:              repo,
		opts:              opts,
		theme:             opts.Theme,
		base:              git.Ref{Branch: base},
		compare:           opts.Compare,
		store:             NewReviewStore(repo),
		commentState:      commentState{actor: store.Actor{Name: repo.UserIdentity(), Source: comment.SourceHuman}, cardWrapCache: &cardWrapCache{}},
		dispatch:          &statusDispatch{},
		helpCache:         &helpLineCache{},
		rangeKeyCache:     &rangeKeyCacheEntry{},
		commentsRowsCache: &commentsVisibleCache{},
	}
	m.lastN = 1
	m.layout = opts.Layout
	m.diffIgnoreWS = opts.IgnoreWhitespace
	// Restore persisted query history; a corrupt file never blocks startup,
	// it just means no history plus a startup notice.
	hist, histErr := loadHistory()
	m.hist = hist
	m.historyErr = histErr
	m.historyBlocked = errors.Is(histErr, errHistoryVersion)
	m.loadIgnore()
	if err := m.reload(); err != nil {
		return model{}, err
	}
	m.warnStoreUnavailable()
	m.warnHistoryUnreadable()
	return m, nil
}

// warnHistoryUnreadable sets a startup notice when history.json could not be
// read or parsed, so browsing keys silently having no history is explained.
func (m *model) warnHistoryUnreadable() {
	if m.historyErr == nil {
		return
	}
	// A store-unavailable notice (blocked data directory) takes precedence:
	// it explains both the missing database and the unreadable history file.
	if strings.HasPrefix(m.notice, "comment store unavailable") {
		return
	}
	m.setNotice("history: " + m.historyErr.Error())
}

// SetHead sets the comparison head (a ref; empty means the working tree).
func (m *model) SetHead(ref string) {
	m.head = git.Ref{Branch: ref}
}

// SetCompare sets the comparison mode.
func (m *model) SetCompare(mode git.CompareMode) {
	m.compare = mode
}

// Reload re-reads the change list synchronously.
func (m *model) Reload() error {
	return m.reload()
}

// reload re-reads the change list for the current refs, keeping review marks
// and restoring persisted ones.
// loadIgnore loads the global low-attention ignore rules. A missing config
// means the built-in defaults; an unreadable one also keeps the defaults and
// is reported on the tree page.
func (m *model) loadIgnore() {
	repoDir := ""
	if m.repo != nil {
		repoDir = m.repo.Dir
	}
	rules, err := diff.LoadEffectiveIgnoreRules(diff.IgnoreConfigPath(), repoDir)
	m.ignore = rules
	if err != nil {
		m.ignoreErr = err.Error()
	} else {
		m.ignoreErr = ""
	}
}

// reloadInput captures everything one change-list reload needs. The same
// pipeline (reloadResult) runs for the synchronous startup/Reload path and
// the asynchronous reload command, so review-mark carry-over, fingerprinting,
// comment loading and outdated computation have a single implementation.
type reloadInput struct {
	repo            *git.Repository
	store           *ReviewStore
	mode            git.CompareMode
	base            git.Ref
	head            git.Ref
	headBranch      string // checked-out branch ("" when detached)
	headBranchKnown bool   // headBranch was read (an empty value means detached)
	match           func(string) bool
	ignoreWS        bool
	oldScope        string
	oldFps          map[string]string
	oldMarked       map[string]bool
}

type reloadResult struct {
	files        []diff.FileEntry
	base         git.Ref
	head         git.Ref
	scope        string
	baseCommit   string
	headBranch   string
	headBranchOK bool
	baseBefore   string // recorded baseline before this load; "" when unknown
	comments     map[string]map[string]Comment
	outdated     map[string]map[string]bool
	fingerprints map[string]string
	anchorBlobs  comment.AnchorBlobs
	storedMarks  map[string]bool
	bookmarks    map[string]map[string]bool
	status       git.RepoStatus
	statusOK     bool
	// hiddenWS holds the changed files the ignore-whitespace view hid (full
	// change set minus the listed files); nil when the view is off.
	hiddenWS map[string]bool
	err      error
}

// performReload runs the change-list pipeline: list changed files, resolve
// refs, read the repo status, fingerprint files, carry over or load review
// marks and comments, and compute outdated comment state.
func performReload(in reloadInput) reloadResult {
	// Resolve the comparison range once: three-dot needs the merge-base for
	// both the change list and the baseline commit, so ask git for it once.
	var rng []string
	var mergeBase string
	var err error
	if in.mode == git.CompareThreeDot && in.base.Rev() != "" {
		if mergeBase, err = in.repo.MergeBase(in.base.Rev(), in.head.Rev()); err != nil {
			return reloadResult{err: err}
		}
		if in.head.Rev() == "" {
			rng = []string{mergeBase}
		} else {
			rng = []string{mergeBase, in.head.Rev()}
		}
	} else {
		rng, err = in.repo.DiffRange(in.mode, in.base.Rev(), in.head.Rev())
		if err != nil {
			return reloadResult{err: err}
		}
	}
	files, err := in.repo.ListChangedRangeOpts(rng, in.head.Rev(), in.match, in.ignoreWS)
	if err != nil {
		return reloadResult{err: err}
	}
	// Outdated state is derived against the full change set even while the
	// ignore-whitespace view hides whitespace-only files: toggling the view
	// must not flip comments on those files to outdated (and back).
	outdatedFiles := files
	var hiddenWS map[string]bool
	if in.ignoreWS {
		if full, ferr := in.repo.ListChangedRangeOpts(rng, in.head.Rev(), in.match, false); ferr == nil {
			outdatedFiles = full
			// Non-nil records that the full change set was listed, so an empty
			// tree can tell "nothing changed" from "could not count hidden files".
			hiddenWS = map[string]bool{}
			listed := make(map[string]bool, len(files))
			for i := range files {
				listed[files[i].Path] = true
			}
			for i := range full {
				if !listed[full[i].Path] {
					hiddenWS[full[i].Path] = true
				}
			}
		}
	}
	base := in.base.Resolved(in.repo)
	head := in.head.Resolved(in.repo)
	st := git.StatusSummary(in.repo.Dir)
	headBranch := in.headBranch
	if !in.headBranchKnown {
		headBranch = in.repo.HeadBranchName()
	}
	scope, _ := reviewIdentity(in.repo, in.mode, base, head, headBranch)
	var baseCommit string
	if mergeBase != "" {
		baseCommit = mergeBase
	} else {
		baseCommit = reviewBaselineCommit(in.repo, in.mode, base, head)
	}
	baseBefore := ""
	if in.store != nil {
		baseBefore = in.store.MetaBase(scope)
	}
	// Fingerprints, marks and outdated state all use the full change set:
	// reviewed marks and comment state on whitespace-only files must survive
	// the view toggle.
	fpFiles := outdatedFiles
	paths := make([]string, 0, len(fpFiles))
	for i := range fpFiles {
		paths = append(paths, fpFiles[i].Path)
	}
	fps, blobs := fingerprintsAndBlobs(in.repo, baseCommit, head, fpFiles)
	sameRange := in.oldScope != "" && in.oldScope == scope
	reviewed := map[string]bool{}
	for p := range in.oldMarked {
		if sameRange && in.oldFps[p] != "" && in.oldFps[p] == fps[p] {
			reviewed[p] = true
		}
	}
	var comments map[string]map[string]Comment
	storedMarks := map[string]bool{}
	var bookmarks map[string]map[string]bool
	if in.store != nil {
		storedMarks = in.store.Load(scope, paths, fps)
		for p := range storedMarks {
			reviewed[p] = true
		}
		comments = in.store.LoadComments(scope)
		bookmarks = in.store.LoadBookmarks(scope)
	}
	for i := range files {
		files[i].Reviewed = reviewed[files[i].Path]
	}
	// Anchor blobs come from the same pass as the fingerprints (outdatedFiles).
	outdated := comment.ComputeOutdated(in.repo, baseCommit, head, outdatedFiles, blobs, comments)
	return reloadResult{
		files: files, base: base, head: head, scope: scope,
		baseCommit: baseCommit, headBranch: headBranch, headBranchOK: true, baseBefore: baseBefore,
		comments: comments, outdated: outdated, fingerprints: fps, anchorBlobs: blobs,
		storedMarks: storedMarks, bookmarks: bookmarks,
		status: st, statusOK: !st.Err,
		hiddenWS: hiddenWS,
	}
}

// reloadSnapshot builds the reloadInput from the model's current state.
func (m *model) reloadInput() reloadInput {
	oldMarked := map[string]bool{}
	oldFps := map[string]string{}
	for _, f := range m.files {
		if f.Reviewed {
			oldMarked[f.Path] = true
			oldFps[f.Path] = m.fingerprints[f.Path]
		}
	}
	headBranch := ""
	headBranchKnown := false
	if m.repo != nil {
		// Read the checked-out branch fresh on every reload: reusing the
		// previous reload's snapshot would miss an external git checkout. The
		// result is threaded through performReload into the quick pick refresh
		// so the branch is still asked of git only once per reload.
		headBranch, headBranchKnown = m.repo.HeadBranchName(), true
	}
	return reloadInput{
		repo: m.repo, store: m.store, mode: m.compare,
		base: m.base, head: m.head, headBranch: headBranch,
		headBranchKnown: headBranchKnown,
		match:           m.ignore.Match,
		ignoreWS:        m.diffIgnoreWS,
		oldScope:        m.rangeScope, oldFps: oldFps, oldMarked: oldMarked,
	}
}

// applyReloadResult installs a completed reload into the model (the shared
// tail of the synchronous and asynchronous reload paths).
func (m *model) applyReloadResult(res reloadResult) {
	m.files = res.files
	m.hiddenWS = res.hiddenWS
	m.maxChange = maxChangeOf(res.files)
	m.base, m.head = res.base, res.head
	m.rangeScope = res.scope
	m.baseCommit = res.baseCommit
	m.anchorBlobs = res.anchorBlobs
	m.fingerprints = res.fingerprints
	m.savedMarks = res.storedMarks
	// Bookmarks come from the scope's stored rows when the store is
	// available; with a nil or unavailable store keep (or merge) whatever the
	// session already holds in memory.
	if m.store != nil && m.store.Available() {
		if res.bookmarks != nil {
			m.bookmarks = res.bookmarks
		} else {
			m.bookmarks = nil
		}
	} else if res.bookmarks != nil {
		if m.bookmarks == nil {
			m.bookmarks = map[string]map[string]bool{}
		}
		for path, byAnchor := range res.bookmarks {
			if m.bookmarks[path] == nil {
				m.bookmarks[path] = map[string]bool{}
			}
			for key := range byAnchor {
				m.bookmarks[path][key] = true
			}
		}
	}
	if res.statusOK {
		m.status, m.statusOK = res.status, true
	}
	// When the comment store is unavailable, reloads see no stored comments;
	// keep the session-only comments already in memory.
	prevComments := m.comments
	prevLoaded := m.loadedIDs
	if res.comments != nil {
		m.comments = res.comments
		m.loadedIDs = commentIDSet(res.comments)
	} else {
		m.comments = nil
		m.loadedIDs = nil
	}
	m.invalidateCommentsCache()
	if m.store != nil && !m.store.Available() {
		merged := map[string]map[string]Comment{}
		for path, byID := range prevComments {
			merged[path] = byID
		}
		for path, byID := range res.comments {
			if merged[path] == nil {
				merged[path] = map[string]Comment{}
			}
			for id, c := range byID {
				merged[path][id] = c
			}
		}
		m.comments = merged
		if prevLoaded != nil {
			m.loadedIDs = prevLoaded
		}
	}
	m.maxChange = maxChangeOf(res.files)
	m.listErr = ""
	m.invalidateAnchorIndex()
	m.invalidateCommentsCache()
	// Record the baseline for this entry so the next load only reports a move
	// when the baseline actually advanced.
	if m.store != nil && res.scope != "" && res.baseCommit != "" {
		m.store.RecordBase(res.scope, res.baseCommit)
	}
	m.rebuild()
	m.refreshQuickPicksWithBranch(res.headBranch, res.headBranchOK)
}

// baseMovedNotice renders the baseline-advance notice, combining the existing
// newly-outdated notice when one is present. It returns "" when the baseline
// did not move.
func baseMovedNotice(before, after string, rechecked int, outdatedNotice string) string {
	if before == "" || after == "" || before == after {
		return outdatedNotice
	}
	short := func(h string) string {
		if len(h) > 8 {
			return h[:8]
		}
		return h
	}
	noun := "comments"
	if rechecked == 1 {
		noun = "comment"
	}
	msg := "base moved " + short(before) + ".." + short(after) + " · " + itoa(rechecked) + " " + noun + " rechecked"
	if outdatedNotice != "" {
		msg += " · " + outdatedNotice
	}
	return msg
}

// commentTotal counts every comment in the current entry.
func commentTotal(comments map[string]map[string]Comment) int {
	n := 0
	for _, byFile := range comments {
		n += len(byFile)
	}
	return n
}

func (m *model) reload() error {
	res := performReload(m.reloadInput())
	if res.err != nil {
		return res.err
	}
	m.applyReloadResult(res)
	if !res.statusOK {
		m.status, m.statusOK = git.RepoStatus{}, false
	}
	m.outdatedComments = res.outdated
	m.invalidateCommentsCache()
	// applyReloadResult rebuilt the tree with the previous snapshot; rebuild
	// again for the fresh outdated state so the outdated filter's rows match.
	m.rebuildIfCommentedFilter()
	// Startup/synchronous reload has no prior outdated snapshot to compare
	// against, so it reports only a baseline move, never "newly outdated".
	if notice := baseMovedNotice(res.baseBefore, res.baseCommit, commentTotal(res.comments), ""); notice != "" {
		m.setNotice(notice)
	}
	return nil
}

// maxChangeOf returns the largest line-change total (added+deleted) in the
// whole change set, including hidden low-attention files, so toggling "a" or
// scrolling does not change any row's diff bar width. The result is cached on
// the model at load time and never recomputed while rendering.
func maxChangeOf(files []diff.FileEntry) int {
	max := 0
	for i := range files {
		if files[i].IsBinary {
			continue
		}
		if t := files[i].Added + files[i].Deleted; t > max {
			max = t
		}
	}
	return max
}

// rebuild filters by showAll and the path filter, then rebuilds the tree and
// its annotations. Directory fold state is remembered by path across rebuilds
// (BuildTree constructs every directory expanded), and directories hidden by
// the current filter keep their remembered state for when they reappear.
// filesTreeKey fingerprints the tree-defining part of m.files: the number of
// files, every path and the sort-relevant fields (status, Added, Deleted)
// (FNV-1a). Pointer identity of the backing array is checked separately
// through baseTreeHead.
func filesTreeKey(files []diff.FileEntry) uint64 {
	h := uint64(14695981039346656037)
	mix := func(b byte) {
		h ^= uint64(b)
		h *= 1099511628211
	}
	mixInt := func(v int) {
		for k := 0; k < 8; k++ {
			mix(byte(v >> (8 * k)))
		}
	}
	for i := range files {
		p := files[i].Path
		mixInt(len(p))
		for j := 0; j < len(p); j++ {
			mix(p[j])
		}
		mix(byte(files[i].Status))
		mixInt(files[i].Added)
		mixInt(files[i].Deleted)
	}
	mixInt(len(files))
	return h
}

func (m *model) rebuild() {
	if m.collapsedDirs == nil {
		m.collapsedDirs = map[string]bool{}
	}
	var walk func([]*diff.TreeNode)
	walk = func(ns []*diff.TreeNode) {
		for _, n := range ns {
			if !n.IsDir {
				continue
			}
			if n.Expanded {
				delete(m.collapsedDirs, n.Path)
			} else {
				m.collapsedDirs[n.Path] = true
			}
			walk(n.Children)
		}
	}
	walk(m.tree)

	terms := queryTerms(m.filter)
	if len(m.lowerPaths) != len(m.files) {
		// Rebuild the lowercase-path cache when the change list changed or a
		// model was built without a load; repeated filter keystrokes then skip
		// re-lowercasing every path.
		m.lowerPaths = make(map[string]string, len(m.files))
		for _, f := range m.files {
			m.lowerPaths[f.Path] = strings.ToLower(f.Path)
		}
	}
	if len(m.iconCache) != len(m.files) {
		// Icons depend only on the path (and are only drawn when icons are
		// enabled), so cache the enabled-state icon and let rendering decide
		// whether to show it.
		m.iconCache = make(map[string]string, len(m.files))
		for _, f := range m.files {
			m.iconCache[f.Path] = iconFor(f.Path, true)
		}
	}
	key := filesTreeKey(m.files)
	var head *diff.FileEntry
	if len(m.files) > 0 {
		head = &m.files[0]
	}
	if (len(m.baseTree) == 0 && len(m.files) > 0) || key != m.baseTreeKey || head != m.baseTreeHead || m.baseTreeSort != m.treeSort {
		// The file list itself changed (reload or a test mutating paths), or
		// the sort mode changed: rebuild the full skeleton once; later
		// filter/toggle rebuilds prune this skeleton instead of re-allocating
		// every file node.
		m.baseTree = diff.SortTreeRecursive(diff.BuildTree(m.files), m.treeSort)
		m.baseTreeKey = key
		m.baseTreeHead = head
		m.baseTreeSort = m.treeSort
	}
	keep := func(f *diff.FileEntry) bool {
		if !m.showAll && f.LowAttention {
			return false
		}
		switch m.revFilter {
		case filterUnreviewed:
			if f.Reviewed {
				return false
			}
		case filterReviewed:
			if !f.Reviewed {
				return false
			}
		case filterWithComments:
			if m.fileCommentCounts(f.Path).Total() == 0 {
				return false
			}
		case filterOutdated:
			if m.fileCommentCounts(f.Path).Outdated == 0 {
				return false
			}
		case filterBookmarked:
			if m.fileBookmarkCount(f.Path) == 0 {
				return false
			}
		}
		if len(terms) > 0 {
			lp, ok := m.lowerPaths[f.Path]
			if !ok {
				lp = strings.ToLower(f.Path)
				m.lowerPaths[f.Path] = lp
			}
			if !matchesQueryTerms(lp, terms) {
				return false
			}
		}
		return true
	}
	m.tree = diff.PruneTree(m.baseTree, keep)
	walk = func(ns []*diff.TreeNode) {
		for _, n := range ns {
			if !n.IsDir {
				continue
			}
			if m.collapsedDirs[n.Path] {
				n.Expanded = false
			}
			walk(n.Children)
		}
	}
	walk(m.tree)
	diff.Annotate(m.tree)
	m.refreshRows()
}

// rebuildIfCommentedFilter re-prunes the tree after a comment change when
// the commented or outdated filter is active: both decide visibility from the
// comment set, so newly added, removed, resolved or re-anchored threads must
// re-select the rows.
func (m *model) rebuildIfCommentedFilter() {
	if m.revFilter == filterWithComments || m.revFilter == filterOutdated {
		m.rebuild()
	}
}

// rebuildIfBookmarkFilter re-prunes the tree after a bookmark toggle when the
// bookmarked filter is active: visibility depends on the bookmark set.
func (m *model) rebuildIfBookmarkFilter() {
	if m.revFilter == filterBookmarked {
		m.rebuild()
	}
}

// reloadCmd re-reads the change list asynchronously.
func (m *model) reloadCmd() tea.Cmd {
	in := m.reloadInput()
	m.reloadGen++
	gen := m.reloadGen
	m.reloading = true
	return func() tea.Msg {
		res := performReload(in)
		if res.err != nil {
			return reloadMsg{gen: gen, err: res.err}
		}
		return reloadMsg{
			gen: gen, files: res.files, base: res.base, head: res.head,
			scope: res.scope, baseCommit: res.baseCommit, headBranch: res.headBranch,
			baseBefore: res.baseBefore,
			comments:   res.comments, outdated: res.outdated,
			fingerprints: res.fingerprints, anchorBlobs: res.anchorBlobs,
			storedMarks: res.storedMarks, bookmarks: res.bookmarks,
			status: res.status, statusOK: res.statusOK,
			hiddenWS: res.hiddenWS,
		}
	}
}

// fetchTimeout bounds an explicit R-key `git fetch --all` so an unreachable
// remote fails instead of hanging the status bar.
const fetchTimeout = 10 * time.Second

// fetchCmd runs `git fetch --all` off the update loop. The generation tag
// discards a result superseded by a newer fetch.
func (m *model) fetchCmd() tea.Cmd {
	repo := m.repo
	m.fetchGen++
	gen := m.fetchGen
	m.fetching = true
	m.fetchErr = ""
	return func() tea.Msg {
		return fetchMsg{gen: gen, err: repo.FetchAll(fetchTimeout)}
	}
}

// applyFetch handles a completed fetch: on success it refreshes the HEAD
// snapshot, status summary and quick picks, and reloads the change list when
// the resolved comparison refs moved (for example origin/master after a
// fetch). On failure it records the error for the status bar.
func (m *model) applyFetch(msg fetchMsg) tea.Cmd {
	if msg.gen != m.fetchGen || m.repo == nil {
		return nil
	}
	m.fetching = false
	if msg.err != nil {
		m.fetchErr = msg.err.Error()
		return nil
	}
	m.fetchErr = ""
	beforeBase, beforeHead := m.canonicalRev(m.base.Rev()), m.canonicalRev(m.head.Rev())
	revCache := m.refreshQuickPicksWithCache()
	if st := git.StatusSummary(m.repo.Dir); !st.Err {
		m.status, m.statusOK = st, true
	}
	afterRev := func(rev string) string {
		if rev == "" || m.repo == nil {
			return rev
		}
		if v, ok := revCache[rev]; ok {
			return v
		}
		return m.canonicalRev(rev)
	}
	if afterRev(m.base.Rev()) != beforeBase || afterRev(m.head.Rev()) != beforeHead {
		m.setNotice("fetch: refs updated, reloading")
		return m.reloadCmd()
	}
	m.setNotice("fetch: up to date")
	return nil
}

// treePrefixLines is the number of body lines above the first file row in
// the tree view: the project root line. Status feedback lives in the bottom
// status bar, so it never shifts the rows.
func (m model) treePrefixLines() int {
	return 1 // project root
}

// treeViewport describes the tree page's visible window.
func (m model) treeViewport() viewport {
	return viewport{height: m.bodyHeight(), prefix: m.treePrefixLines()}
}

// calcViewport returns the first visible row for the current cursor without
// mutating anything.
func (m model) calcViewport() int {
	return m.treeViewport().top(m.offset, m.cursor, len(m.rows))
}

// treeTop returns the first visible tree row from the stored scroll offset
// alone, without following the cursor. Rendering and mouse hit-testing use
// it so a wheel scroll can move the viewport while the cursor stays put.
func (m model) treeTop() int {
	return m.treeViewport().clamp(m.offset, len(m.rows))
}

// syncViewport persists the viewport after the cursor or size changed.
func (m *model) syncViewport() {
	m.offset = m.calcViewport()
}

func (m *model) refreshRows() {
	m.rows = m.rows[:0]
	diff.VisibleRows(m.tree, 0, nil, &m.rows)
	m.cursor = clamp(m.cursor, 0, max(0, len(m.rows)-1))
}

func (m model) Init() tea.Cmd {
	if m.cur == pageRepo && !m.rps.scanned && m.rps.loading {
		// NewRepoPicker starts in the loading state so the initial scan
		// shows the same scanning status and empty-state suppression as a
		// manual rescan (r).
		return scanRepos(m.startDir, m.rps.gen)
	}
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	nm, cmd := m.update(msg)
	if mm, ok := nm.(model); ok {
		mm.syncAfter(m, msg)
		nm = mm
	}
	return nm, cmd
}

// syncAfter reconciles the list viewports with the state change produced by
// one message. A wheel scroll moves only the viewport, and an unrelated
// message (a notice expiring, an async load landing) must not snap the view
// back to a cursor the user scrolled away from. The cursor is only pulled
// back into view when it actually moved (keyboard navigation, click, resize),
// or when the list length changed.
func (m *model) syncAfter(before model, msg tea.Msg) {
	if isWheelMsg(msg) {
		m.clampViewports()
		return
	}
	resized := m.width != before.width || m.height != before.height
	switch m.cur {
	case pageTree:
		if resized || m.cursor != before.cursor || len(m.rows) != len(before.rows) {
			m.syncViewport()
		} else {
			m.offset = m.treeViewport().clamp(m.offset, len(m.rows))
		}
	case pageRepo:
		if resized || m.rps.cursor != before.rps.cursor || len(m.rps.rows) != len(before.rps.rows) {
			m.syncRepoViewport()
		} else {
			m.rps.offset = m.repoViewport().clamp(m.rps.offset, len(m.rps.rows))
		}
	case pagePicker:
		nb, nc := len(m.picker.visibleBranches()), len(m.picker.commits)
		ob, oc := len(before.picker.visibleBranches()), len(before.picker.commits)
		// Appending pages grows only the commit list: keep the wheel-scrolled
		// viewport where the user left it instead of snapping back to a
		// cursor that did not move.
		grewOnly := !resized && nc > oc && nb == ob &&
			m.picker.bcursor == before.picker.bcursor && m.picker.ccursor == before.picker.ccursor
		if grewOnly {
			vp := m.pickerViewport()
			m.picker.boffset = vp.clamp(m.picker.boffset, nb)
			m.picker.coffset = vp.clamp(m.picker.coffset, nc)
		} else if resized || m.picker.bcursor != before.picker.bcursor || m.picker.ccursor != before.picker.ccursor ||
			nb != ob || nc != oc {
			m.syncPickerViewport()
		} else {
			vp := m.pickerViewport()
			m.picker.boffset = vp.clamp(m.picker.boffset, nb)
			m.picker.coffset = vp.clamp(m.picker.coffset, nc)
		}
	case pageClaude:
		nv, ov := len(m.claudeVisibleSessions()), len(before.claudeVisibleSessions())
		if resized || m.claudePage.cursor != before.claudePage.cursor || nv != ov || m.claudeFilterActive() != before.claudeFilterActive() {
			m.syncClaudeViewport()
		} else {
			m.claudePage.offset = m.claudeViewport().clamp(m.claudePage.offset, nv)
		}
	case pageComments:
		nv, ov := len(m.commentsVisibleCached()), len(before.commentsVisible())
		if resized || m.commentsPage.cursor != before.commentsPage.cursor || nv != ov || m.commentFilterActive() != before.commentFilterActive() {
			m.syncCommentsViewport()
		} else {
			m.commentsPage.offset = m.commentsViewport().clamp(m.commentsPage.offset, nv)
		}
	}
}

// isWheelMsg reports whether msg is a mouse-wheel press.
func isWheelMsg(msg tea.Msg) bool {
	mm, ok := msg.(tea.MouseMsg)
	if !ok || mm.Action != tea.MouseActionPress {
		return false
	}
	return mm.Button == tea.MouseButtonWheelUp || mm.Button == tea.MouseButtonWheelDown
}

// clampViewports keeps every list page's scroll offset inside its list without
// moving it to follow the cursor.
func (m *model) clampViewports() {
	vp := m.treeViewport()
	m.offset = vp.clamp(m.offset, len(m.rows))

	rvp := m.repoViewport()
	m.rps.offset = rvp.clamp(m.rps.offset, len(m.rps.rows))

	pvp := m.pickerViewport()
	m.picker.boffset = pvp.clamp(m.picker.boffset, len(m.picker.visibleBranches()))
	m.picker.coffset = pvp.clamp(m.picker.coffset, len(m.picker.commits))

	cvp := m.claudeViewport()
	m.claudePage.offset = cvp.clamp(m.claudePage.offset, len(m.claudeVisibleSessions()))

	cmp := m.commentsViewport()
	m.commentsPage.offset = cmp.clamp(m.commentsPage.offset, len(m.commentsVisibleCached()))
}

func (m model) update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		if m.cur == pagePicker && !m.showHelp {
			if cmd := m.maybeMoreCommits(); cmd != nil {
				return m, cmd
			}
		}
		if m.showHelp {
			// Wrapped help rows depend on the width: keep the scroll offset
			// inside the new help length.
			m.helpOff = clamp(m.helpOff, 0, max(0, m.helpTotalLines()-m.bodyHeight()))
		}
		if m.editor.open && m.diffShowing() {
			// The inline editor's wrapped input and reply history depend on
			// the new width and height: refresh its display rows now instead
			// of waiting for the debounced diff rerender (which never runs
			// when there is no raw diff to rerender).
			m.rebuildEditorDisplay()
		}
		if m.diffShowing() && (m.diffRaw != "" || m.diffLoading) {
			// Debounce: coalesce a burst of size changes into one render for
			// the final size. resizeGen is separate from diffGen so an
			// in-flight load is not invalidated here; the tick re-renders or
			// re-issues the pending load for the settled width.
			m.resizeGen++
			return m, debounceRerender(m.resizeGen)
		}
		return m, nil

	case rerenderTickMsg:
		if msg.gen != m.resizeGen || !m.diffShowing() {
			return m, nil
		}
		if m.diffRaw != "" {
			return m, m.rerenderCmd()
		}
		if m.diffLoading && m.diffPath != "" {
			return m, m.loadCmdMode(m.diffPath, m.diffOpened)
		}
		return m, nil

	case reposScannedMsg:
		if msg.gen != m.rps.gen {
			return m, nil
		}
		m.rps.loading = false
		m.rps.scanned = true
		if msg.err != nil {
			m.rps.err = msg.err.Error()
			return m, nil
		}
		m.rps.tree = buildRepoTree(msg.entries)
		m.rps.totalRepos = annotateRepos(m.rps.tree)
		m.rps.rebuildRepoLowerCache()
		m.rps.refreshRows()
		return m, nil

	case commitsLoadedMsg:
		if m.cur == pagePicker {
			if next := m.applyCommits(msg); next != nil {
				return m, next
			}
		}
		return m, nil

	case reloadMsg:
		if msg.gen != m.reloadGen || m.repo == nil {
			return m, nil
		}
		m.reloading = false
		if msg.err != nil {
			m.listErr = msg.err.Error()
			// A toggle that armed a reload (for example w) set diffLoading;
			// a failed reload must not leave the diff page stuck on
			// "rendering…": keep the previous diff visible instead.
			if m.diffShowing() {
				m.diffLoading = false
			}
			return m, nil
		}
		// Remember the overview's selected comment before the reload replaces
		// the comment set, so the cursor can stay on it afterwards.
		keepPath, keepID := "", ""
		if m.cur == pageComments {
			if row, ok := m.commentsSelectedRow(); ok {
				keepPath, keepID = row.path, row.c.ID
			}
		}
		// A reload changes the range/files; any in-flight diff load was
		// started against the previous state and must be dropped.
		m.diffGen++
		m.applyReloadResult(reloadResult{
			files: msg.files, base: msg.base, head: msg.head, scope: msg.scope,
			baseCommit: msg.baseCommit, headBranch: msg.headBranch,
			baseBefore: msg.baseBefore,
			comments:   msg.comments, outdated: msg.outdated,
			fingerprints: msg.fingerprints, anchorBlobs: msg.anchorBlobs,
			storedMarks: msg.storedMarks, bookmarks: msg.bookmarks,
			status: msg.status, statusOK: msg.statusOK,
			hiddenWS: msg.hiddenWS,
		})
		m.applyReloadOutdated(msg.outdated, msg.baseBefore, msg.baseCommit, commentTotal(msg.comments))
		if m.cur == pageComments {
			// Keep the overview's selected comment and scroll after the reload
			// replaced the comment set and outdated snapshot.
			m.syncCommentsViewportKeepSelection(keepPath, keepID)
		}
		// If the diff page is showing a file, reload it for the new state so
		// a dropped in-flight load cannot leave the page stuck loading. When
		// the file left the change set, close the diff instead of showing an
		// empty "no changes" page for a path that is no longer listed.
		if m.diffShowing() {
			if m.fileAt(m.diffPath) == nil {
				gone := m.diffPath
				m.closeDiff()
				m.setNotice(gone + " is no longer in the change set")
				return m, nil
			}
			m.diffFile = m.fileAt(m.diffPath)
			m.diffErr = ""
			m.diffLoading = true
			return m, m.loadCmdModeOpt(m.diffPath, m.diffOpened, false)
		}
		return m, nil

	case fetchMsg:
		return m, m.applyFetch(msg)

	case diffFileSearchMsg:
		if msg.gen != m.fileSearchGen || msg.scope != m.rangeKey() || msg.key != m.fileHeadKey() {
			// Stale or from another file/range: allow a later retry instead
			// of leaving the key marked pending forever.
			if msg.gen == m.fileSearchGen {
				m.fileSearchPending = false
			}
			return m, nil
		}
		m.fileSearchPending = false
		if !msg.ok {
			// A failed read must stay retryable: forget the key and bump the
			// generation so the next refresh reads again (and any older
			// result is dropped) instead of caching an empty file.
			m.fileSearchKey = ""
			m.fileSearchLines = nil
			m.fileSearchLower = nil
			m.fileSearchReady = false
			m.fileSearchGen++
			m.clearFileHits()
			return m, nil
		}
		m.fileSearchLines = msg.lines
		m.fileSearchLower = lowerStrings(msg.lines)
		m.fileSearchReady = true
		m.updateFileSearchHits()
		if m.fallbackOnReady && !m.searchMode && m.searchFallbackAvailable() {
			m.fallbackOnReady = false
			return m, m.performSearchFallback()
		}
		m.fallbackOnReady = false
		return m, nil

	case diffLoadedMsg:
		if msg.gen != m.diffGen {
			return m, nil // superseded by a newer request
		}
		if msg.scope != "" && msg.scope != m.rangeKey() {
			// Started for a different range: drop it and stop showing loading.
			m.diffLoading = false
			m.diffErr = ""
			return m, nil
		}
		m.diffLoading = false
		if msg.err != nil {
			m.commentsPage.jumpSet = false
			m.pendingBookmarkSet = false
			m.pendingBookmark = ""
			m.pendingBookmarkPath = ""
			m.diffErr = msg.err.Error()
			m.diffLines = nil
			m.diffPlain = nil
			m.diffHasContent = false
			m.diffLower = nil
			m.diffMeta = nil
			m.diffDisplay = nil
			m.diffCodePos = nil
			m.diffHunks = nil
			m.diffRawHunks = nil
			m.diffHOff = 0
			m.diffMaxW = 0
			return m, nil
		}
		m.diffErr = ""
		cmd := m.applyDiffLoaded(msg.text, msg.raw)
		if msg.outdated != nil {
			m.applyOutdated(msg.outdated)
		}
		m.applyDiffFingerprint(msg.path, msg.fingerprint, msg.opened && !m.diffAutoMarkOff)
		m.diffOpened = false
		m.diffAutoMarkOff = false
		return m, cmd

	case claudeSentMsg:
		return m.handleClaudeSent(msg)

	case tea.MouseMsg:
		// The resolved pointer modal owns the event: a diff-page editor or
		// outdated mode consumes clicks, wheel and hover itself so they
		// never reach header chips, quick buttons or the page behind.
		switch m.pointerModal() {
		case modalEditor:
			return m, nil
		case modalOutdated:
			return m.handleReattachMouse(msg)
		}
		// The help overlay stays above page inputs and clicks while open:
		// wheel scrolls it and a left-click only blurs its search (keeping
		// the query), never reaching the page underneath.
		if m.showHelp {
			return m.handleHelpMouse(msg)
		}
		if nm, cmd, ok := m.handleQuickMouse(msg); ok {
			return nm, cmd
		}
		return m.handleMouse(msg)

	case editorDoneMsg:
		m.applyEditorDone(msg)
		return m, nil

	case noticeExpiredMsg:
		if msg.gen == m.noticeGen {
			m.setNotice("")
		}
		return m, nil

	case tea.KeyMsg:
		return m.dispatchKey(msg)
	}
	// bubbletea passes terminal reports it does not recognise (kitty keyboard
	// protocol CSI-u and xterm modifyOtherKeys reports) as an opaque message.
	// Translate them into the equivalent tea.KeyMsg and run the same path.
	if k, ok := decodeExtraKey(msg); ok {
		return m.dispatchKey(k)
	}
	return m, nil
}

// dispatchKey routes one key message to the editor when it is open and to the
// page keymap otherwise.
func (m model) dispatchKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	// The comment editor consumes the raw key message first: pasted multi-rune
	// text and Shift+Enter must reach it intact, and page shortcuts must not
	// fire while it is open.
	if m.diffEditorOpen() || m.commentsEditorOpen() {
		if msg.Type == tea.KeyCtrlC {
			return m.editorCtrlC()
		}
		m.setNotice("")
		m.hoverRow, m.hoverCol, m.hoverChip = 0, 0, 0
		return m.updateCommentEditor(msg)
	}
	// Fast key repeat arrives batched as one multi-rune KeyMsg whose String()
	// is "jjj", which matches no case and gets dropped. Split it so every
	// press is applied.
	if msg.Type == tea.KeyRunes && len(msg.Runes) > 1 {
		// Replay each rune through the cheap state update only, not the full
		// Update wrapper: the viewport sync is idempotent and only needed once
		// at the end. Calling Update per rune made fast key repeat O(n^2) in
		// syncViewport/row geometry for long bursts.
		mm := m
		var cmd tea.Cmd
		armed := m.pendingConfirm
		for _, r := range msg.Runes {
			one := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
			tm, c := mm.handleKey(one.String())
			if next, ok := tm.(model); ok {
				mm = next
			}
			if c != nil {
				cmd = c
			}
			if mm.quit {
				break
			}
			// A confirmation armed by one rune must be confirmed by a
			// separate keypress: stop replaying the batch so a batched
			// repeat or paste ("dd", "ii") cannot arm and confirm at once.
			if armed == confirmNone && mm.pendingConfirm != confirmNone {
				break
			}
			// A batch that started with an armed confirmation gets only its
			// first rune: the rest could arm and confirm another deletion
			// after an action keeps the mode open (e.g. "dddd").
			if armed != confirmNone {
				break
			}
		}
		return mm, cmd
	}
	return m.handleKey(msg.String())
}

func (m model) handleKey(k string) (tea.Model, tea.Cmd) {
	// The resolved modal layer owns the key; each handler keeps the existing
	// behaviour for that layer. Confirmation comes before outdated, which
	// comes before help, which comes before the header input, which comes
	// before the page's own keys.
	switch m.activeModal() {
	case modalEditor:
		// Only reachable from the batched multi-rune replay path: dispatchKey
		// intercepts raw keys for the editor first. Replay only carries single
		// runes, so rebuild the KeyMsg for the editor's own handler.
		if k == "ctrl+c" {
			return m.editorCtrlC()
		}
		m.setNotice("")
		m.hoverRow, m.hoverCol, m.hoverChip = 0, 0, 0
		if rs := []rune(k); len(rs) == 1 {
			return m.updateCommentEditor(tea.KeyMsg{Type: tea.KeyRunes, Runes: rs})
		}
		return m, nil
	case modalConfirm:
		return m.handleConfirmKey(k)
	case modalOutdated:
		return m.handleOutdatedKey(k)
	case modalHelp:
		m.setNotice("") // a notice lasts until the next key
		m.hoverRow, m.hoverCol, m.hoverChip, m.hoverQuick = 0, 0, 0, 0
		if k == "ctrl+c" {
			return m, tea.Quit
		}
		m.resetTransient()
		if m.helpSearching {
			return m.applyTextInput(k)
		}
		return m.updateHelp(k)
	case modalTextInput:
		m.setNotice("") // a notice lasts until the next key
		m.hoverRow, m.hoverCol, m.hoverChip, m.hoverQuick = 0, 0, 0, 0
		if k == "ctrl+c" {
			return m, tea.Quit
		}
		return m.applyTextInput(k)
	case modalHeader:
		m.setNotice("") // a notice lasts until the next key
		m.hoverRow, m.hoverCol, m.hoverChip, m.hoverQuick = 0, 0, 0, 0
		if k == "ctrl+c" {
			return m, tea.Quit
		}
		nm, cmd, handled := m.handleHeaderKey(k)
		if handled {
			return nm, cmd
		}
		// Not consumed by the header input: it blurred the mode and the key
		// continues to the page as usual with the updated model.
		if next, ok := nm.(model); ok {
			m = next
		}
		return m.handlePageKey(k)
	}
	return m.handlePageKey(k)
}

// handlePageKey is the non-modal tail of key dispatch: the shared global keys
// (notice/hover reset, ctrl+c, help toggle) followed by the page keymap.
func (m model) handlePageKey(k string) (tea.Model, tea.Cmd) {
	m.setNotice("") // a notice lasts until the next key
	m.hoverRow, m.hoverCol, m.hoverChip, m.hoverQuick = 0, 0, 0, 0
	if k == "ctrl+c" {
		return m, tea.Quit
	}
	// Esc and q share the unified back ladder. Text inputs are modal and are
	// dispatched by handleKey before this runs, so q here is always a back key.
	if k == "esc" || k == "q" {
		if nm, cmd, ok := m.backStep(k); ok {
			return nm, cmd
		}
	}
	if k == "?" {
		m.resetTransient()
		m.showHelp = true
		m.helpSearching = false
		m.helpQuery = ""
		m.helpOff = 0
		return m, nil
	}
	return m.dispatchPageKey(k)
}

// handleConfirmKey handles the next key while a destructive confirmation is
// armed: it confirms on the matching key and cancels (consuming the key) on
// any other key.
func (m model) handleConfirmKey(k string) (tea.Model, tea.Cmd) {
	armed := m.pendingConfirm
	m.pendingConfirm = confirmNone
	m.setNotice("")
	m.hoverRow, m.hoverCol, m.hoverChip, m.hoverQuick = 0, 0, 0, 0
	if k == "ctrl+c" {
		return m, tea.Quit
	}
	if k != armed.confirmKey() {
		m.commentsPage.pendingID, m.commentsPage.pendingPath = "", ""
		m.commentsPage.pendingRows = nil
		m.setNotice(armed.cancelNotice())
		return m, nil
	}
	if m.hdr != headerIdle {
		m.leaveHeaderMode()
	}
	switch armed {
	case confirmDeleteComments:
		rows := m.commentsPage.pendingRows
		m.commentsPage.pendingRows = nil
		if m.cur == pageComments {
			m.rereadComments()
			m.batchDeleteComments(rows)
		}
		return m, nil
	case confirmDeleteComment:
		if m.cur == pageComments {
			id, path := m.commentsPage.pendingID, m.commentsPage.pendingPath
			m.commentsPage.pendingID, m.commentsPage.pendingPath = "", ""
			if id != "" && m.deleteCommentByID(path, id) {
				m.syncCommentsViewport()
			} else {
				m.setNotice("comment not found")
			}
			return m, nil
		}
		if m.diffOutdatedActive() {
			id := m.reattachID
			if !m.deleteCommentByID(m.diffPath, id) {
				m.setNotice("cannot delete outdated comment")
				return m, nil
			}
			m.finishOutdatedAction(id, "")
			return m, nil
		}
		if !m.deleteCommentAtCursor() {
			m.setNotice("no comment on this line")
			return m, nil
		}
		m.rebuildDiffDisplay()
		m.ensureDiffCursorVisible(m.diffVisibleRows())
	case confirmIgnoreConfig:
		m.generateIgnoreConfig()
	}
	return m, nil
}

// handleOutdatedKey handles the next key while the outdated processing mode is
// active: it clears the notice/hover and routes to the mode's own keymap.
func (m model) handleOutdatedKey(k string) (tea.Model, tea.Cmd) {
	m.setNotice("") // a notice lasts until the next key
	m.hoverRow, m.hoverCol, m.hoverChip, m.hoverQuick = 0, 0, 0, 0
	if k == "ctrl+c" {
		return m, tea.Quit
	}
	return m.updateReattachKey(k)
}

// dispatchPageKey routes a non-shared key to the current page declaration. A
// page's declared quick actions are dispatched by the framework first, before
// the page's own key handling sees the digit.
func (m model) dispatchPageKey(k string) (tea.Model, tea.Cmd) {
	if nm, cmd, ok := m.tryQuickKey(k); ok {
		return nm, cmd
	}
	if keys := m.pageSpec().Keys; keys != nil {
		nm, cmd, _ := keys(m, k)
		return nm, cmd
	}
	return m, nil
}

// projectName is the repository directory name, or a fallback for models
// built without a repository (tests, benchmarks).
func (m model) projectName() string {
	if m.repo == nil {
		return "diffwalk"
	}
	return m.repo.ProjectName()
}

// isRemote reports whether a path prefix is a configured remote name.
func (m model) isRemote(name string) bool {
	if m.repo == nil {
		return false
	}
	return m.repo.IsRemote(name)
}

// currentNode returns the tree node under the cursor.
func (m *model) currentNode() *diff.TreeNode {
	if m.cursor < 0 || m.cursor >= len(m.rows) {
		return nil
	}
	return m.rows[m.cursor].Node
}

// applyDiffFingerprint reconciles the reviewed mark of the freshly loaded diff
// file with its current content fingerprint.
//
// If the file is currently reviewed and its content fingerprint changed since
// the mark was recorded, the mark is invalidated: the file turns unreviewed,
// its fingerprints snapshot takes the new value, and a notice explains why.
// Otherwise, opening a file marks it reviewed (the existing "open means
// reviewed" behaviour), and the fingerprint snapshot records the loaded
// content so the next refresh can detect a change.
func (m *model) applyDiffFingerprint(path, fp string, opened bool) {
	if path == "" || fp == "" {
		return
	}
	idx := m.fileIndex(path)
	if idx < 0 {
		return
	}
	oldFP := m.fingerprints[path]
	if m.files[idx].Reviewed {
		if oldFP != "" && oldFP != fp {
			m.files[idx].Reviewed = false
			m.fingerprints[path] = fp
			m.setTreeNodeReviewed(path, false)
			m.persist()
			m.setNotice("review invalidated · " + path + " changed")
		} else if oldFP == "" {
			m.fingerprints[path] = fp
		}
		return
	}
	if !opened {
		// A refresh (r / f / rerender) must not re-mark a file reviewed; it
		// only keeps the fingerprint snapshot current so a later open sees
		// the right baseline.
		m.fingerprints[path] = fp
		return
	}
	// An unreviewed file opened in the diff page is marked reviewed with the
	// fingerprint of the content now on screen.
	m.files[idx].Reviewed = true
	m.fingerprints[path] = fp
	m.setTreeNodeReviewed(path, true)
	m.persist()
}

// setTreeNodeReviewed updates one file node in the tree without rebuilding
// the whole tree, keeping the cursor/offset stable.
func (m *model) setTreeNodeReviewed(path string, reviewed bool) {
	// A reviewed/unreviewed sort orders rows by this flag, so its cached base
	// tree is stale after the mark changes; drop the cache key to force a
	// re-sort on the next rebuild.
	if m.treeSortSortsReviewed() {
		m.baseTree = nil
	}
	var walk func([]*diff.TreeNode)
	walk = func(ns []*diff.TreeNode) {
		for _, n := range ns {
			if n.IsDir {
				walk(n.Children)
				continue
			}
			if n.File != nil && n.File.Path == path {
				n.File.Reviewed = reviewed
			}
		}
	}
	walk(m.tree)
	diff.Annotate(m.tree)
	if i := m.fileIndex(path); i >= 0 {
		m.files[i].Reviewed = reviewed
	}
	if m.diffFile != nil && m.diffFile.Path == path {
		m.diffFile = m.fileAt(path)
	}
	if m.revFilter != filterAll || m.treeSortSortsReviewed() {
		// The filter decides visibility and a reviewed/unreviewed sort decides
		// the row order, so a changed mark must rebuild the visible rows
		// instead of leaving a stale row in place; a sorted rebuild moves the
		// rows, so keep the cursor on the toggled file when it is visible.
		m.rebuild()
		if m.treeSortSortsReviewed() {
			m.cursor = m.treeRowIndex(path, false)
		}
	}
}

// treeSortSortsReviewed reports whether the active tree sort orders rows by
// the Reviewed flag (SortReviewed / SortUnreviewed).
func (m model) treeSortSortsReviewed() bool {
	return m.treeSort == diff.SortReviewed || m.treeSort == diff.SortUnreviewed
}

// headBranchName is the checked-out branch used for working-tree MR
// identity. It reads the HEAD snapshot cached by refreshQuickPicks so
// rendering and hover never spawn git; a detached HEAD has no branch.
func (m model) headBranchName() string {
	return m.headInfo.Branch
}

// rangeKey returns the review identity key for the model's current refs,
// compare mode and checked-out branch. It is computed live so an in-flight
// load started before a compare-mode or ref switch is detected as stale even
// before the new reload lands.
func (m model) rangeKey() string {
	if m.repo == nil {
		return m.rangeScope
	}
	hb := m.headBranchName()
	if c := m.rangeKeyCache; c != nil && c.valid && c.repo == m.repo &&
		c.compare == m.compare && c.base == m.base && c.head == m.head && c.headBranch == hb {
		return c.key
	}
	key, _ := reviewIdentity(m.repo, m.compare, m.base, m.head, hb)
	if c := m.rangeKeyCache; c != nil {
		*c = rangeKeyCacheEntry{
			valid: true, repo: m.repo, compare: m.compare,
			base: m.base, head: m.head, headBranch: hb, key: key,
		}
	}
	return key
}

// fileAt returns a pointer to the FileEntry for path in m.files, or nil.
func (m *model) fileAt(path string) *diff.FileEntry {
	if i := m.fileIndex(path); i >= 0 {
		return &m.files[i]
	}
	return nil
}

// fileIndex returns the index of path in m.files, or -1.
func (m model) fileIndex(path string) int {
	for i := range m.files {
		if m.files[i].Path == path {
			return i
		}
	}
	return -1
}

// persist(refresh ...string) writes the current review marks to the store. fingerprints for the
// whole change set are cached from the last load; only the paths whose mark
// changed in this interaction are refreshed (a fixed single-file lookup, not
// one per reviewed file).
func (m *model) persist(refresh ...string) {
	if m.store == nil {
		return
	}
	if m.fingerprints == nil {
		m.fingerprints = map[string]string{}
	}
	if len(refresh) > 0 {
		for p, fp := range pathFingerprints(m.repo, m.baseCommit, m.head, refresh) {
			m.fingerprints[p] = fp
		}
	}
	reviewed := map[string]bool{}
	paths := make([]string, 0, len(m.files))
	var uncached []string
	for _, f := range m.files {
		paths = append(paths, f.Path)
		if f.Reviewed {
			reviewed[f.Path] = true
			if _, ok := m.fingerprints[f.Path]; !ok {
				uncached = append(uncached, f.Path)
			}
		}
	}
	// A model built without a load (mostly tests) has no snapshot entries;
	// fill those in as one batch call, never one process per reviewed file.
	if len(uncached) > 0 {
		for p, fp := range pathFingerprints(m.repo, m.baseCommit, m.head, uncached) {
			m.fingerprints[p] = fp
		}
	}
	kind := "range"
	if reviewIsMR(m.base, m.head, m.headBranchName()) {
		kind = "mr"
	}
	// Paths hidden by the ignore-whitespace view have no row in m.files; their
	// saved marks must stay in the store (and in savedMarks for the next save)
	// until the view shows them again, otherwise marking another file would
	// delete them.
	kept := make(map[string]bool, len(reviewed))
	for p := range reviewed {
		kept[p] = true
	}
	for p := range m.savedMarks {
		if !reviewed[p] && m.hiddenWS[p] {
			kept[p] = true
		}
	}
	var removed []string
	for p := range m.savedMarks {
		if !kept[p] {
			removed = append(removed, p)
		}
	}
	m.store.SaveMarks(m.rangeKey(), m.baseCommit, m.compare, kind, reviewed, removed, paths, m.fingerprints)
	m.savedMarks = kept
}

// syncReviewed writes tree-side marks back to m.files (the tree holds a copy)
// and refreshes the per-directory counters, then persists. Only the files whose
// mark actually changed get fresh fingerprints; the rest come from the loaded
// snapshot.
func (m *model) syncReviewed(toggled ...string) {
	// Tree file nodes share their *FileEntry with m.files (PruneTree reuses
	// the base tree's nodes), so the node's Reviewed change is already visible
	// in m.files; the explicit toggled path tells persist which fingerprint
	// must be refreshed. The walk still reconciles any detached nodes (a
	// model/test that built its tree from copies).
	idx := map[string]int{}
	for i := range m.files {
		idx[m.files[i].Path] = i
	}
	changed := append([]string(nil), toggled...)
	seen := map[string]bool{}
	for _, p := range changed {
		seen[p] = true
	}
	var walk func([]*diff.TreeNode)
	walk = func(ns []*diff.TreeNode) {
		for _, n := range ns {
			if n.IsDir {
				walk(n.Children)
				continue
			}
			if n.File != nil {
				if i, ok := idx[n.File.Path]; ok && m.files[i].Reviewed != n.File.Reviewed {
					m.files[i].Reviewed = n.File.Reviewed
					if !seen[n.File.Path] {
						seen[n.File.Path] = true
						changed = append(changed, n.File.Path)
					}
				}
			}
		}
	}
	walk(m.tree)
	diff.Annotate(m.tree)
	m.persist(changed...)
}
