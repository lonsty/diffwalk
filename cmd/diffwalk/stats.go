package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"

	"github.com/lonsty/diffwalk/internal/config"
	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
	"github.com/lonsty/diffwalk/internal/store"
)

// statsCLI holds the injectable environment for `diffwalk stats`.
type statsCLI struct {
	stdout io.Writer
	stderr io.Writer
	dir    string // working directory used for repository discovery
}

var statsUsage = legacyGroupDoc("diffwalk stats — read-only size summary of the change set", legacyStatsUsage, nil)

const legacyStatsUsage = `usage:
  diffwalk stats [--json|--jsonl] [--by-dir [--depth N]|--by-status|--by-file] [--path PATTERN]... [--sort path|files|added|deleted|low|avg|attention|status|bookmarks] [--reverse] [--limit N] [--offset N] [--ignore-whitespace|--no-ignore-whitespace] [--base REF] [--head REF] [--compare MODE]

Prints a read-only size summary of the current change set: total files and
low-attention files, added/deleted lines, and the split between normal
(attention) and low-attention files. The comparison is derived from the work
tree like the TUI and the mark/comment CLIs (DIFFWALK_BASE and DIFFWALK_COMPARE
provide defaults); the same ignore rules as the TUI decide low-attention files.

  --by-dir        append a table grouped by the first path segment of each
                  changed file (root files are grouped under ".")
  --by-status     append a table grouped by each file's status letter
                  (A/M/D/R/?; copies/typechanges show as A/M); cannot be
                  combined with --by-dir or --by-file
  --by-file       append a table with one row per changed file
                  (path/status/added/deleted/low); mutually exclusive with
                  --by-dir and --by-status
  --depth N       with --by-dir, group by the first N path segments instead
                  (default 1; directories are joined with "/", root files
                  stay under "."; a file with fewer segments uses its parent)
  --path PATTERN  keep only changed files matching a gitignore-style glob
                  (repeatable; values are whole patterns, no comma split;
                  * and ? within one segment, ** across segments,
                  case-sensitive; union of all patterns); an invalid pattern
                  exits 2; when nothing matches the output is "no files"
  --sort KEY      order the --by-dir/--by-status/--by-file rows: path
                  (default, name ascending; for --by-file the file path),
                  files, added, deleted, low, avg (average changed lines per
                  file), attention (non-low-attention files), bookmarks
                  (bookmark count; needs a --by-* table) or status (only
                  with --by-status/--by-file; status order A, D, M, R, ?,
                  ties by name/path) (counts descending; ties by name)
  --reverse       flip the final row order
  --limit N       with --by-dir/--by-status/--by-file, keep at most the
                  first N rows of the table (positive integer)
  --offset N      with --by-dir/--by-status/--by-file, skip the first N rows
                  of the table (non-negative integer); the summary still
                  covers every file
  --json          print one JSON object with the same numbers instead of text
                  (base/head are display labels, baseRev/headRev the commit
                  revs); dirs only with --by-dir, byStatus/statuses only with
                  --by-status, and byFile/fileRows only with --by-file
  --jsonl         with --by-dir/--by-status/--by-file, print one compact
                  JSON object per table row (dir, status or
                  path/status/added/deleted/lowAttention) in the sorted,
                  paged order; cannot be combined with --json
  --base REF      base ref (default: derived like the TUI)
  --head REF      head ref (default: the working tree)
  --compare MODE  two-dot (default) or three-dot
  --ignore-whitespace     hide files whose changes are whitespace-only
                          (git diff -w), like the TUI's w toggle
  --no-ignore-whitespace  force the full change set (overrides
                          DIFFWALK_WHITESPACE); the two flags are mutually
                          exclusive; without either, DIFFWALK_WHITESPACE
                          (ignore/1/true) provides the default

stats is read-only: the store is always opened read-only for the scope's
bookmarks (--json adds bookmarks {total, files} and a per-row bookmarks
count; text adds a bookmarks summary line and table column only when
there are bookmarks) and the database is never created. Binary and
untracked files count as files with zero added/deleted lines. With no changed
files the text output is "no files" and the exit code is 0.

`

// statsFilesJSON is the "files" object of `stats --json`.
type statsFilesJSON struct {
	Total        int `json:"total"`
	LowAttention int `json:"lowAttention"`
}

// statsGroupJSON is one split of the change set (attention or low).
type statsGroupJSON struct {
	Files   int `json:"files"`
	Added   int `json:"added"`
	Deleted int `json:"deleted"`
}

// statsDirJSON is one row of the --by-dir breakdown.
type statsDirJSON struct {
	Dir          string `json:"dir"`
	Files        int    `json:"files"`
	Added        int    `json:"added"`
	Deleted      int    `json:"deleted"`
	LowAttention int    `json:"lowAttention"`
	Bookmarks    int    `json:"bookmarks"`
}

