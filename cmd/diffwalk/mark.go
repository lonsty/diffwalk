package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
	"github.com/lonsty/diffwalk/internal/store"
)

// markCLI holds the injectable environment for `diffwalk mark`.
type markCLI struct {
	stdout io.Writer
	stderr io.Writer
	stdin  io.Reader // used by add/remove --stdin
	dir    string    // working directory used for repository discovery
}

var markSubSummaries = [][2]string{{"list", "list changed files with their review state"}, {"add", "mark changed files reviewed"}, {"remove", "unmark changed files"}, {"clear", "drop every stored mark of the scope"}, {"prune", "drop only the scope's stale marks"}}

var markUsage = legacyGroupDoc("diffwalk mark — manage reviewed marks", legacyMarkUsage, markSubSummaries)

// markSubDoc is the per-subcommand help document (same text as mark <sub> --help).
func markSubDoc(sub string) usageDoc {
	return legacySubDoc("mark", "diffwalk mark "+sub+" — "+subUsageSummary(markSubSummaries, sub), legacyMarkUsage, sub, subNames(markSubSummaries))
}

const legacyMarkUsage = `usage:
  diffwalk mark list [--json|--jsonl|--count [--json]] [--reviewed|--unreviewed] [--low-attention] [--path PATTERN]... [--sort KEY] [--reverse] [--limit N] [--offset N] [--ignore-whitespace|--no-ignore-whitespace] [--base REF] [--head REF] [--compare MODE]
  diffwalk mark list --stale [--json|--jsonl] [--base REF] [--head REF] [--compare MODE]
  diffwalk mark list --scope KEY [--json|--jsonl]
  diffwalk mark add [PATH...] [--all] [--path PATTERN]... [--stdin] [--null] [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]
  diffwalk mark remove [PATH...] [--all] [--path PATTERN]... [--stdin] [--null] [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]
  diffwalk mark clear [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]
  diffwalk mark prune [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]

Review marks (the "reviewed" state shown in the tree) are stored per scope
with both-sided content fingerprints, the same way the TUI stores them: a
mark stops applying when the file's content changes.

list prints every changed file of the current comparison with its review
state (text: "<reviewed|unreviewed>  <status>  <path>  +A -D"); --reviewed and
--unreviewed narrow the list (mutually exclusive), --low-attention keeps only
low-attention files, --path PATTERN (repeatable; gitignore-style glob, * and ?
within one segment, ** across segments, case-sensitive; each flag is one whole
pattern, no comma split; patterns form a union) keeps only matching paths
(rejected with --stale and --scope), and --json prints one object with scope/base/head/compare,
optional baseline (the scope's recorded baseline commit, first 8 characters,
omitted when none is recorded), counts (including lowAttention, over the
listed view's changed files) and the files array; --count prints "<N> files" and with
--json {total,reviewed,unreviewed,lowAttention} counted over the filtered rows
before paging (rejected with --jsonl, --stale and --scope); --jsonl prints one compact JSON object per file
row in the same order (--stale: {"path":...,"stale":true} per path, --scope:
{"path":...,"stored":true} per path; no matches print nothing) and cannot be
combined with --json; --sort path|size|added|deleted|status|low|reviewed|unreviewed
orders the file rows (size/added/deleted descending, status ascending, low /
reviewed / unreviewed putting matching files first, ties by path; comments,
open, outdated and unresolved are only supported by comment review) and --reverse flips the final order (not
with --stale or --scope). --limit N (positive integer) and --offset N
(non-negative integer) page the filtered, sorted file rows in text, --json
and --jsonl; the counts (reviewed, unreviewed, lowAttention) stay the full filtered totals and --json adds
limit/offset when given (out-of-range pages print no rows); they are
rejected with --stale and --scope (exit 2). --ignore-whitespace /
--no-ignore-whitespace (mutually exclusive) hide files whose changes are
whitespace-only (git -w), or force the full change set, overriding the
DIFFWALK_WHITESPACE default; they apply to the plain list only (exit 2 with
--stale or --scope) and --json adds "ignoreWhitespace": true when active.
--stale lists
the stored marks that no longer
verify (fingerprint changed or path left the change list) as "<path>  stale"
(--json: stale:true and paths); --scope KEY lists every stored mark of an
explicit scope as "<path>  stored" without deriving the comparison (--json:
stored:true and paths). --stale and --scope are mutually exclusive with the
filters above.

add marks the named changed files reviewed, remove unmarks them, and clear
drops every stored mark of the scope (including stale marks of files no
longer in the change list); --all applies add/remove to every changed file.
--path PATTERN (repeatable, mutually exclusive with explicit paths and --all)
selects changed files matching a glob: * and ? within one path segment, **
across segments, case-sensitive; no match prints "no files match PATTERN" and
exits 0; --stdin paths combine with the matches (union).
prune drops only the scope's stale marks (fingerprint changed or path left
the change list, the same set as list --stale) and keeps still-valid marks;
--dry-run prints "<path>  would be pruned" without writing, --json prints
{action:"pruned", scope, paths, count} (with dryRun when previewing), and
with no stale marks it prints "no files" and writes nothing.
Paths are resolved against the working directory and must be changed files of
the current comparison. --stdin appends paths read from standard input
(newline-separated, trimmed; a line starting with "{" is parsed as a JSONL
object whose "path" field is taken, and the other mark list --jsonl fields
status/added/deleted/lowAttention/reviewed/stale/stored are accepted (any JSON
type) and ignored, so "mark list --jsonl | mark add --stdin" works; unknown fields, duplicate keys or an empty path
exit 2 naming the line; with --null NUL-separated and verbatim, for
"git diff -z --name-only"); --null needs --stdin, cannot be combined with
--json, and NUL-terminates text rows. --all is mutually exclusive with paths
and --stdin. --dry-run prints what would change without writing the store;
list and --dry-run never create the database.

The comparison is derived from the work tree like the TUI and the comment CLI
(DIFFWALK_BASE and DIFFWALK_COMPARE provide defaults); add/remove/clear/prune
do not take --scope because they need the current change list and fingerprints.
Every subcommand accepts -h/--help and prints this usage on stdout (exit 0).
`

