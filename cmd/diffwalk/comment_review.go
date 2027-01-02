package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	"github.com/lonsty/diffwalk/internal/store"
)

// reviewCommentsJSON is the comment counts object of `comment review --json`
// and of each file entry.
type reviewCommentsJSON struct {
	Open     int `json:"open"`
	Resolved int `json:"resolved"`
	Outdated int `json:"outdated"`
}

type reviewSummaryJSON struct {
	Total    int `json:"total"`
	Open     int `json:"open"`
	Resolved int `json:"resolved"`
	Outdated int `json:"outdated"`
}

type reviewMarksJSON struct {
	Files        int `json:"files"`
	Reviewed     int `json:"reviewed"`
	Unreviewed   int `json:"unreviewed"`
	LowAttention int `json:"lowAttention"`
}

type reviewBookmarksJSON struct {
	Total int `json:"total"`
	Files int `json:"files"`
	Stale int `json:"stale"`
}

type reviewFileJSON struct {
	Path         string             `json:"path"`
	Status       string             `json:"status"`
	Added        int                `json:"added"`
	Deleted      int                `json:"deleted"`
	Reviewed     bool               `json:"reviewed"`
	LowAttention bool               `json:"lowAttention"`
	Comments     reviewCommentsJSON `json:"comments"`
	Bookmarks    int                `json:"bookmarks"`
}

type reviewCheckJSON struct {
	OK             bool `json:"ok"`
	Unreviewed     int  `json:"unreviewed"`
	Open           int  `json:"open"`
	Outdated       int  `json:"outdated"`
	StaleBookmarks int  `json:"staleBookmarks"`
}

// reviewHeaderLineJSON is the first line of `comment review --jsonl`.
type reviewHeaderLineJSON struct {
	Type      string              `json:"type"`
	Scope     string              `json:"scope"`
	Base      string              `json:"base"`
	Head      string              `json:"head"`
	Compare   string              `json:"compare"`
	Baseline  string              `json:"baseline,omitempty"`
	Comments  reviewSummaryJSON   `json:"comments"`
	Marks     reviewMarksJSON     `json:"marks"`
	Bookmarks reviewBookmarksJSON `json:"bookmarks"`
	Limit     *int                `json:"limit,omitempty"`
	Offset    *int                `json:"offset,omitempty"`
	// IgnoreWhitespace is emitted only when the whitespace-ignoring view is
	// active (flag or DIFFWALK_WHITESPACE).
	IgnoreWhitespace bool `json:"ignoreWhitespace,omitempty"`
}

// reviewFileLineJSON is one file line of `comment review --jsonl`: the same
// fields as a --json files entry plus the type discriminator.
type reviewFileLineJSON struct {
	Type string `json:"type"`
	reviewFileJSON
}

// reviewCheckLineJSON is the trailing check line of `comment review --jsonl
// --check`: the --json check object plus the type discriminator.
type reviewCheckLineJSON struct {
	Type string `json:"type"`
	reviewCheckJSON
}

type reviewResult struct {
	Scope     string              `json:"scope"`
	Base      string              `json:"base"`
	Head      string              `json:"head"`
	Compare   string              `json:"compare"`
	Baseline  string              `json:"baseline,omitempty"`
	Comments  reviewSummaryJSON   `json:"comments"`
	Marks     reviewMarksJSON     `json:"marks"`
	Bookmarks reviewBookmarksJSON `json:"bookmarks"`
	Files     []reviewFileJSON    `json:"files"`
	Check     *reviewCheckJSON    `json:"check,omitempty"`
	Limit     *int                `json:"limit,omitempty"`
	Offset    *int                `json:"offset,omitempty"`
	// IgnoreWhitespace is emitted only when the whitespace-ignoring view is
	// active (flag or DIFFWALK_WHITESPACE).
	IgnoreWhitespace bool `json:"ignoreWhitespace,omitempty"`
}