// statsStatusJSON is one row of the --by-status breakdown.
type statsStatusJSON struct {
	Status       string `json:"status"`
	Files        int    `json:"files"`
	Added        int    `json:"added"`
	Deleted      int    `json:"deleted"`
	LowAttention int    `json:"lowAttention"`
	Bookmarks    int    `json:"bookmarks"`
}

// statsFileRowJSON is one row of the --by-file breakdown (also the --jsonl
// line shape, matching mark list --jsonl field names).
type statsFileRowJSON struct {
	Path         string `json:"path"`
	Status       string `json:"status"`
	Added        int    `json:"added"`
	Deleted      int    `json:"deleted"`
	LowAttention bool   `json:"lowAttention"`
	Bookmarks    int    `json:"bookmarks"`
}

// statsResult is the JSON object of `stats --json`.
type statsBookmarksJSON struct {
	Total int `json:"total"`
	Files int `json:"files"`
}

type statsResult struct {
	Base      string              `json:"base"`
	Head      string              `json:"head"`
	BaseRev   string              `json:"baseRev"`
	HeadRev   string              `json:"headRev"`
	Compare   string              `json:"compare"`
	Files     statsFilesJSON      `json:"files"`
	Added     int                 `json:"added"`
	Deleted   int                 `json:"deleted"`
	Attention statsGroupJSON      `json:"attention"`
	Low       statsGroupJSON      `json:"low"`
	Bookmarks statsBookmarksJSON  `json:"bookmarks"`
	Dirs      *[]statsDirJSON     `json:"dirs,omitempty"`
	ByStatus  bool                `json:"byStatus,omitempty"`
	Statuses  *[]statsStatusJSON  `json:"statuses,omitempty"`
	ByFile    bool                `json:"byFile,omitempty"`
	FileRows  *[]statsFileRowJSON `json:"fileRows,omitempty"`
	Limit     *int                `json:"limit,omitempty"`
	Offset    *int                `json:"offset,omitempty"`
	// IgnoreWhitespace is emitted only when the whitespace-ignoring view is
	// active (flag or DIFFWALK_WHITESPACE), so existing JSON stays unchanged
	// in the default full view.
	IgnoreWhitespace bool `json:"ignoreWhitespace,omitempty"`
}

func runStatsCLI(args []string) int {
	c := &statsCLI{stdout: os.Stdout, stderr: os.Stderr}
	return c.run(args)
}