func runMarkCLI(args []string) int {
	c := &markCLI{stdout: os.Stdout, stderr: os.Stderr, stdin: os.Stdin}
	if len(args) == 0 {
		fmt.Fprint(c.stderr, usageTextFor(c.stderr, markUsage))
		return 2
	}
	return c.run(args)
}

func (c *markCLI) run(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(c.stderr, usageTextFor(c.stderr, markUsage))
		return 2
	}
	sub := args[0]
	rest := args[1:]
	switch sub {
	case "help", "-h", "--help", "-?":
		fmt.Fprint(c.stdout, usageTextFor(c.stdout, markUsage))
		return 0
	case "list":
		return c.cmdList(rest)
	case "add":
		return c.cmdSet(rest, true)
	case "remove":
		return c.cmdSet(rest, false)
	case "clear":
		return c.cmdClear(rest)
	case "prune":
		return c.cmdPrune(rest)
	default:
		fmt.Fprintf(c.stderr, "diffwalk mark: unknown subcommand %q%s\n\n%s", sub, suggestNote(sub, append(subNames(markSubSummaries), "help")), usageTextFor(c.stderr, markUsage))
		return 2
	}
}

// markFileJSON is one file entry of `mark list --json`.
type markFileJSON struct {
	Path         string `json:"path"`
	Status       string `json:"status"`
	Added        int    `json:"added"`
	Deleted      int    `json:"deleted"`
	LowAttention bool   `json:"lowAttention"`
	Reviewed     bool   `json:"reviewed"`
}

type markListResult struct {
	Scope        string         `json:"scope"`
	Base         string         `json:"base"`
	Head         string         `json:"head"`
	Compare      string         `json:"compare"`
	Baseline     string         `json:"baseline,omitempty"`
	Total        int            `json:"total"`
	Reviewed     int            `json:"reviewed"`
	Unreviewed   int            `json:"unreviewed"`
	LowAttention int            `json:"lowAttention"`
	Files        []markFileJSON `json:"files"`
	Limit        *int           `json:"limit,omitempty"`
	Offset       *int           `json:"offset,omitempty"`
	// IgnoreWhitespace is emitted only when the whitespace-ignoring view is
	// active (flag or DIFFWALK_WHITESPACE).
	IgnoreWhitespace bool `json:"ignoreWhitespace,omitempty"`
}

// markCountResult is `mark list --count --json`: the reviewed/unreviewed/
// lowAttention counts of the filtered rows (before paging).
type markCountResult struct {
	Total        int `json:"total"`
	Reviewed     int `json:"reviewed"`
	Unreviewed   int `json:"unreviewed"`
	LowAttention int `json:"lowAttention"`
}

type markSetResult struct {
	Action string   `json:"action"`
	Scope  string   `json:"scope"`
	Paths  []string `json:"paths"`
	Count  int      `json:"count"`
	DryRun bool     `json:"dryRun,omitempty"`
}

// markStaleResult is `mark list --stale --json`: the stored marks of the
// current scope that no longer verify (fingerprint changed or path left the
// change list).
type markStaleResult struct {
	Scope   string   `json:"scope"`
	Base    string   `json:"base"`
	Head    string   `json:"head"`
	Compare string   `json:"compare"`
	Total   int      `json:"total"`
	Stale   bool     `json:"stale"`
	Paths   []string `json:"paths"`
}

// markStoredResult is `mark list --scope KEY --json`: every path with a stored
// mark in the explicit scope, without fingerprint verification.
type markStoredResult struct {
	Scope  string   `json:"scope"`
	Stored bool     `json:"stored"`
	Total  int      `json:"total"`
	Paths  []string `json:"paths"`
}

// markPathLineJSON is one line of `mark list --stale --jsonl` / `--scope
// --jsonl`: the flag-specific boolean marks whether the line is a stale or a
// stored entry.
type markPathLineJSON struct {
	Path   string `json:"path"`
	Stale  bool   `json:"stale,omitempty"`
	Stored bool   `json:"stored,omitempty"`
}

// markState is the resolved comparison plus the changed files and their
// current review marks, shared by all mark subcommands.
type markState struct {
	repo       *git.Repository
	spec       scopeSpec
	baseCommit string

	files  []diff.FileEntry
	fps    map[string]string
	marked map[string]bool
	// stored lists every path with a stored mark in the scope (including
	// stale fingerprints and paths no longer in the change list), read from
	// the same read-only snapshot as marked.
	stored []string
}

// changedFilesForSpec loads the changed files of spec with the same ignore
// rules the TUI uses and computes their two-sided review fingerprints. An
// unreadable ignore config is reported to stderr (prefixed with sub) and
// falls back to the defaults, matching the TUI.
func changedFilesForSpec(sub string, stderr io.Writer, repo *git.Repository, spec scopeSpec, ignoreWS bool) ([]diff.FileEntry, map[string]string, error) {
	var repoDir string
	if repo != nil {
		repoDir = repo.Dir
	}
	rules, ierr := diff.LoadEffectiveIgnoreRules(diff.IgnoreConfigPath(), repoDir)
	if ierr != nil {
		fmt.Fprintf(stderr, "%s: ignore config: %v\n", sub, ierr)
	}
	files, err := repo.ListChangedOpts(spec.mode, spec.baseRef.Rev(), spec.head.Rev(), rules.Match, ignoreWS)
	if err != nil {
		return nil, nil, err
	}
	paths := make([]string, 0, len(files))
	for i := range files {
		paths = append(paths, files[i].Path)
	}
	return files, store.PathFingerprints(repo, spec.base, spec.head, paths), nil
}