// cmdReview implements `diffwalk comment review`: a read-only combined view
// of the current range's comments and review marks (one row per changed
// file). It derives the comparison from the work tree like list/summary/mark
// and opens the store read-only, so it never creates the database.
func (c *commentCLI) cmdReview(args []string) int {
	pf, err := parseFlagsMulti(args, []string{"scope", "base", "head", "compare", "since", "until", "out", "sort", "limit", "offset"}, []string{"json", "jsonl", "markdown", "check", "reverse", "ignore-whitespace", "no-ignore-whitespace"}, []string{"status", "path", "author", "text"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment review: %v\n", err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, commentSubTextFor(c.stdout, "review"))
		return 0
	}
	if pf.bools["json"] && pf.bools["markdown"] {
		fmt.Fprintln(c.stderr, "diffwalk comment review: --markdown cannot be combined with --json")
		return 2
	}
	if pf.bools["jsonl"] && (pf.bools["json"] || pf.bools["markdown"]) {
		fmt.Fprintln(c.stderr, "diffwalk comment review: --jsonl cannot be combined with --json or --markdown")
		return 2
	}
	if _, ok := pf.values["out"]; ok && !pf.bools["markdown"] {
		fmt.Fprintln(c.stderr, "diffwalk comment review: --out is only supported with --markdown")
		return 2
	}
	if _, ok := pf.values["scope"]; ok {
		fmt.Fprintf(c.stderr, "diffwalk comment review: --scope is not supported; review derives the current comparison from the work tree (use --base/--head)\n")
		return 2
	}
	if pf.bools["__seen_status"] && len(pf.multi["status"]) == 0 {
		fmt.Fprintln(c.stderr, `diffwalk comment review: --status needs a value (use open, resolved, outdated or unresolved)`)
		return 2
	}
	ignoreWS, wsErr := cliIgnoreWhitespace(pf)
	if wsErr != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment review: %v\n", wsErr)
		if errors.Is(wsErr, errWhitespaceFlagsConflict) {
			return 2
		}
		return 1
	}
	if pf.bools["__seen_path"] && len(pf.multi["path"]) == 0 {
		fmt.Fprintln(c.stderr, `diffwalk comment review: --path needs a value`)
		return 2
	}
	if !c.validateAuthorFilters("review", pf) {
		return 2
	}
	if !c.validatePathFilters("review", pf) {
		return 2
	}
	if !c.validateTextFilters("review", pf) {
		return 2
	}
	timeWin, ok := c.validateTimeFilters("review", pf)
	if !ok {
		return 2
	}
	statusFilter, err := cliStatusTypes(pf.multi["status"])
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment review: %v\n", err)
		return 2
	}
	sortKey, err := parseFileSort("comment review", pf.values["sort"], fileSortKeys)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment review: %v\n", err)
		return 2
	}
	limit, offset, pageOK := parsePageFlags(c.stderr, "comment review", pf)
	if !pageOK {
		return 2
	}
	reverse := pf.bools["reverse"]
	if len(pf.pos) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk comment review: unexpected argument %q\n", pf.pos[0])
		return 2
	}
	repo, err := discoverFromDir(c.dir)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment review: %v\n", err)
		return 1
	}
	spec, err := deriveScope(repo, pf.values["base"], pf.values["head"], pf.values["compare"])
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment review: %v\n", err)
		return 1
	}
	db, err := store.OpenReadOnly(repo)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment review: %v\n", err)
		return 1
	}
	defer db.Close()
	files, fps, err := changedFilesForSpec("diffwalk comment review", c.stderr, repo, spec, ignoreWS)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment review: %v\n", err)
		return 1
	}
	sort.SliceStable(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	paths := make([]string, 0, len(files))
	for i := range files {
		paths = append(paths, files[i].Path)
	}
	marked := db.LoadMarks(spec.key, paths, fps)
	comments := db.LoadComments(spec.key)
	bookmarkRows := db.LoadBookmarks(spec.key)
	outdated, known := outdatedMap(spec, comments)
	if !known && (len(statusFilter) > 0 || sortKey == "open" || sortKey == "outdated" || sortKey == "unresolved") {
		if len(statusFilter) > 0 {
			fmt.Fprintf(c.stderr, "diffwalk comment review: cannot determine outdated state for this scope as derived from the work tree\n")
		} else {
			fmt.Fprintf(c.stderr, "diffwalk comment review: --sort %s cannot tell outdated state for this scope as derived from the work tree\n", sortKey)
		}
		return 1
	}
	changedSet := make(map[string]bool, len(files))
	for i := range files {
		changedSet[files[i].Path] = true
	}
	filterSet := map[string]bool{}
	for _, st := range statusFilter {
		filterSet[st] = true
	}
	filtered := filterCommentsByTime(filterCommentsByText(filterCommentsByPath(filterCommentsByAuthor(comments, pf.multi["author"]), pf.multi["path"]), pf.multi["text"]), timeWin)

	res := reviewResult{
		Scope: spec.key, Base: spec.baseRef.Label(), Head: spec.head.Label(),
		Compare: spec.mode.String(), Baseline: shortBaseline(db.MetaBase(spec.key)),
		Files:            make([]reviewFileJSON, 0, len(files)),
		IgnoreWhitespace: ignoreWS,
	}
	byPath := map[string]reviewCommentsJSON{}
	// Bookmarks: per-file counts cover the changed files; the summary's
	// stale count uses the same anchor evaluator as `bookmark checks` (path
	// left the change set or anchor left the file's diff).
	// Files hidden by the whitespace view still count in total but sit
	// outside the visible change list, like comments on hidden files: their
	// bookmarks are never silently dropped.
	hiddenWS := map[string]bool{}
	if ignoreWS {
		if all, lerr := repo.ListChanged(spec.mode, spec.baseRev, spec.head.Rev(), nil); lerr == nil {
			for i := range all {
				if !changedSet[all[i].Path] {
					hiddenWS[all[i].Path] = true
				}
			}
		}
	}
	bookmarksByPath := map[string]int{}
	bookmarkEval := newBookmarkAnchorEvaluator(spec)
	for path, byAnchor := range bookmarkRows {
		n := len(byAnchor)
		if n == 0 {
			continue
		}
		res.Bookmarks.Total += n
		if changedSet[path] {
			bookmarksByPath[path] = n
			res.Bookmarks.Files++
		} else if hiddenWS[path] {
			// The anchor may still be valid, but the file is not visible in
			// this view; count it as pending for --check.
			res.Bookmarks.Stale += n
			continue
		}
		for key := range byAnchor {
			o, nl := bookmarkAnchor(key)
			st, _, verr := bookmarkEval.status(path, o, nl)
			if verr != nil {
				// A git failure is not a stale bookmark: report it instead
				// of miscounting healthy bookmarks (bookmark checks exits 1
				// on git errors for the same reason).
				fmt.Fprintf(c.stderr, "diffwalk comment review: bookmarks: %v\n", verr)
				return 1
			}
			if st != bookmarkStatusOK {
				res.Bookmarks.Stale++
			}
		}
	}
	for path, byID := range filtered {
		// Only comments on files in the current change list are counted, so
		// the header total always equals the sum of the file rows.
		if !changedSet[path] {
			continue
		}
		for id, cm := range byID {
			st := commentStatusType(cm.Resolved, known && outdated[path][id])
			if len(filterSet) > 0 && !filterSet[st] {
				continue
			}
			cnt := byPath[path]
			switch st {
			case "outdated":
				cnt.Outdated++
			case "resolved":
				cnt.Resolved++
			default:
				cnt.Open++
			}
			byPath[path] = cnt
			res.Comments.Total++
			switch st {
			case "outdated":
				res.Comments.Outdated++
			case "resolved":
				res.Comments.Resolved++
			default:
				res.Comments.Open++
			}
		}
	}
	for _, f := range files {
		rv := marked[f.Path]
		res.Marks.Files++
		if rv {
			res.Marks.Reviewed++
		} else {
			res.Marks.Unreviewed++
		}
		if f.LowAttention {
			res.Marks.LowAttention++
		}
		status := byte('M')
		if f.Status != 0 {
			status = byte(f.Status)
		}
		res.Files = append(res.Files, reviewFileJSON{
			Path: f.Path, Status: string(status), Added: f.Added, Deleted: f.Deleted,
			Reviewed: rv, LowAttention: f.LowAttention, Comments: byPath[f.Path],
			Bookmarks: bookmarksByPath[f.Path],
		})
	}
	if sortKey != "path" || reverse {
		rows := make([]fileSortRow, len(res.Files))
		for i, f := range res.Files {
			rows[i] = fileSortRow{path: f.Path, status: f.Status, added: f.Added, deleted: f.Deleted,
				low: b2i(f.LowAttention), reviewed: b2i(f.Reviewed),
				comments: f.Comments.Open + f.Comments.Resolved + f.Comments.Outdated,
				open:     f.Comments.Open, outdated: f.Comments.Outdated, bookmarks: f.Bookmarks}
		}
		sortFileRows(rows, sortKey, reverse)
		byPath := make(map[string]reviewFileJSON, len(res.Files))
		for _, f := range res.Files {
			byPath[f.Path] = f
		}
		sorted := make([]reviewFileJSON, len(rows))
		for i, r := range rows {
			sorted[i] = byPath[r.path]
		}
		res.Files = sorted
	}
	// The check gate counts every unresolved thread in the filtered scope,
	// including threads whose file left the change list and threads on files
	// hidden by --ignore-whitespace (resolved threads are not pending). The
	// visible comment summary still covers visible changed files only, so the
	// gate never lets an off-range or hidden open/outdated thread slip by.
	checkOpen, checkOutdated := res.Comments.Open, res.Comments.Outdated
	hiddenPending := map[string]bool{}
	for path, byID := range filtered {
		if changedSet[path] {
			// In-range comments were already counted (and filtered) above.
			continue
		}
		for id, cm := range byID {
			st := commentStatusType(cm.Resolved, known && outdated[path][id])
			if len(filterSet) > 0 && !filterSet[st] {
				continue
			}
			switch st {
			case "outdated":
				checkOutdated++
				hiddenPending[path] = true
			case "open":
				checkOpen++
				hiddenPending[path] = true
			}
		}
	}
	checkOK := res.Marks.Unreviewed == 0 && checkOpen == 0 && checkOutdated == 0 && res.Bookmarks.Stale == 0
	if pf.bools["check"] {
		res.Check = &reviewCheckJSON{
			OK: checkOK, Unreviewed: res.Marks.Unreviewed,
			Open: checkOpen, Outdated: checkOutdated,
			StaleBookmarks: res.Bookmarks.Stale,
		}
	}
	if _, has := pf.values["limit"]; has {
		res.Limit = &limit
	}
	if _, has := pf.values["offset"]; has {
		res.Offset = &offset
	}
	res.Files = pageRows(res.Files, offset, limit)
	checkExit := func() int {
		if pf.bools["check"] && !checkOK {
			return 1
		}
		return 0
	}
	writeCheckLine := func() {
		if !pf.bools["check"] {
			return
		}
		if checkOK {
			fmt.Fprintln(c.stdout, "check   : ok")
			return
		}
		fmt.Fprintf(c.stdout, "check   : pending (%d unreviewed, %d open, %d outdated", res.Marks.Unreviewed, checkOpen, checkOutdated)
		if res.Bookmarks.Stale > 0 {
			fmt.Fprintf(c.stdout, ", %d stale bookmarks", res.Bookmarks.Stale)
		}
		fmt.Fprintln(c.stdout, ")")
	}
	if pf.bools["jsonl"] {
		enc := json.NewEncoder(c.stdout)
		header := reviewHeaderLineJSON{Type: "header", Scope: res.Scope, Base: res.Base, Head: res.Head, Compare: res.Compare, Baseline: res.Baseline, Comments: res.Comments, Marks: res.Marks, Bookmarks: res.Bookmarks, Limit: res.Limit, Offset: res.Offset, IgnoreWhitespace: res.IgnoreWhitespace}
		if err := enc.Encode(header); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment review: %v\n", err)
			return 1
		}
		for _, f := range res.Files {
			line := reviewFileLineJSON{Type: "file"}
			line.reviewFileJSON = f
			if err := enc.Encode(line); err != nil {
				fmt.Fprintf(c.stderr, "diffwalk comment review: %v\n", err)
				return 1
			}
		}
		if res.Check != nil {
			line := reviewCheckLineJSON{Type: "check"}
			line.reviewCheckJSON = *res.Check
			if err := enc.Encode(line); err != nil {
				fmt.Fprintf(c.stderr, "diffwalk comment review: %v\n", err)
				return 1
			}
		}
		return checkExit()
	}
	if pf.bools["json"] {
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(res); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment review: %v\n", err)
			return 1
		}
		return checkExit()
	}
	if pf.bools["markdown"] {
		md := renderReviewMarkdown(repo.ProjectName(), res, spec.kind, changedSet, hiddenPending, filtered, outdated, known, filterSet)
		if outPath := pf.values["out"]; outPath != "" {
			if outPath == "-" {
				// --out - streams the markdown report to stdout without the
				// "exported ..." confirmation line.
				fmt.Fprint(c.stdout, md)
				return checkExit()
			}
			if err := writeExportFile(outPath, md); err != nil {
				fmt.Fprintf(c.stderr, "diffwalk comment review: %v\n", err)
				return 1
			}
			fmt.Fprintf(c.stdout, "exported review to %s\n", outPath)
			return checkExit()
		}
		fmt.Fprint(c.stdout, md)
		return checkExit()
	}
	kind := "range"
	if spec.kind == "mr" {
		kind = "mr"
	}
	fmt.Fprintf(c.stdout, "scope   : %s (%s)\n", spec.key, kind)
	fmt.Fprintf(c.stdout, "base    : %s\n", spec.baseRef.Label())
	fmt.Fprintf(c.stdout, "head    : %s\n", spec.head.Label())
	fmt.Fprintf(c.stdout, "compare : %s\n", spec.mode.String())
	fmt.Fprintf(c.stdout, "comments: %d (open %d, resolved %d, outdated %d)\n", res.Comments.Total, res.Comments.Open, res.Comments.Resolved, res.Comments.Outdated)
	fmt.Fprintf(c.stdout, "marks   : %d files · %d reviewed · %d unreviewed · %d low\n", res.Marks.Files, res.Marks.Reviewed, res.Marks.Unreviewed, res.Marks.LowAttention)
	fmt.Fprintf(c.stdout, "bookmarks: %d (%d files, %d stale)\n", res.Bookmarks.Total, res.Bookmarks.Files, res.Bookmarks.Stale)
	fmt.Fprintf(c.stdout, "baseline: %s\n", baselineLabel(res.Baseline))
	if len(res.Files) == 0 {
		fmt.Fprintln(c.stdout, "no files")
		writeCheckLine()
		return checkExit()
	}
	for _, f := range res.Files {
		state := "unreviewed"
		if f.Reviewed {
			state = "reviewed"
		}
		low := ""
		if f.LowAttention {
			low = "  low"
		}
		fmt.Fprintf(c.stdout, "%s  %s  %s  comments: %d open, %d resolved, %d outdated  bookmarks: %d%s\n",
			state, f.Status, f.Path, f.Comments.Open, f.Comments.Resolved, f.Comments.Outdated, f.Bookmarks, low)
	}
	writeCheckLine()
	return checkExit()
}

// shortBaseline shortens a recorded baseline commit to its first 8 characters
// when it is a hex object id (the convention `comment scopes` uses); non-hex
// values are returned as recorded instead of being silently truncated. An
// empty value stays empty.
func shortBaseline(base string) string {
	if !isHexRef(base) {
		return base
	}
	if len(base) > 8 {
		return base[:8]
	}
	return base
}

// baselineLabel renders the review panel's baseline value, naming the absent
// case explicitly.
func baselineLabel(baseline string) string {
	if baseline == "" {
		return "(none)"
	}
	return baseline
}