func (c *statsCLI) run(args []string) int {
	if hasHelpFlag(args) {
		fmt.Fprint(c.stdout, usageTextFor(c.stdout, statsUsage))
		return 0
	}
	// --path patterns are pulled out before flag parsing: a glob may contain
	// commas or spaces, and each occurrence is one whole pattern (verbatim,
	// no comma split), matching `mark add/remove --path`.
	pathPatterns, rest, perr := extractMarkPaths(args)
	if perr != nil {
		fmt.Fprintf(c.stderr, "diffwalk stats: %v\n", perr)
		return 2
	}
	for _, pat := range pathPatterns {
		if verr := validateMarkGlob(pat); verr != nil {
			fmt.Fprintf(c.stderr, "diffwalk stats: --path %q: %v\n", pat, verr)
			return 2
		}
	}
	pf, err := parseFlags(rest, []string{"base", "head", "compare", "scope", "sort", "depth", "limit", "offset"}, []string{"json", "jsonl", "by-dir", "by-status", "by-file", "reverse", "ignore-whitespace", "no-ignore-whitespace", "help"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk stats: %v\n", err)
		return 2
	}
	// -h/--help anywhere before "--" was handled by hasHelpFlag above. The
	// bare word "help" only counts in the command-word position so a branch
	// named "help" passed to --base is not swallowed as help.
	if len(pf.pos) > 0 && len(args) > 0 && args[0] == "help" {
		fmt.Fprint(c.stdout, usageTextFor(c.stdout, statsUsage))
		return 0
	}
	if _, ok := pf.values["scope"]; ok {
		fmt.Fprintln(c.stderr, "diffwalk stats: --scope is not supported; stats derives the comparison from the work tree (use --base/--head)")
		return 2
	}
	if len(pf.pos) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk stats: unexpected argument %q\n", pf.pos[0])
		return 2
	}
	ignoreWS, wsErr := cliIgnoreWhitespace(pf)
	if wsErr != nil {
		fmt.Fprintf(c.stderr, "diffwalk stats: %v\n", wsErr)
		if errors.Is(wsErr, errWhitespaceFlagsConflict) {
			return 2
		}
		return 1
	}
	sortKey, err := parseStatsSort(pf.values["sort"])
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk stats: %v\n", err)
		return 2
	}
	depth := 1
	if raw, has := pf.values["depth"]; has {
		if !pf.bools["by-dir"] {
			fmt.Fprintln(c.stderr, "diffwalk stats: --depth only applies with --by-dir")
			return 2
		}
		n, derr := parseStatsDepth(raw)
		if derr != nil {
			fmt.Fprintf(c.stderr, "diffwalk stats: %v\n", derr)
			return 2
		}
		depth = n
	}
	byDir := pf.bools["by-dir"]
	byStatus := pf.bools["by-status"]
	byFile := pf.bools["by-file"]
	if byDir && byStatus {
		fmt.Fprintln(c.stderr, "diffwalk stats: --by-dir cannot be combined with --by-status")
		return 2
	}
	if byDir && byFile {
		fmt.Fprintln(c.stderr, "diffwalk stats: --by-dir cannot be combined with --by-file")
		return 2
	}
	if byStatus && byFile {
		fmt.Fprintln(c.stderr, "diffwalk stats: --by-status cannot be combined with --by-file")
		return 2
	}
	grouped := byDir || byStatus || byFile
	if sortKey == "status" && !byStatus && !byFile {
		fmt.Fprintln(c.stderr, "diffwalk stats: --sort status only applies with --by-status or --by-file")
		return 2
	}
	if sortKey == "bookmarks" && !grouped {
		fmt.Fprintln(c.stderr, "diffwalk stats: --sort bookmarks only applies with --by-dir, --by-status or --by-file")
		return 2
	}
	if pf.bools["json"] && pf.bools["jsonl"] {
		fmt.Fprintln(c.stderr, "diffwalk stats: --jsonl cannot be combined with --json")
		return 2
	}
	if pf.bools["jsonl"] && !grouped {
		fmt.Fprintln(c.stderr, "diffwalk stats: --jsonl only applies with --by-dir, --by-status or --by-file")
		return 2
	}
	for _, f := range []string{"limit", "offset"} {
		if _, has := pf.values[f]; has && !grouped {
			fmt.Fprintf(c.stderr, "diffwalk stats: --%s only applies with --by-dir, --by-status or --by-file\n", f)
			return 2
		}
	}
	limit, offset, pageOK := parsePageFlags(c.stderr, "stats", pf)
	if !pageOK {
		return 2
	}
	repo, err := discoverFromDir(c.dir)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk stats: %v\n", err)
		return 1
	}
	spec, err := deriveStatsScope(repo, pf.values["base"], pf.values["head"], pf.values["compare"])
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk stats: %v\n", err)
		return 1
	}
	files, err := statsChangedFiles(repo, spec, c.stderr, ignoreWS)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk stats: %v\n", err)
		return 1
	}
	files = filterFilesByPatterns(files, pathPatterns)
	res := buildStatsResult(spec, files, byDir, depth)
	res.IgnoreWhitespace = ignoreWS
	// Bookmarks of the scope (read-only store; a missing database means
	// none and is never created). Counts cover the listed files only, so a
	// bookmark on a file hidden by --path is not shown in rows.
	var bookmarks map[string]map[string]bool
	db, derr := store.OpenReadOnly(repo)
	if derr != nil {
		fmt.Fprintf(c.stderr, "diffwalk stats: %v\n", derr)
		return 1
	}
	if db.Available() {
		bookmarks = db.LoadBookmarks(spec.key)
	}
	db.Close()
	bookmarksByPath := map[string]int{}
	for path, byAnchor := range bookmarks {
		if n := len(byAnchor); n > 0 {
			bookmarksByPath[path] = n
		}
	}
	res.Bookmarks = statsBookmarkCounts(files, bookmarksByPath)
	if byStatus {
		statuses := buildStatsStatuses(files)
		applyStatusBookmarks(statuses, files, bookmarksByPath)
		sortStatsStatuses(statuses, sortKey, pf.bools["reverse"])
		paged := pageRows(statuses, offset, limit)
		res.ByStatus = true
		res.Statuses = &paged
	}
	if res.Dirs != nil {
		applyDirBookmarks(*res.Dirs, files, bookmarksByPath, depth)
		sortStatsDirs(*res.Dirs, sortKey, pf.bools["reverse"])
		paged := pageRows(*res.Dirs, offset, limit)
		res.Dirs = &paged
	}
	if byFile {
		rows := buildStatsFileRows(files)
		for i := range rows {
			rows[i].Bookmarks = bookmarksByPath[rows[i].Path]
		}
		sortStatsFileRows(rows, sortKey, pf.bools["reverse"])
		paged := pageRows(rows, offset, limit)
		res.ByFile = true
		res.FileRows = &paged
	}
	if _, has := pf.values["limit"]; has {
		res.Limit = &limit
	}
	if _, has := pf.values["offset"]; has {
		res.Offset = &offset
	}
	if pf.bools["json"] {
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(res); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk stats: %v\n", err)
			return 1
		}
		return 0
	}
	if pf.bools["jsonl"] {
		enc := json.NewEncoder(c.stdout)
		if res.Dirs != nil {
			for _, d := range *res.Dirs {
				if err := enc.Encode(d); err != nil {
					fmt.Fprintf(c.stderr, "diffwalk stats: %v\n", err)
					return 1
				}
			}
		}
		if res.Statuses != nil {
			for _, st := range *res.Statuses {
				if err := enc.Encode(st); err != nil {
					fmt.Fprintf(c.stderr, "diffwalk stats: %v\n", err)
					return 1
				}
			}
		}
		if res.FileRows != nil {
			for _, fr := range *res.FileRows {
				if err := enc.Encode(fr); err != nil {
					fmt.Fprintf(c.stderr, "diffwalk stats: %v\n", err)
					return 1
				}
			}
		}
		return 0
	}
	if _, err := io.WriteString(c.stdout, renderStatsText(res, byDir, byStatus, byFile)); err != nil {
		fmt.Fprintf(c.stderr, "diffwalk stats: %v\n", err)
		return 1
	}
	return 0
}