// resolveMarkState derives the current comparison, lists the changed files
// with the same ignore rules the TUI uses, and loads the review marks with
// the same fingerprint check. It opens the database read-only and never
// creates it, so list and --dry-run do not write anything. On error it
// writes to stderr and returns nil.
func (c *markCLI) resolveMarkState(sub string, pf parsedFlags, ignoreWS bool) (*markState, int) {
	if _, ok := pf.values["scope"]; ok {
		fmt.Fprintf(c.stderr, "diffwalk mark %s: --scope is not supported; mark commands derive the current comparison from the work tree (use --base/--head)\n", sub)
		return nil, 2
	}
	repo, err := discoverFromDir(c.dir)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk mark %s: %v\n", sub, err)
		return nil, 1
	}
	spec, err := deriveScope(repo, pf.values["base"], pf.values["head"], pf.values["compare"])
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk mark %s: %v\n", sub, err)
		return nil, 1
	}
	return c.resolveMarkStateFor(sub, pf, repo, spec, ignoreWS)
}

// resolveMarkStateFor completes the state load for an already-discovered
// repository and derived scope (used by cmdSet after reading stdin). ignoreWS
// hides whitespace-only changed files from the listed files; only the plain
// mark list passes true.
func (c *markCLI) resolveMarkStateFor(sub string, pf parsedFlags, repo *git.Repository, spec scopeSpec, ignoreWS bool) (*markState, int) {
	db, err := store.OpenReadOnly(repo)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk mark %s: %v\n", sub, err)
		return nil, 1
	}
	defer db.Close()
	files, fps, err := changedFilesForSpec("diffwalk mark "+sub, c.stderr, repo, spec, ignoreWS)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk mark %s: %v\n", sub, err)
		return nil, 1
	}
	paths := make([]string, 0, len(files))
	for i := range files {
		paths = append(paths, files[i].Path)
	}
	marked := db.LoadMarks(spec.key, paths, fps)
	stored := db.MarkedPaths(spec.key)
	return &markState{repo: repo, spec: spec, baseCommit: spec.base, files: files, fps: fps, marked: marked, stored: stored}, 0
}