// filterFilesByPatterns keeps the files matching any of the --path globs, in
// their original order. With no patterns the list is returned unchanged.
func filterFilesByPatterns(files []diff.FileEntry, patterns []string) []diff.FileEntry {
	if len(patterns) == 0 {
		return files
	}
	out := make([]diff.FileEntry, 0, len(files))
	for i := range files {
		for _, pat := range patterns {
			if matchMarkGlob(files[i].Path, pat) {
				out = append(out, files[i])
				break
			}
		}
	}
	return out
}

// buildStatsResult aggregates the changed files into totals, the
// attention/low split and, when byDir is set, the directory table grouped by
// the first depth path segments (statsDirKeyDepth). The directory table is always initialized to an empty slice when
// byDir is set so the JSON output carries "dirs": [].
func buildStatsResult(spec scopeSpec, files []diff.FileEntry, byDir bool, depth int) statsResult {
	res := statsResult{
		Base: spec.baseRef.Label(), Head: spec.head.Label(),
		BaseRev: spec.baseRef.Rev(), HeadRev: spec.head.Rev(),
		Compare: spec.mode.String(),
		Files:   statsFilesJSON{Total: len(files)},
	}
	dirs := map[string]*statsDirJSON{}
	for _, f := range files {
		res.Added += f.Added
		res.Deleted += f.Deleted
		if f.LowAttention {
			res.Files.LowAttention++
			res.Low.Files++
			res.Low.Added += f.Added
			res.Low.Deleted += f.Deleted
		} else {
			res.Attention.Files++
			res.Attention.Added += f.Added
			res.Attention.Deleted += f.Deleted
		}
		if !byDir {
			continue
		}
		key := statsDirKeyDepth(f.Path, depth)
		d := dirs[key]
		if d == nil {
			d = &statsDirJSON{Dir: key}
			dirs[key] = d
		}
		d.Files++
		d.Added += f.Added
		d.Deleted += f.Deleted
		if f.LowAttention {
			d.LowAttention++
		}
	}
	if byDir {
		list := make([]statsDirJSON, 0, len(dirs))
		for _, d := range dirs {
			list = append(list, *d)
		}
		sort.Slice(list, func(i, j int) bool { return list[i].Dir < list[j].Dir })
		res.Dirs = &list
	}
	return res
}

// fileStatusKey returns the status letter used to group a file in
// --by-status: the same letter the file tree/list shows (A/M/D/R/?; a
// zero-value Status displays as M, matching statusOf).
func fileStatusKey(st diff.Status) string {
	if st == 0 {
		return "M"
	}
	if k := st.String(); k != "" && k != "\x00" {
		return k
	}
	return "?"
}

// buildStatsStatuses aggregates files by status letter, sorted by status name
// so the default --sort path order is ascending letters.
func buildStatsStatuses(files []diff.FileEntry) []statsStatusJSON {
	byKey := map[string]*statsStatusJSON{}
	for _, f := range files {
		key := fileStatusKey(f.Status)
		row := byKey[key]
		if row == nil {
			row = &statsStatusJSON{Status: key}
			byKey[key] = row
		}
		row.Files++
		row.Added += f.Added
		row.Deleted += f.Deleted
		if f.LowAttention {
			row.LowAttention++
		}
	}
	list := make([]statsStatusJSON, 0, len(byKey))
	for _, row := range byKey {
		list = append(list, *row)
	}
	sort.Slice(list, func(i, j int) bool {
		ri, rj := fileStatusRank(list[i].Status), fileStatusRank(list[j].Status)
		if ri != rj {
			return ri < rj
		}
		return list[i].Status < list[j].Status
	})
	return list
}