func (c *markCLI) cmdList(args []string) int {
	if hasHelpFlag(args) {
		fmt.Fprint(c.stdout, usageDocTextFor(c.stdout, markSubDoc("list")))
		return 0
	}
	// --path patterns are pulled out before flag parsing, matching
	// mark add/remove --path and stats --path (one whole glob per flag, no
	// comma split); several paths form a union.
	pathPatterns, rest, perr := extractMarkPaths(args)
	if perr != nil {
		fmt.Fprintf(c.stderr, "diffwalk mark list: %v\n", perr)
		return 2
	}
	for _, pat := range pathPatterns {
		if verr := validateMarkGlob(pat); verr != nil {
			fmt.Fprintf(c.stderr, "diffwalk mark list: --path %q: %v\n", pat, verr)
			return 2
		}
	}
	pf, err := parseFlags(rest, []string{"scope", "base", "head", "compare", "sort", "limit", "offset"}, []string{"json", "jsonl", "count", "reviewed", "unreviewed", "low-attention", "stale", "reverse", "ignore-whitespace", "no-ignore-whitespace"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk mark list: %v\n", err)
		return 2
	}
	if len(pf.pos) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk mark list: unexpected argument %q\n", pf.pos[0])
		return 2
	}
	if pf.bools["jsonl"] && pf.bools["json"] {
		fmt.Fprintln(c.stderr, "diffwalk mark list: --jsonl cannot be combined with --json")
		return 2
	}
	if pf.bools["count"] && pf.bools["jsonl"] {
		fmt.Fprintln(c.stderr, "diffwalk mark list: --count cannot be combined with --jsonl")
		return 2
	}
	if pf.bools["count"] && pf.bools["stale"] {
		fmt.Fprintln(c.stderr, "diffwalk mark list: --count cannot be combined with --stale")
		return 2
	}
	if pf.bools["count"] {
		if _, ok := pf.values["scope"]; ok {
			fmt.Fprintln(c.stderr, "diffwalk mark list: --count cannot be combined with --scope")
			return 2
		}
	}
	if pf.bools["reviewed"] && pf.bools["unreviewed"] {
		fmt.Fprintln(c.stderr, "diffwalk mark list: --reviewed and --unreviewed are mutually exclusive")
		return 2
	}
	ignoreWS, wsErr := cliIgnoreWhitespace(pf)
	if wsErr != nil {
		fmt.Fprintf(c.stderr, "diffwalk mark list: %v\n", wsErr)
		if errors.Is(wsErr, errWhitespaceFlagsConflict) {
			return 2
		}
		return 1
	}
	_, hasSort := pf.values["sort"]
	switch strings.ToLower(strings.TrimSpace(pf.values["sort"])) {
	case "comments", "open", "outdated", "unresolved":
		fmt.Fprintf(c.stderr, "diffwalk mark list: --sort %s is only supported by comment review\n", strings.ToLower(strings.TrimSpace(pf.values["sort"])))
		return 2
	}
	sortKey, err := parseFileSort("mark list", pf.values["sort"], markListSortKeys)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk mark list: %v\n", err)
		return 2
	}
	limit, offset, pageOK := parsePageFlags(c.stderr, "mark list", pf)
	if !pageOK {
		return 2
	}
	reverse := pf.bools["reverse"]
	_, hasLimit := pf.values["limit"]
	_, hasOffset := pf.values["offset"]
	_, hasScope := pf.values["scope"]
	hasWSFlag := pf.bools["ignore-whitespace"] || pf.bools["no-ignore-whitespace"]
	if pf.bools["stale"] {
		if len(pathPatterns) > 0 {
			fmt.Fprintln(c.stderr, "diffwalk mark list: --path cannot be combined with --stale")
			return 2
		}
		if hasScope {
			fmt.Fprintln(c.stderr, "diffwalk mark list: --stale cannot be combined with --scope")
			return 2
		}
		if pf.bools["reviewed"] || pf.bools["unreviewed"] || pf.bools["low-attention"] {
			fmt.Fprintln(c.stderr, "diffwalk mark list: --stale cannot be combined with --reviewed, --unreviewed or --low-attention")
			return 2
		}
		if hasSort || reverse {
			fmt.Fprintln(c.stderr, "diffwalk mark list: --stale cannot be combined with --sort or --reverse")
			return 2
		}
		if hasLimit || hasOffset {
			fmt.Fprintln(c.stderr, "diffwalk mark list: --stale cannot be combined with --limit or --offset")
			return 2
		}
		if hasWSFlag {
			fmt.Fprintln(c.stderr, "diffwalk mark list: --ignore-whitespace and --no-ignore-whitespace cannot be combined with --stale")
			return 2
		}
		return c.cmdListStale(pf)
	}
	if hasScope {
		if len(pathPatterns) > 0 {
			fmt.Fprintln(c.stderr, "diffwalk mark list: --path cannot be combined with --scope")
			return 2
		}
		if pf.bools["reviewed"] || pf.bools["unreviewed"] || pf.bools["low-attention"] {
			fmt.Fprintln(c.stderr, "diffwalk mark list: --scope cannot be combined with --reviewed, --unreviewed or --low-attention")
			return 2
		}
		if hasSort || reverse {
			fmt.Fprintln(c.stderr, "diffwalk mark list: --scope cannot be combined with --sort or --reverse")
			return 2
		}
		if hasLimit || hasOffset {
			fmt.Fprintln(c.stderr, "diffwalk mark list: --scope cannot be combined with --limit or --offset")
			return 2
		}
		if hasWSFlag {
			fmt.Fprintln(c.stderr, "diffwalk mark list: --ignore-whitespace and --no-ignore-whitespace cannot be combined with --scope")
			return 2
		}
		for _, f := range []string{"base", "head", "compare"} {
			if _, ok := pf.values[f]; ok {
				fmt.Fprintf(c.stderr, "diffwalk mark list: --scope cannot be combined with --%s\n", f)
				return 2
			}
		}
		return c.cmdListScope(pf)
	}
	st, code := c.resolveMarkState("list", pf, ignoreWS)
	if st == nil {
		return code
	}
	res := markListResult{
		Scope: st.spec.key, Base: st.spec.baseRef.Label(), Head: st.spec.head.Label(),
		Compare: st.spec.mode.String(), Files: []markFileJSON{},
		IgnoreWhitespace: ignoreWS,
	}
	if db, derr := store.OpenReadOnly(st.repo); derr == nil {
		res.Baseline = shortBaseline(db.MetaBase(st.spec.key))
		db.Close()
	}
	files := filterFilesByPatterns(st.files, pathPatterns)
	for _, f := range files {
		rv := st.marked[f.Path]
		if rv {
			res.Reviewed++
		} else {
			res.Unreviewed++
		}
		if f.LowAttention {
			res.LowAttention++
		}
		if pf.bools["reviewed"] && !rv {
			continue
		}
		if pf.bools["unreviewed"] && rv {
			continue
		}
		if pf.bools["low-attention"] && !f.LowAttention {
			continue
		}
		status := byte('M')
		if f.Status != 0 {
			status = byte(f.Status)
		}
		res.Files = append(res.Files, markFileJSON{
			Path: f.Path, Status: string(status), Added: f.Added, Deleted: f.Deleted,
			LowAttention: f.LowAttention, Reviewed: rv,
		})
	}
	if sortKey != "path" || reverse {
		rows := make([]fileSortRow, len(res.Files))
		for i, f := range res.Files {
			rows[i] = fileSortRow{path: f.Path, status: f.Status, added: f.Added, deleted: f.Deleted,
				low: b2i(f.LowAttention), reviewed: b2i(f.Reviewed)}
		}
		sortFileRows(rows, sortKey, reverse)
		byPath := make(map[string]markFileJSON, len(res.Files))
		for _, f := range res.Files {
			byPath[f.Path] = f
		}
		sorted := make([]markFileJSON, len(rows))
		for i, r := range rows {
			sorted[i] = byPath[r.path]
		}
		res.Files = sorted
	}
	res.Total = len(res.Files)
	filteredFiles := res.Files
	res.Files = pageRows(res.Files, offset, limit)
	if hasLimit {
		res.Limit = &limit
	}
	if hasOffset {
		res.Offset = &offset
	}
	if pf.bools["count"] {
		// Filtered, pre-paging counts (same rows --json's files would list
		// without paging).
		cnt := markCountResult{Total: len(filteredFiles)}
		for _, f := range filteredFiles {
			if f.Reviewed {
				cnt.Reviewed++
			} else {
				cnt.Unreviewed++
			}
			if f.LowAttention {
				cnt.LowAttention++
			}
		}
		if pf.bools["json"] {
			enc := json.NewEncoder(c.stdout)
			enc.SetIndent("", "  ")
			if err := enc.Encode(cnt); err != nil {
				fmt.Fprintf(c.stderr, "diffwalk mark list: %v\n", err)
				return 1
			}
			return 0
		}
		fmt.Fprintf(c.stdout, "%d files\n", cnt.Total)
		return 0
	}
	if pf.bools["json"] {
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(res); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk mark list: %v\n", err)
			return 1
		}
		return 0
	}
	if pf.bools["jsonl"] {
		enc := json.NewEncoder(c.stdout)
		for _, f := range res.Files {
			if err := enc.Encode(f); err != nil {
				fmt.Fprintf(c.stderr, "diffwalk mark list: %v\n", err)
				return 1
			}
		}
		return 0
	}
	if len(res.Files) == 0 {
		fmt.Fprintln(c.stdout, "no files")
		return 0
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
		fmt.Fprintf(c.stdout, "%s  %s  %s  +%d -%d%s\n", state, f.Status, f.Path, f.Added, f.Deleted, low)
	}
	return 0
}