// statsSortKeys are the accepted --sort values for stats.
var statsSortKeys = []string{"path", "files", "added", "deleted", "low", "avg", "attention", "status", "bookmarks"}

// parseStatsDepth validates --depth: a positive integer.
func parseStatsDepth(raw string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || n < 1 {
		return 0, fmt.Errorf("--depth needs a positive integer (got %q)", raw)
	}
	return n, nil
}

// parseStatsSort validates stats' --sort value; an empty value means the
// default path order.
func parseStatsSort(raw string) (string, error) {
	v := strings.ToLower(strings.TrimSpace(raw))
	if v == "" {
		return "path", nil
	}
	for _, k := range statsSortKeys {
		if v == k {
			return k, nil
		}
	}
	return "", fmt.Errorf("unknown --sort %q (use %s)", raw, strings.Join(statsSortKeys, ", "))
}

// statsGroupRow is the shared shape of one --by-dir/--by-status row (name
// plus counts), so both use the same ordering rules.
type statsGroupRow struct {
	name                                string
	status                              string // status letter for --by-file rows
	files, added, deleted, lowAttention int
	bookmarks                           int
	rank                                int // name comparator: status rank for --by-status
	orig                                int // original slice index, so sort-back never collapses duplicates
}

// sortStatsGroupRows orders rows in place: name ascending (default, and the
// tie break; rank first when set) or files/added/deleted/low/avg/attention
// descending; reverse flips the final order (ties included).
func sortStatsGroupRows(rows []statsGroupRow, key string, reverse bool) {
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		switch key {
		case "files":
			if a.files != b.files {
				return a.files > b.files
			}
		case "added":
			if a.added != b.added {
				return a.added > b.added
			}
		case "deleted":
			if a.deleted != b.deleted {
				return a.deleted > b.deleted
			}
		case "low":
			if a.lowAttention != b.lowAttention {
				return a.lowAttention > b.lowAttention
			}
		case "avg":
			// Average changed lines per file: compare ca/fa vs cb/fb by
			// cross-multiplying in int64 (each operand widened before adding)
			// so equal averages tie exactly instead of drifting on rounding.
			// Rows built by buildStatsResult always have Files >= 1.
			ca, cb := int64(a.added)+int64(a.deleted), int64(b.added)+int64(b.deleted)
			if lhs, rhs := ca*int64(b.files), cb*int64(a.files); lhs != rhs {
				return lhs > rhs
			}
		case "attention":
			aa, ab := a.files-a.lowAttention, b.files-b.lowAttention
			if aa != ab {
				return aa > ab
			}
		case "status":
			// Status letters order by the file list's rank (A, D, M, R, then
			// ?), the same as --by-status rows, never by raw byte order.
			if ra, rb := fileStatusRank(a.status), fileStatusRank(b.status); ra != rb {
				return ra < rb
			}
			// Ties fall through to name (path for --by-file rows).
		case "bookmarks":
			if a.bookmarks != b.bookmarks {
				return a.bookmarks > b.bookmarks
			}
		}
		if a.rank != b.rank {
			return a.rank < b.rank
		}
		return a.name < b.name
	})
	if reverse {
		for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
			rows[i], rows[j] = rows[j], rows[i]
		}
	}
}

// sortStatsDirs orders the --by-dir rows (see sortStatsGroupRows).
func sortStatsDirs(dirs []statsDirJSON, key string, reverse bool) {
	orig := append([]statsDirJSON(nil), dirs...)
	rows := make([]statsGroupRow, len(orig))
	for i, d := range orig {
		rows[i] = statsGroupRow{name: d.Dir, files: d.Files, added: d.Added, deleted: d.Deleted, lowAttention: d.LowAttention, bookmarks: d.Bookmarks, orig: i}
	}
	sortStatsGroupRows(rows, key, reverse)
	for i, r := range rows {
		dirs[i] = orig[r.orig]
	}
}

// sortStatsStatuses orders the --by-status rows (see sortStatsGroupRows).
func sortStatsStatuses(statuses []statsStatusJSON, key string, reverse bool) {
	orig := append([]statsStatusJSON(nil), statuses...)
	rows := make([]statsGroupRow, len(orig))
	for i, st := range orig {
		rows[i] = statsGroupRow{name: st.Status, files: st.Files, added: st.Added, deleted: st.Deleted, lowAttention: st.LowAttention, bookmarks: st.Bookmarks, rank: fileStatusRank(st.Status), orig: i}
	}
	sortStatsGroupRows(rows, key, reverse)
	for i, r := range rows {
		statuses[i] = orig[r.orig]
	}
}

// buildStatsFileRows turns the filtered changed files into --by-file rows in
// their original order.
func buildStatsFileRows(files []diff.FileEntry) []statsFileRowJSON {
	rows := make([]statsFileRowJSON, 0, len(files))
	for _, f := range files {
		status := fileStatusKey(f.Status)
		rows = append(rows, statsFileRowJSON{
			Path: f.Path, Status: status, Added: f.Added, Deleted: f.Deleted,
			LowAttention: f.LowAttention,
		})
	}
	return rows
}

// sortStatsFileRows orders --by-file rows with the shared row comparator
// (path/status ascending, counts descending, reverse flips the final order).
func sortStatsFileRows(rows []statsFileRowJSON, key string, reverse bool) {
	orig := append([]statsFileRowJSON(nil), rows...)
	gr := make([]statsGroupRow, len(orig))
	for i, r := range orig {
		gr[i] = statsGroupRow{name: r.Path, status: r.Status, files: 1, added: r.Added, deleted: r.Deleted, lowAttention: b2i(r.LowAttention), bookmarks: r.Bookmarks, orig: i}
	}
	sortStatsGroupRows(gr, key, reverse)
	for i, r := range gr {
		rows[i] = orig[r.orig]
	}
}

// statsBookmarkCounts totals the bookmarks of files (listed rows only) and
// counts how many of them carry at least one bookmark.
func statsBookmarkCounts(files []diff.FileEntry, byPath map[string]int) statsBookmarksJSON {
	var out statsBookmarksJSON
	for _, f := range files {
		if n := byPath[f.Path]; n > 0 {
			out.Total += n
			out.Files++
		}
	}
	return out
}

// applyStatusBookmarks fills each --by-status row's bookmark count from the
// listed files.
func applyStatusBookmarks(statuses []statsStatusJSON, files []diff.FileEntry, byPath map[string]int) {
	byKey := map[string]*statsStatusJSON{}
	for i := range statuses {
		byKey[statuses[i].Status] = &statuses[i]
	}
	for _, f := range files {
		if n := byPath[f.Path]; n > 0 {
			if row := byKey[fileStatusKey(f.Status)]; row != nil {
				row.Bookmarks += n
			}
		}
	}
}

// applyDirBookmarks fills each --by-dir row's bookmark count from the listed
// files under its depth-grouped key.
func applyDirBookmarks(dirs []statsDirJSON, files []diff.FileEntry, byPath map[string]int, depth int) {
	byKey := map[string]*statsDirJSON{}
	for i := range dirs {
		byKey[dirs[i].Dir] = &dirs[i]
	}
	for _, f := range files {
		if n := byPath[f.Path]; n > 0 {
			if row := byKey[statsDirKeyDepth(f.Path, depth)]; row != nil {
				row.Bookmarks += n
			}
		}
	}
}

// deriveStatsScope is deriveScope with the TUI's empty-base fallback: in a
// repository with no main/master/remote branch AutoBase() is empty and the
// TUI compares HEAD with the working tree; deriveScope rejects that, so
// stats resolves base to HEAD instead of failing.
func deriveStatsScope(repo *git.Repository, baseFlag, headFlag, compareFlag string) (scopeSpec, error) {
	spec, err := deriveScope(repo, baseFlag, headFlag, compareFlag)
	if err == nil {
		return spec, nil
	}
	cfg, cfgErr := config.Load()
	if cfgErr != nil {
		return scopeSpec{}, err
	}
	if baseFlag != "" || envOrConfig("DIFFWALK_BASE", cfg.Base) != "" {
		return scopeSpec{}, err
	}
	if compareFlag == "" {
		compareFlag = envOrConfig("DIFFWALK_COMPARE", cfg.Compare)
	}
	mode, merr := git.ParseCompareMode(compareFlag)
	if merr != nil {
		return scopeSpec{}, merr
	}
	baseRef, berr := resolveRefArg(repo, "HEAD")
	if berr != nil {
		return scopeSpec{}, err // keep the original error when HEAD is unresolvable too
	}
	var head git.Ref
	if headFlag != "" {
		var herr error
		head, herr = resolveRefArg(repo, headFlag)
		if herr != nil {
			return scopeSpec{}, fmt.Errorf("--head %q: %w", headFlag, herr)
		}
	}
	headBranch := repo.HeadBranchName()
	key, mr := store.ReviewIdentity(repo, mode, baseRef, head, headBranch)
	kind := "range"
	if mr {
		kind = "mr"
	}
	baseCommit := store.BaselineCommit(repo, mode, baseRef, head)
	return scopeSpec{key: key, mode: mode, kind: kind, base: baseCommit, baseRef: baseRef, head: head, derived: true}, nil
}