// cmdListStale prints the stored marks of the current scope that no longer
// verify: fingerprint changed, or the path left the change list. Those are
// the rows `mark clear` would drop without them showing up in a normal list.
func (c *markCLI) cmdListStale(pf parsedFlags) int {
	st, code := c.resolveMarkState("list", pf, false)
	if st == nil {
		return code
	}
	res := markStaleResult{
		Scope: st.spec.key, Base: st.spec.baseRef.Label(), Head: st.spec.head.Label(),
		Compare: st.spec.mode.String(), Stale: true, Paths: staleMarkPaths(st.stored, st.marked),
	}
	res.Total = len(res.Paths)
	if pf.bools["json"] {
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(res); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk mark list: %v\n", err)
			return 1
		}
		return 0
	}
	if pf.bools["jsonl"] {
		enc := json.NewEncoder(c.stdout)
		for _, p := range res.Paths {
			if err := enc.Encode(markPathLineJSON{Path: p, Stale: true}); err != nil {
				fmt.Fprintf(c.stderr, "diffwalk mark list: %v\n", err)
				return 1
			}
		}
		return 0
	}
	if len(res.Paths) == 0 {
		fmt.Fprintln(c.stdout, "no files")
		return 0
	}
	for _, p := range res.Paths {
		fmt.Fprintf(c.stdout, "%s  stale\n", p)
	}
	return 0
}

// staleMarkPaths returns the stored paths whose mark no longer verifies
// (not in the current reviewed set), in ascending order.
func staleMarkPaths(stored []string, marked map[string]bool) []string {
	out := make([]string, 0, len(stored))
	for _, p := range stored {
		if !marked[p] {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

// cmdListScope prints every path with a stored mark in the explicit scope
// key. It does not derive the comparison (the key may name an older range or
// MR), so fingerprints are not verified and paths are reported as stored.
func (c *markCLI) cmdListScope(pf parsedFlags) int {
	key := pf.values["scope"]
	repo, err := discoverFromDir(c.dir)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk mark list: %v\n", err)
		return 1
	}
	db, err := store.OpenReadOnly(repo)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk mark list: %v\n", err)
		return 1
	}
	defer db.Close()
	paths := db.MarkedPaths(key)
	out := make([]string, 0, len(paths))
	for _, p := range paths {
		out = append(out, p)
	}
	sort.Strings(out)
	res := markStoredResult{Scope: key, Stored: true, Total: len(out), Paths: out}
	if pf.bools["json"] {
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(res); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk mark list: %v\n", err)
			return 1
		}
		return 0
	}
	if pf.bools["jsonl"] {
		enc := json.NewEncoder(c.stdout)
		for _, p := range out {
			if err := enc.Encode(markPathLineJSON{Path: p, Stored: true}); err != nil {
				fmt.Fprintf(c.stderr, "diffwalk mark list: %v\n", err)
				return 1
			}
		}
		return 0
	}
	if len(out) == 0 {
		fmt.Fprintln(c.stdout, "no files")
		return 0
	}
	for _, p := range out {
		fmt.Fprintf(c.stdout, "%s  stored\n", p)
	}
	return 0
}

// selectChanged resolves the changed-file targets for add/remove/clear: all
// changed files with --all (or clear), otherwise the named paths, each of
// which must be a changed file of the current comparison.
func (c *markCLI) selectChanged(sub string, st *markState, paths []string, all bool, allowPaths bool) ([]string, bool) {
	changed := map[string]bool{}
	for i := range st.files {
		changed[st.files[i].Path] = true
	}
	if all {
		out := make([]string, 0, len(st.files))
		for i := range st.files {
			out = append(out, st.files[i].Path)
		}
		return out, true
	}
	if len(paths) == 0 {
		if allowPaths {
			fmt.Fprintf(c.stderr, "diffwalk mark %s: need at least one changed file path (or --all)\n", sub)
		}
		return nil, false
	}
	out := make([]string, 0, len(paths))
	seen := map[string]bool{}
	for _, p := range paths {
		norm, err := repoRelativePath(st.repo, c.dir, p)
		if err != nil {
			fmt.Fprintf(c.stderr, "diffwalk mark %s: %v\n", sub, err)
			return nil, false
		}
		if seen[norm] {
			continue
		}
		seen[norm] = true
		if !changed[norm] {
			fmt.Fprintf(c.stderr, "diffwalk mark %s: %q is not a changed file of the current comparison\n", sub, p)
			return nil, false
		}
		out = append(out, norm)
	}
	return out, true
}

// markStdinRow is the JSONL object form accepted by `mark add/remove
// --stdin`: "path" is required; the other fields of the mark list --jsonl
// shapes (status/added/deleted/lowAttention/reviewed for the default list,
// stale for --stale, stored for --scope) are accepted as raw JSON and
// ignored, so piping any of them into mark add/remove --stdin works.
type markStdinRow struct {
	Path         string          `json:"path"`
	Status       json.RawMessage `json:"status,omitempty"`
	Added        json.RawMessage `json:"added,omitempty"`
	Deleted      json.RawMessage `json:"deleted,omitempty"`
	LowAttention json.RawMessage `json:"lowAttention,omitempty"`
	Reviewed     json.RawMessage `json:"reviewed,omitempty"`
	Stale        json.RawMessage `json:"stale,omitempty"`
	Stored       json.RawMessage `json:"stored,omitempty"`
}

// splitMarkStdinPaths reads mark add/remove stdin records: with null the
// NUL-separated verbatim paths (git diff -z --name-only), otherwise one
// trimmed record per line where a line starting with "{" is parsed as a JSONL
// object and any other line is a plain path. JSONL errors name the 1-based
// line number.
func splitMarkStdinPaths(data string, null bool) ([]string, error) {
	if null {
		var out []string
		for _, p := range strings.Split(data, "\x00") {
			if p != "" {
				out = append(out, p)
			}
		}
		return out, nil
	}
	lines := strings.Split(data, "\n")
	out := make([]string, 0, len(lines))
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "{") {
			var row markStdinRow
			if err := decodeStrictObject([]byte(line), &row); err != nil {
				return nil, fmt.Errorf("line %d: invalid JSON: %v", i+1, err)
			}
			row.Path = strings.TrimSpace(row.Path)
			if row.Path == "" {
				return nil, fmt.Errorf("line %d: path is required", i+1)
			}
			out = append(out, row.Path)
			continue
		}
		out = append(out, line)
	}
	return out, nil
}

func (c *markCLI) cmdSet(args []string, add bool) int {
	sub := "remove"
	if add {
		sub = "add"
	}
	// --path patterns are pulled out before parseFlagsMulti because a glob
	// may contain commas or spaces: each --path occurrence is one whole
	// pattern (verbatim, no comma split) and must be validated.
	if hasHelpFlag(args) {
		// Help wins even with a malformed --path next to it: the user is
		// asking for usage, not running add/remove.
		fmt.Fprint(c.stdout, usageDocTextFor(c.stdout, markSubDoc(sub)))
		return 0
	}
	pathPatterns, rest, perr := extractMarkPaths(args)
	if perr != nil {
		fmt.Fprintf(c.stderr, "diffwalk mark %s: %v\n", sub, perr)
		return 2
	}
	pf, err := parseFlags(rest, []string{"scope", "base", "head", "compare"}, []string{"all", "json", "dry-run", "stdin", "null"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk mark %s: %v\n", sub, err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageDocTextFor(c.stdout, markSubDoc(sub)))
		return 0
	}
	useStdin := pf.bools["stdin"]
	nullIn := pf.bools["null"]
	if pf.bools["all"] && len(pathPatterns) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk mark %s: --all cannot be combined with --path\n", sub)
		return 2
	}
	if pf.bools["all"] && (len(pf.pos) > 0 || useStdin) {
		fmt.Fprintf(c.stderr, "diffwalk mark %s: --all and explicit paths or --stdin are mutually exclusive\n", sub)
		return 2
	}
	if len(pathPatterns) > 0 && len(pf.pos) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk mark %s: --path cannot be combined with explicit path arguments\n", sub)
		return 2
	}
	for _, pat := range pathPatterns {
		if err := validateMarkGlob(pat); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk mark %s: --path %q: %v\n", sub, pat, err)
			return 2
		}
	}
	if nullIn && !useStdin {
		fmt.Fprintf(c.stderr, "diffwalk mark %s: --null is only supported with --stdin\n", sub)
		return 2
	}
	if nullIn && pf.bools["json"] {
		fmt.Fprintf(c.stderr, "diffwalk mark %s: --null cannot be combined with --json\n", sub)
		return 2
	}
	if _, ok := pf.values["scope"]; ok {
		fmt.Fprintf(c.stderr, "diffwalk mark %s: --scope is not supported; mark commands derive the current comparison from the work tree (use --base/--head)\n", sub)
		return 2
	}
	if !pf.bools["all"] && len(pf.pos) == 0 && !useStdin && len(pathPatterns) == 0 {
		fmt.Fprintf(c.stderr, "diffwalk mark %s: need at least one changed file path (or --all, --path or --stdin)\n", sub)
		return 2
	}
	if useStdin && c.stdin == nil {
		fmt.Fprintf(c.stderr, "diffwalk mark %s: --stdin needs a standard input stream\n", sub)
		return 2
	}
	// Discover the repository and derive the comparison BEFORE reading
	// standard input, so an invalid repo/ref fails fast instead of blocking
	// on stdin.
	repo, err := discoverFromDir(c.dir)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk mark %s: %v\n", sub, err)
		return 1
	}
	spec, err := deriveScope(repo, pf.values["base"], pf.values["head"], pf.values["compare"])
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk mark %s: %v\n", sub, err)
		return 1
	}
	var stdinPaths []string
	if useStdin {
		data, rerr := io.ReadAll(c.stdin)
		if rerr != nil {
			fmt.Fprintf(c.stderr, "diffwalk mark %s: read standard input: %v\n", sub, rerr)
			return 2
		}
		fromStdin, perr := splitMarkStdinPaths(string(data), nullIn)
		if perr != nil {
			fmt.Fprintf(c.stderr, "diffwalk mark %s: %v\n", sub, perr)
			return 2
		}
		// A trailing newline after the final NUL record (e.g. printf 'a\0\n')
		// is not a path: drop a lone newline/CR record in NUL mode.
		if nullIn {
			kept := fromStdin[:0]
			for _, p := range fromStdin {
				if p == "\n" || p == "\r\n" || p == "\r" {
					continue
				}
				kept = append(kept, p)
			}
			fromStdin = kept
		}
		if len(fromStdin) == 0 {
			fmt.Fprintf(c.stderr, "diffwalk mark %s: no paths on standard input\n", sub)
			return 2
		}
		stdinPaths = fromStdin
	}
	st, code := c.resolveMarkStateFor(sub, pf, repo, spec, false)
	if st == nil {
		return code
	}
	// Stdin paths usually come from `git diff --name-only` (repo-root
	// relative) but callers may also pass subdirectory-relative paths. When
	// the cwd-relative reading is not a changed file, fall back to the
	// repo-root reading before reporting the path as unknown.
	if len(stdinPaths) > 0 {
		changed := make(map[string]bool, len(st.files))
		for i := range st.files {
			changed[st.files[i].Path] = true
		}
		for _, p := range stdinPaths {
			resolved := p
			if norm, err := repoRelativePath(st.repo, c.dir, p); err != nil || !changed[norm] {
				clean := strings.TrimPrefix(filepath.ToSlash(p), "./")
				if changed[clean] {
					resolved = filepath.Join(st.repo.Dir, filepath.FromSlash(clean))
				}
			}
			pf.pos = append(pf.pos, resolved)
		}
	}
	var targets []string
	ok := true
	if len(pathPatterns) == 0 || len(pf.pos) > 0 || pf.bools["all"] {
		targets, ok = c.selectChanged(sub, st, pf.pos, pf.bools["all"], true)
		if !ok {
			return 2
		}
	}
	if len(pathPatterns) > 0 {
		matched := matchMarkPatterns(st.files, pathPatterns)
		if len(matched) == 0 && !useStdin {
			// No pattern matched any changed file: report the pattern instead
			// of a generic "no files".
			if pf.bools["json"] {
				enc := json.NewEncoder(c.stdout)
				enc.SetIndent("", "  ")
				action := "unmarked"
				if add {
					action = "marked"
				}
				if err := enc.Encode(markSetResult{Action: action, Scope: st.spec.key, Paths: []string{}, Count: 0, DryRun: pf.bools["dry-run"]}); err != nil {
					fmt.Fprintf(c.stderr, "diffwalk mark: %v\n", err)
					return 1
				}
				return 0
			}
			if _, werr := fmt.Fprintf(c.stdout, "no files match %s\n", strings.Join(pathPatterns, ", ")); werr != nil {
				fmt.Fprintf(c.stderr, "diffwalk mark: %v\n", werr)
				return 1
			}
			return 0
		}
		// --stdin paths and --path matches combine (union, order preserved).
		seen := make(map[string]bool, len(targets)+len(matched))
		union := make([]string, 0, len(targets)+len(matched))
		for _, p := range append(append([]string{}, targets...), matched...) {
			if seen[p] {
				continue
			}
			seen[p] = true
			union = append(union, p)
		}
		targets = union
	}
	return c.applyMarks(add, pf, st, targets)
}