// statsChangedFiles lists the changed files of spec with the TUI's ignore
// rules. Unlike changedFilesForSpec it does not compute content fingerprints
// (stats only needs counts), which avoids one git ls-tree/hash-object call
// per changed file.
func statsChangedFiles(repo *git.Repository, spec scopeSpec, stderr io.Writer, ignoreWS bool) ([]diff.FileEntry, error) {
	var repoDir string
	if repo != nil {
		repoDir = repo.Dir
	}
	rules, ierr := diff.LoadEffectiveIgnoreRules(diff.IgnoreConfigPath(), repoDir)
	if ierr != nil {
		fmt.Fprintf(stderr, "diffwalk stats: ignore config: %v\n", ierr)
	}
	return repo.ListChangedOpts(spec.mode, spec.baseRef.Rev(), spec.head.Rev(), rules.Match, ignoreWS)
}

// statsDirKeyDepth groups a repo-relative path under its first depth path
// segments joined with "/"; root files use "." and a file with fewer segments
// than depth is grouped under its actual parent directory.
func statsDirKeyDepth(path string, depth int) string {
	if depth < 1 {
		depth = 1
	}
	segs := strings.Split(path, "/")
	if len(segs) < 2 {
		return "."
	}
	n := depth
	if n > len(segs)-1 {
		n = len(segs) - 1
	}
	return strings.Join(segs[:n], "/")
}

func pluralFiles(n int) string {
	if n == 1 {
		return "1 file"
	}
	return fmt.Sprintf("%d files", n)
}

// plusPrefix formats a count with a leading "+"; minusPrefix formats a count
// with a leading "-". Both are used for the added/deleted display so zero
// still shows its column sign ("+0" / "-0").
func plusPrefix(n int) string  { return fmt.Sprintf("+%d", n) }
func minusPrefix(n int) string { return fmt.Sprintf("-%d", n) }

// renderStatsText formats the text report: the summary block and, when
// byDir or byStatus is set and there are files, the aligned table.
func renderStatsText(res statsResult, byDir, byStatus, byFile bool) string {
	// byDir/byStatus are only true when the rows were populated; the caller
	// passes the flags so an empty change set still skips the table.
	if res.Files.Total == 0 {
		return "no files\n"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "files     : %d (%d low-attention)\n", res.Files.Total, res.Files.LowAttention)
	fmt.Fprintf(&b, "added     : %s\n", plusPrefix(res.Added))
	fmt.Fprintf(&b, "deleted   : %s\n", minusPrefix(res.Deleted))
	fmt.Fprintf(&b, "attention : %s  (%s %s)\n", pluralFiles(res.Attention.Files), plusPrefix(res.Attention.Added), minusPrefix(res.Attention.Deleted))
	fmt.Fprintf(&b, "low       : %s  (%s %s)\n", pluralFiles(res.Low.Files), plusPrefix(res.Low.Added), minusPrefix(res.Low.Deleted))
	showBooks := res.Bookmarks.Total > 0
	if showBooks {
		fmt.Fprintf(&b, "bookmarks : %d (%s)\n", res.Bookmarks.Total, pluralFiles(res.Bookmarks.Files))
	}
	if byDir && res.Dirs != nil {
		b.WriteString("\n")
		rows := make([][5]string, 0, len(*res.Dirs))
		for _, d := range *res.Dirs {
			rows = append(rows, [5]string{d.Dir, fmt.Sprint(d.Files), plusPrefix(d.Added), minusPrefix(d.Deleted), fmt.Sprint(d.LowAttention)})
		}
		if showBooks {
			writeStatsTableBookmarks(&b, "dir", rows, dirBookmarkCells(*res.Dirs))
		} else {
			writeStatsTable(&b, "dir", rows)
		}
	}
	if byStatus && res.Statuses != nil {
		b.WriteString("\n")
		rows := make([][5]string, 0, len(*res.Statuses))
		for _, st := range *res.Statuses {
			rows = append(rows, [5]string{st.Status, fmt.Sprint(st.Files), plusPrefix(st.Added), minusPrefix(st.Deleted), fmt.Sprint(st.LowAttention)})
		}
		if showBooks {
			writeStatsTableBookmarks(&b, "status", rows, statusBookmarkCells(*res.Statuses))
		} else {
			writeStatsTable(&b, "status", rows)
		}
	}
	if byFile && res.FileRows != nil {
		b.WriteString("\n")
		rows := make([][5]string, 0, len(*res.FileRows))
		for _, fr := range *res.FileRows {
			low := "0"
			if fr.LowAttention {
				low = "1"
			}
			rows = append(rows, [5]string{fr.Path, fr.Status, plusPrefix(fr.Added), minusPrefix(fr.Deleted), low})
		}
		if showBooks {
			writeStatsTableBookmarksHeader(&b, [5]string{"path", "status", "added", "deleted", "low"}, rows, fileBookmarkCells(*res.FileRows))
		} else {
			writeStatsTableHeader(&b, [5]string{"path", "status", "added", "deleted", "low"}, rows)
		}
	}
	return b.String()
}