func (c *markCLI) cmdClear(args []string) int {
	pf, err := parseFlags(args, []string{"scope", "base", "head", "compare"}, []string{"json", "dry-run"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk mark clear: %v\n", err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageDocTextFor(c.stdout, markSubDoc("clear")))
		return 0
	}
	if len(pf.pos) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk mark clear: unexpected argument %q\n", pf.pos[0])
		return 2
	}
	if _, ok := pf.values["scope"]; ok {
		fmt.Fprintf(c.stderr, "diffwalk mark clear: --scope is not supported; mark commands derive the current comparison from the work tree (use --base/--head)\n")
		return 2
	}
	st, code := c.resolveMarkState("clear", pf, false)
	if st == nil {
		return code
	}
	// Clear drops every stored mark of the scope, including stale marks
	// whose file left the change list or whose fingerprint changed, so old
	// marks can never reappear later.
	return c.applyMarks(false, pf, st, st.stored)
}

// cmdPrune drops the scope's stale review marks (fingerprint changed or path
// left the change list) while keeping every mark that still verifies. With
// --dry-run it only previews; with no stale marks nothing is written and the
// database is not created.
func (c *markCLI) cmdPrune(args []string) int {
	pf, err := parseFlags(args, []string{"scope", "base", "head", "compare"}, []string{"json", "dry-run"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk mark prune: %v\n", err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageDocTextFor(c.stdout, markSubDoc("prune")))
		return 0
	}
	if len(pf.pos) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk mark prune: unexpected argument %q\n", pf.pos[0])
		return 2
	}
	if _, ok := pf.values["scope"]; ok {
		fmt.Fprintf(c.stderr, "diffwalk mark prune: --scope is not supported; mark commands derive the current comparison from the work tree (use --base/--head)\n")
		return 2
	}
	st, code := c.resolveMarkState("prune", pf, false)
	if st == nil {
		return code
	}
	paths, serr := c.staleMarksChecked(st)
	if serr != nil {
		fmt.Fprintf(c.stderr, "diffwalk mark prune: %v\n", serr)
		return 1
	}
	dryRun := pf.bools["dry-run"]
	if !dryRun && len(paths) > 0 {
		db, err := store.Open(st.repo)
		if err != nil {
			fmt.Fprintf(c.stderr, "diffwalk mark: %v\n", err)
			return 1
		}
		kind := "range"
		if st.spec.kind == "mr" {
			kind = "mr"
		}
		err = db.SaveMarks(st.spec.key, st.spec.mode.String(), kind, st.baseCommit, map[string]bool{}, paths, nil, st.fps)
		db.Close()
		if err != nil {
			fmt.Fprintf(c.stderr, "diffwalk mark: prune marks: %v\n", err)
			return 1
		}
	}
	if pf.bools["json"] {
		if paths == nil {
			paths = []string{}
		}
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(markSetResult{Action: "pruned", Scope: st.spec.key, Paths: paths, Count: len(paths), DryRun: dryRun}); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk mark: %v\n", err)
			return 1
		}
		return 0
	}
	if len(paths) == 0 {
		if _, err := fmt.Fprintln(c.stdout, "no files"); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk mark: %v\n", err)
			return 1
		}
		return 0
	}
	label := "pruned"
	if dryRun {
		label = "would be pruned"
	}
	for _, p := range paths {
		if _, err := fmt.Fprintf(c.stdout, "%s  %s\n", p, label); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk mark: %v\n", err)
			return 1
		}
	}
	return 0
}

// staleMarksChecked returns the stale marks of st's scope through the
// error-reporting StaleMarks query, so a failed read aborts prune instead of
// treating every stored path as stale.
func (c *markCLI) staleMarksChecked(st *markState) ([]string, error) {
	db, err := store.OpenReadOnly(st.repo)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	paths := make([]string, 0, len(st.files))
	for i := range st.files {
		paths = append(paths, st.files[i].Path)
	}
	return db.StaleMarks(st.spec.key, paths, st.fps)
}