// writeStatsTable renders a five-column breakdown table (header + rows) with
// right-aligned numbers under fixed minimum column widths; the first column is
// left-aligned and the rest are right-aligned, with trailing spaces trimmed.
func writeStatsTable(b *strings.Builder, header string, rows [][5]string) {
	writeStatsTableHeader(b, [5]string{header, "files", "added", "deleted", "low"}, rows)
}

// writeStatsTableHeader is writeStatsTable with an explicit header row (the
// --by-file table uses path/status/added/deleted/low).
func writeStatsTableHeader(b *strings.Builder, head [5]string, rows [][5]string) {
	widths := [5]int{5, 5, 5, 5, 5}
	for i, h := range head {
		if w := ansi.StringWidth(h); w > widths[i] {
			widths[i] = w
		}
	}
	for _, cells := range rows {
		for i, c := range cells {
			if w := ansi.StringWidth(c); w > widths[i] {
				widths[i] = w
			}
		}
	}
	writeRow := func(cells [5]string) {
		var line strings.Builder
		for i, c := range cells {
			if i > 0 {
				line.WriteString("  ")
			}
			pad := widths[i] - ansi.StringWidth(c)
			if pad < 0 {
				pad = 0
			}
			if i > 0 {
				line.WriteString(strings.Repeat(" ", pad))
			}
			line.WriteString(c)
			if i == 0 {
				line.WriteString(strings.Repeat(" ", pad))
			}
		}
		b.WriteString(strings.TrimRight(line.String(), " "))
		b.WriteByte('\n')
	}
	writeRow(head)
	for _, cells := range rows {
		writeRow(cells)
	}
}

// dirBookmarkCells extracts the bookmark counts of --by-dir rows as a
// trailing column.
func dirBookmarkCells(dirs []statsDirJSON) []string {
	out := make([]string, len(dirs))
	for i, d := range dirs {
		out[i] = fmt.Sprint(d.Bookmarks)
	}
	return out
}

// statusBookmarkCells extracts the bookmark counts of --by-status rows.
func statusBookmarkCells(statuses []statsStatusJSON) []string {
	out := make([]string, len(statuses))
	for i, st := range statuses {
		out[i] = fmt.Sprint(st.Bookmarks)
	}
	return out
}

// fileBookmarkCells extracts the bookmark counts of --by-file rows.
func fileBookmarkCells(rows []statsFileRowJSON) []string {
	out := make([]string, len(rows))
	for i, r := range rows {
		out[i] = fmt.Sprint(r.Bookmarks)
	}
	return out
}

func writeStatsTableBookmarks(b *strings.Builder, header string, rows [][5]string, books []string) {
	writeStatsTableBookmarksHeader(b, [5]string{header, "files", "added", "deleted", "low"}, rows, books)
}

// writeStatsTableBookmarksHeader renders the breakdown table with an extra
// trailing bookmarks column (only shown when the scope has bookmarks, so the
// no-bookmark text output stays byte-identical to the old format).
func writeStatsTableBookmarksHeader(b *strings.Builder, head [5]string, rows [][5]string, books []string) {
	widths := [6]int{5, 5, 5, 5, 5, 9}
	head6 := [6]string{head[0], head[1], head[2], head[3], head[4], "bookmarks"}
	for i, h := range head6 {
		if w := ansi.StringWidth(h); w > widths[i] {
			widths[i] = w
		}
	}
	for ri, cells := range rows {
		for i, c := range cells {
			if w := ansi.StringWidth(c); w > widths[i] {
				widths[i] = w
			}
		}
		if ri < len(books) {
			if w := ansi.StringWidth(books[ri]); w > widths[5] {
				widths[5] = w
			}
		}
	}
	writeRow := func(cells [6]string) {
		var line strings.Builder
		for i, c := range cells {
			if i > 0 {
				line.WriteString("  ")
			}
			pad := widths[i] - ansi.StringWidth(c)
			if pad < 0 {
				pad = 0
			}
			if i > 0 {
				line.WriteString(strings.Repeat(" ", pad))
			}
			line.WriteString(c)
			if i == 0 {
				line.WriteString(strings.Repeat(" ", pad))
			}
		}
		b.WriteString(strings.TrimRight(line.String(), " "))
		b.WriteByte('\n')
	}
	writeRow(head6)
	for ri, cells := range rows {
		book := ""
		if ri < len(books) {
			book = books[ri]
		}
		writeRow([6]string{cells[0], cells[1], cells[2], cells[3], cells[4], book})
	}
}