// applyMarks writes the review-mark change for targets and prints the
// result. add marks targets reviewed with the current fingerprints; remove
// unmarks them. Other paths' marks are never touched. The writable store is
// opened only when something is actually written, and a write failure is
// reported with exit 1 instead of a success row.
func (c *markCLI) applyMarks(add bool, pf parsedFlags, st *markState, targets []string) int {
	action := "unmarked"
	verb, dryVerb := "unreviewed", "would be unmarked"
	if add {
		action = "marked"
		verb, dryVerb = "reviewed", "would be reviewed"
	}
	dryRun := pf.bools["dry-run"]
	if !dryRun && len(targets) > 0 {
		db, err := store.Open(st.repo)
		if err != nil {
			fmt.Fprintf(c.stderr, "diffwalk mark: %v\n", err)
			return 1
		}
		kind := "range"
		if st.spec.kind == "mr" {
			kind = "mr"
		}
		mode := st.spec.mode.String()
		if add {
			reviewed := make(map[string]bool, len(targets))
			for _, p := range targets {
				reviewed[p] = true
			}
			err = db.SaveMarks(st.spec.key, mode, kind, st.baseCommit, reviewed, nil, targets, st.fps)
		} else {
			err = db.SaveMarks(st.spec.key, mode, kind, st.baseCommit, map[string]bool{}, targets, nil, st.fps)
		}
		db.Close()
		if err != nil {
			fmt.Fprintf(c.stderr, "diffwalk mark: save marks: %v\n", err)
			return 1
		}
	}
	if pf.bools["json"] {
		paths := targets
		if paths == nil {
			paths = []string{}
		}
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(markSetResult{Action: action, Scope: st.spec.key, Paths: paths, Count: len(paths), DryRun: dryRun}); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk mark: %v\n", err)
			return 1
		}
		return 0
	}
	term := "\n"
	if pf.bools["null"] {
		term = "\x00"
	}
	if len(targets) == 0 {
		if _, err := fmt.Fprintf(c.stdout, "no files%s", term); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk mark: %v\n", err)
			return 1
		}
		return 0
	}
	for _, p := range targets {
		label := verb
		if dryRun {
			label = dryVerb
		}
		if _, err := fmt.Fprintf(c.stdout, "%s %s%s", p, label, term); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk mark: %v\n", err)
			return 1
		}
	}
	return 0
}

// extractMarkPaths removes every --path PATTERN / --path=PATTERN occurrence
// from args and returns the patterns verbatim plus the remaining args. A
// missing value, a blank pattern or a flag-shaped next token is an error.
func extractMarkPaths(args []string) (paths []string, rest []string, err error) {
	rest = make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			rest = append(rest, args[i:]...)
			break
		}
		if a == "--path" {
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "--") {
				return nil, nil, fmt.Errorf("flag --path needs a value")
			}
			v := args[i+1]
			if strings.TrimSpace(v) == "" {
				return nil, nil, fmt.Errorf("flag --path needs a value")
			}
			paths = append(paths, v)
			i++
			continue
		}
		if strings.HasPrefix(a, "--path=") {
			v := strings.TrimPrefix(a, "--path=")
			if strings.TrimSpace(v) == "" {
				return nil, nil, fmt.Errorf("flag --path needs a value")
			}
			paths = append(paths, v)
			continue
		}
		rest = append(rest, a)
	}
	return paths, rest, nil
}

// validateMarkGlob checks every non-** segment of pattern compiles with
// path.Match, so a malformed glob is a usage error instead of matching
// nothing.
func validateMarkGlob(pattern string) error {
	trimmed := strings.TrimLeft(strings.TrimPrefix(pattern, "./"), "/")
	if trimmed == "" {
		return fmt.Errorf("invalid pattern: empty pattern")
	}
	if strings.HasSuffix(trimmed, "/") {
		return fmt.Errorf("invalid pattern: trailing slash")
	}
	for _, seg := range strings.Split(trimmed, "/") {
		if seg == "" {
			return fmt.Errorf("invalid pattern: empty path segment")
		}
		if seg == "**" {
			continue
		}
		if _, err := path.Match(seg, ""); err != nil {
			return fmt.Errorf("invalid pattern: %v", err)
		}
	}
	return nil
}

// matchMarkGlob reports whether path matches one gitignore-style glob:
// pattern segments split on "/" match path segments; a "**" segment matches
// zero or more whole segments, and any other segment uses path.Match
// (*, ?, [...]) within that segment. Matching is case-sensitive like git.
func matchMarkGlob(path, pattern string) bool {
	pseg := strings.Split(strings.TrimPrefix(path, "./"), "/")
	trimmed := strings.Trim(pattern, "/")
	trimmed = strings.TrimPrefix(trimmed, "./")
	pat := strings.Split(trimmed, "/")
	return matchGlobSegs(pseg, pat)
}

// matchGlobSegs matches path segments against pattern segments; a "**"
// pattern segment consumes zero or more path segments.
func matchGlobSegs(pseg, pat []string) bool {
	for len(pat) > 0 {
		if pat[0] == "**" {
			// Collapse consecutive **; try every suffix length.
			rest := pat[1:]
			for len(rest) > 0 && rest[0] == "**" {
				rest = rest[1:]
			}
			if len(rest) == 0 {
				return true
			}
			for i := 0; i <= len(pseg); i++ {
				if matchGlobSegs(pseg[i:], rest) {
					return true
				}
			}
			return false
		}
		if len(pseg) == 0 {
			return false
		}
		ok, err := path.Match(pat[0], pseg[0])
		if err != nil || !ok {
			return false
		}
		pseg, pat = pseg[1:], pat[1:]
	}
	return len(pseg) == 0
}

// matchMarkPatterns returns the changed-file paths matching any pattern, in
// the change list's order (deduplicated).
func matchMarkPatterns(files []diff.FileEntry, patterns []string) []string {
	out := make([]string, 0, len(files))
	seen := map[string]bool{}
	for i := range files {
		p := files[i].Path
		for _, pat := range patterns {
			if matchMarkGlob(p, pat) {
				if !seen[p] {
					seen[p] = true
					out = append(out, p)
				}
				break
			}
		}
	}
	return out
}
