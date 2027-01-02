package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
	"github.com/lonsty/diffwalk/internal/store"
)

// bookmarkCLI holds the injectable environment for `diffwalk bookmark`.
type bookmarkCLI struct {
	stdout io.Writer
	stderr io.Writer
	stdin  io.Reader // used by add/remove --stdin
	dir    string    // working directory used for repository discovery
}

var bookmarkSubSummaries = [][2]string{{"list", "list bookmarks of the current range"}, {"add", "bookmark a line"}, {"remove", "remove a bookmark"}, {"clear", "clear every bookmark of the scope"}, {"checks", "report ok / stale-file / stale-line per bookmark"}, {"prune", "remove stale bookmarks"}}

var bookmarkUsage = legacyGroupDoc("diffwalk bookmark — manage line bookmarks", legacyBookmarkUsage, bookmarkSubSummaries)

// BookmarkSubDoc is the per-subcommand help document (same text as bookmark <sub> --help).
func bookmarkSubDoc(sub string) usageDoc {
	return legacySubDoc("bookmark", "diffwalk bookmark "+sub+" — "+subUsageSummary(bookmarkSubSummaries, sub), legacyBookmarkUsage, sub, subNames(bookmarkSubSummaries))
}

const legacyBookmarkUsage = `usage:
  diffwalk bookmark list [--json|--jsonl] [--scope KEY] [--path PATTERN]...
    [--side new|old] [--sort path|line] [--reverse] [--base REF] [--head REF] [--compare MODE]
  diffwalk bookmark add (PATH:LINE | --path PATH (--new N | --old M) | --stdin)
    [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]
  diffwalk bookmark remove (PATH:LINE | --path PATH (--new N | --old M) | --stdin)
    [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]
  diffwalk bookmark clear [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]
  diffwalk bookmark checks [--json|--jsonl] [--path PATTERN]... [--scope KEY]
    [--sort path|line] [--reverse] [--base REF] [--head REF] [--compare MODE]
  diffwalk bookmark prune [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]

diffwalk bookmark reads and updates the diff page bookmarks (the B key in the
TUI) from the global SQLite database. Bookmarks are stored per repository and
review scope, keyed by file path and line anchor (new-side line, or old-side
line for deletions).

list prints every bookmark of the current comparison, one "<path>:<line>  new N"
(or "old M") line per bookmark in path order; --sort line orders by line first,
--reverse flips the order. --path PATTERN (repeatable; gitignore-style glob, *
and ? within one segment, ** across segments, case-sensitive; union) keeps only
matching paths; --side new|old keeps only new-side or old-side anchors before
sorting. --json prints {scope,base,head,compare,bookmarks:[{path,old,new,
line,anchorKey}]}; --jsonl prints one bookmark object per line. --scope KEY lists
an explicit stored scope without deriving the comparison (the JSON carries
"stored": true and omits base/head/compare). With no bookmarks it prints
"no bookmarks".

add/remove set or delete one bookmark of the current derived comparison. The
anchor is a new-side PATH:LINE or --path PATH with --new N / --old M (mutually
exclusive, positive integers).
Both are idempotent: adding an existing bookmark or removing a missing one
prints changed=false in JSON. Text output is "bookmarked <path>:<line>" /
"unbookmarked <path>:<line>". --dry-run validates and previews without
writing. --stdin reads JSONL records from standard input instead of a single
target: each line has "path" (optionally with a :LINE suffix) plus "new" or
"old" (positive integers) or "anchorKey" (n:N / o:N); all lines are parsed
and validated before anything runs (malformed JSON, unknown fields, non-positive
lines or missing fields exit 2 and write nothing). Valid records whose anchor
is not in the derived diff are reported as failed results (error text, not
written) while the rest proceed; the command exits 1 when any failed and 0
otherwise. --json prints {action,scope,results:[{path,old,new,line,anchorKey,
changed,error?}],changed,unchanged,failed,dryRun?}. --stdin cannot be combined
with PATH:LINE or --path/--new/--old (exit 2).

add/remove validate the target against the derived change set: the path must
be a changed file and the line must exist on the requested side of its diff
(old-side anchors only exist where the base has the line, new-side anchors
where the head has it), so a bookmark always matches a TUI anchor. The text
output reports the requested state even when it was already set; --json's
changed flag says whether a write happened.

clear removes every bookmark of the current derived scope; text prints one
"<path>:<line>  new N|old M  cleared" row per bookmark (or "no bookmarks")
and --json prints {action,scope,paths,count} with paths as <path>:<line>.
--dry-run previews without deleting.

checks lists every bookmark of the derived scope (or an explicit --scope KEY)
with its status: "ok" (path in the change set and anchor in its diff), 
"stale-file" (path not in the change set) or "stale-line" (anchor not in the
file's diff); explicit --scope skips the diff check and reports "stored".
Text rows are "<status>  <path>:<line>  new N|old M", no bookmarks prints
"no bookmarks", --json prints {scope,base,head,compare,stale,bookmarks:[...,
{status,reason}]} (stale counts non-ok entries), --jsonl prints one entry per
line. checks is read-only, never creates the database, and exits 0 when it
only finds stale entries. --scope and --base/--head/--compare are mutually
exclusive (exit 2).

prune removes the current derived scope's stale bookmarks (same rule as
checks): text rows are "<path>:<line>  new N|old M  pruned" (dry-run: "would
be pruned"), no stale bookmarks prints "no stale bookmarks", --json prints
{action:"pruned",scope,paths,count} (dryRun: true when previewing). --dry-run
and an empty stale set open the store read-only and never create the database.
--scope is rejected (exit 2).

The comparison is derived from the work tree like the mark and comment CLIs
(DIFFWALK_BASE and DIFFWALK_COMPARE provide defaults); --scope is only accepted
by list and checks. Read-only commands (list, checks and every --dry-run) and
a no-op clear or prune open the store read-only and never create the database.
Every subcommand accepts -h/--help and prints this usage on stdout (exit 0).
`

func runBookmarkCLI(args []string) int {
	c := &bookmarkCLI{stdout: os.Stdout, stderr: os.Stderr, stdin: os.Stdin}
	if len(args) == 0 {
		fmt.Fprint(c.stderr, usageTextFor(c.stderr, bookmarkUsage))
		return 2
	}
	return c.run(args)
}

func (c *bookmarkCLI) run(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(c.stderr, usageTextFor(c.stderr, bookmarkUsage))
		return 2
	}
	sub := args[0]
	rest := args[1:]
	switch sub {
	case "help", "-h", "--help", "-?":
		fmt.Fprint(c.stdout, usageTextFor(c.stdout, bookmarkUsage))
		return 0
	case "list":
		return c.cmdList(rest)
	case "add":
		return c.cmdSet(rest, true)
	case "remove":
		return c.cmdSet(rest, false)
	case "clear":
		return c.cmdClear(rest)
	case "checks":
		return c.cmdChecks(rest)
	case "prune":
		return c.cmdPrune(rest)
	default:
		fmt.Fprintf(c.stderr, "diffwalk bookmark: unknown subcommand %q%s\n\n%s", sub, suggestNote(sub, append(subNames(bookmarkSubSummaries), "help")), usageTextFor(c.stderr, bookmarkUsage))
		return 2
	}
}

// bookmarkEntryJSON is one bookmark row of list --json/--jsonl.
type bookmarkEntryJSON struct {
	Path      string `json:"path"`
	Old       int    `json:"old"`
	New       int    `json:"new"`
	Line      int    `json:"line"`
	AnchorKey string `json:"anchorKey"`
}

type bookmarkListResult struct {
	Scope     string              `json:"scope"`
	Base      string              `json:"base,omitempty"`
	Head      string              `json:"head,omitempty"`
	Compare   string              `json:"compare,omitempty"`
	Stored    bool                `json:"stored,omitempty"`
	Bookmarks []bookmarkEntryJSON `json:"bookmarks"`
}

type bookmarkSetResult struct {
	Action    string `json:"action"`
	Scope     string `json:"scope"`
	Path      string `json:"path"`
	Old       int    `json:"old"`
	New       int    `json:"new"`
	AnchorKey string `json:"anchorKey"`
	Changed   bool   `json:"changed"`
	DryRun    bool   `json:"dryRun,omitempty"`
}

type bookmarkClearResult struct {
	Action string   `json:"action"`
	Scope  string   `json:"scope"`
	Paths  []string `json:"paths"`
	Count  int      `json:"count"`
	DryRun bool     `json:"dryRun,omitempty"`
}

type bookmarkCheckEntryJSON struct {
	bookmarkEntryJSON
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}

type bookmarkChecksResult struct {
	Scope     string                   `json:"scope"`
	Base      string                   `json:"base,omitempty"`
	Head      string                   `json:"head,omitempty"`
	Compare   string                   `json:"compare,omitempty"`
	Stored    bool                     `json:"stored,omitempty"`
	Stale     int                      `json:"stale"`
	Bookmarks []bookmarkCheckEntryJSON `json:"bookmarks"`
}

type bookmarkPruneResult struct {
	Action string   `json:"action"`
	Scope  string   `json:"scope"`
	Paths  []string `json:"paths"`
	Count  int      `json:"count"`
	Stale  int      `json:"stale"`
	DryRun bool     `json:"dryRun,omitempty"`
}

type bookmarkStdinResult struct {
	Path      string `json:"path"`
	Old       int    `json:"old,omitempty"`
	New       int    `json:"new,omitempty"`
	Line      int    `json:"line"`
	AnchorKey string `json:"anchorKey"`
	Changed   bool   `json:"changed"`
	Error     string `json:"error,omitempty"`
}

type bookmarkStdinSummary struct {
	Action    string                `json:"action"`
	Scope     string                `json:"scope"`
	Results   []bookmarkStdinResult `json:"results"`
	Changed   int                   `json:"changed"`
	Unchanged int                   `json:"unchanged"`
	Failed    int                   `json:"failed"`
	DryRun    bool                  `json:"dryRun,omitempty"`
}

// bookmarkAnchor decodes an anchorKey ("n:<new>" / "o:<old>") into old/new.
func bookmarkAnchor(key string) (oldLine, newLine int) {
	if strings.HasPrefix(key, "n:") {
		n, _ := strconv.Atoi(key[2:])
		return 0, n
	}
	if strings.HasPrefix(key, "o:") {
		o, _ := strconv.Atoi(key[2:])
		return o, 0
	}
	return 0, 0
}

// bookmarkLine returns the displayed line number: new side first, old for
// deletions.
func bookmarkLine(oldLine, newLine int) int {
	if newLine > 0 {
		return newLine
	}
	return oldLine
}

// bookmarkLabel is the short anchor label ("new N" / "old M").
func bookmarkLabel(oldLine, newLine int) string {
	if newLine > 0 {
		return fmt.Sprintf("new %d", newLine)
	}
	return fmt.Sprintf("old %d", oldLine)
}

// loadBookmarkEntries turns the store's path->key map into sorted entries.
func loadBookmarkEntries(byPath map[string]map[string]bool) []bookmarkEntryJSON {
	entries := make([]bookmarkEntryJSON, 0)
	for path, byAnchor := range byPath {
		for key := range byAnchor {
			o, n := bookmarkAnchor(key)
			entries = append(entries, bookmarkEntryJSON{
				Path: path, Old: o, New: n, Line: bookmarkLine(o, n), AnchorKey: key,
			})
		}
	}
	return entries
}

// sortBookmarkEntries orders entries by path or line, then reverses.
func sortBookmarkEntries(entries []bookmarkEntryJSON, byLine, reverse bool) {
	sort.SliceStable(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		if byLine {
			if a.Line != b.Line {
				return a.Line < b.Line
			}
			if a.Path != b.Path {
				return a.Path < b.Path
			}
		} else {
			if a.Path != b.Path {
				return a.Path < b.Path
			}
			if a.Line != b.Line {
				return a.Line < b.Line
			}
		}
		if a.Old != b.Old {
			return a.Old < b.Old
		}
		return a.New < b.New
	})
	if reverse {
		for i, j := 0, len(entries)-1; i < j; i, j = i+1, j-1 {
			entries[i], entries[j] = entries[j], entries[i]
		}
	}
}

// filterBookmarkEntries keeps entries whose path matches any --path glob.
func filterBookmarkEntries(entries []bookmarkEntryJSON, patterns []string) []bookmarkEntryJSON {
	if len(patterns) == 0 {
		return entries
	}
	out := make([]bookmarkEntryJSON, 0, len(entries))
	for _, e := range entries {
		for _, pat := range patterns {
			if matchMarkGlob(e.Path, pat) {
				out = append(out, e)
				break
			}
		}
	}
	return out
}

// filterBookmarkSide keeps entries of the requested anchor side: "new" keeps
// new-side anchors (old==0), "old" keeps old-side anchors (new==0).
func filterBookmarkSide(entries []bookmarkEntryJSON, side string) []bookmarkEntryJSON {
	if side == "" {
		return entries
	}
	out := make([]bookmarkEntryJSON, 0, len(entries))
	for _, e := range entries {
		if side == "new" && e.New > 0 && e.Old == 0 {
			out = append(out, e)
		}
		if side == "old" && e.Old > 0 && e.New == 0 {
			out = append(out, e)
		}
	}
	return out
}

func (c *bookmarkCLI) cmdList(args []string) int {
	if hasHelpFlag(args) {
		fmt.Fprint(c.stdout, usageDocTextFor(c.stdout, bookmarkSubDoc("list")))
		return 0
	}
	pathPatterns, rest, perr := extractMarkPaths(args)
	if perr != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark list: %v\n", perr)
		return 2
	}
	for _, pat := range pathPatterns {
		if verr := validateMarkGlob(pat); verr != nil {
			fmt.Fprintf(c.stderr, "diffwalk bookmark list: --path %q: %v\n", pat, verr)
			return 2
		}
	}
	pf, err := parseFlags(rest, []string{"scope", "base", "head", "compare", "sort", "side"}, []string{"json", "jsonl", "reverse"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark list: %v\n", err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageTextFor(c.stdout, bookmarkUsage))
		return 0
	}
	if pf.bools["json"] && pf.bools["jsonl"] {
		fmt.Fprintln(c.stderr, "diffwalk bookmark list: --jsonl cannot be combined with --json")
		return 2
	}
	if len(pf.pos) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk bookmark list: unexpected argument %q\n", pf.pos[0])
		return 2
	}
	sortKey := strings.ToLower(strings.TrimSpace(pf.values["sort"]))
	if sortKey == "" {
		sortKey = "path"
	}
	if sortKey != "path" && sortKey != "line" {
		fmt.Fprintf(c.stderr, "diffwalk bookmark list: unknown sort %q (use path or line)\n", pf.values["sort"])
		return 2
	}
	sideKey := strings.ToLower(strings.TrimSpace(pf.values["side"]))
	if sideKey != "" && sideKey != "new" && sideKey != "old" {
		fmt.Fprintf(c.stderr, "diffwalk bookmark list: unknown side %q (use new or old)\n", pf.values["side"])
		return 2
	}
	repo, err := discoverFromDir(c.dir)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark list: %v\n", err)
		return 1
	}
	db, err := store.OpenReadOnly(repo)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark list: %v\n", err)
		return 1
	}
	res := bookmarkListResult{Bookmarks: []bookmarkEntryJSON{}}
	var stored map[string]map[string]bool
	if sc := pf.values["scope"]; sc != "" {
		for _, f := range []string{"base", "head", "compare"} {
			if _, ok := pf.values[f]; ok {
				db.Close()
				fmt.Fprintf(c.stderr, "diffwalk bookmark list: --%s cannot be combined with --scope\n", f)
				return 2
			}
		}
		spec := scopeFromFlag(repo, db, sc)
		res.Scope = spec.key
		res.Stored = true
		if db.Available() {
			stored = db.LoadBookmarks(spec.key)
		}
	} else {
		spec, derr := deriveScope(repo, pf.values["base"], pf.values["head"], pf.values["compare"])
		if derr != nil {
			db.Close()
			fmt.Fprintf(c.stderr, "diffwalk bookmark list: %v\n", derr)
			return 1
		}
		res.Scope = spec.key
		res.Base = spec.baseRef.Label()
		res.Head = spec.head.Label()
		res.Compare = spec.mode.String()
		if db.Available() {
			stored = db.LoadBookmarks(spec.key)
		}
	}
	db.Close()
	entries := loadBookmarkEntries(stored)
	entries = filterBookmarkEntries(entries, pathPatterns)
	entries = filterBookmarkSide(entries, sideKey)
	sortBookmarkEntries(entries, sortKey == "line", pf.bools["reverse"])
	res.Bookmarks = entries
	if pf.bools["json"] {
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(res); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk bookmark list: %v\n", err)
			return 1
		}
		return 0
	}
	if pf.bools["jsonl"] {
		enc := json.NewEncoder(c.stdout)
		for _, e := range entries {
			if err := enc.Encode(e); err != nil {
				fmt.Fprintf(c.stderr, "diffwalk bookmark list: %v\n", err)
				return 1
			}
		}
		return 0
	}
	if len(entries) == 0 {
		fmt.Fprintln(c.stdout, "no bookmarks")
		return 0
	}
	for _, e := range entries {
		fmt.Fprintf(c.stdout, "%s:%d  %s\n", e.Path, e.Line, bookmarkLabel(e.Old, e.New))
	}
	return 0
}

// bookmarkStaleFile and bookmarkStaleLine are the statuses checks reports
// for a bookmark whose path left the change set or whose anchor left the
// file's diff; ok is mirrored from the TUI anchor rules. stored is reported
// for an explicit --scope (no diff to verify against).
const (
	bookmarkStatusOK        = "ok"
	bookmarkStatusStaleFile = "stale-file"
	bookmarkStatusStaleLine = "stale-line"
	bookmarkStatusStored    = "stored"
)

// bookmarkAnchorEvaluator checks bookmark anchors against one derived scope
// with a single ListChanged call and per-path diff/anchor caching, so checks,
// prune and --stdin batches never run git per bookmark.
type bookmarkAnchorEvaluator struct {
	spec     scopeSpec
	changed  map[string]diff.FileEntry
	anchors  map[string][]diffLineAnchor
	loadErr  error
	listDone bool
}

func newBookmarkAnchorEvaluator(spec scopeSpec) *bookmarkAnchorEvaluator {
	return &bookmarkAnchorEvaluator{spec: spec, changed: map[string]diff.FileEntry{}, anchors: map[string][]diffLineAnchor{}}
}

func (e *bookmarkAnchorEvaluator) loadChanged() error {
	if e.listDone {
		return e.loadErr
	}
	e.listDone = true
	files, err := e.spec.repo.ListChanged(e.spec.mode, e.spec.baseRev, e.spec.head.Rev(), nil)
	if err != nil {
		e.loadErr = err
		return err
	}
	for i := range files {
		e.changed[files[i].Path] = files[i]
	}
	return nil
}

// status evaluates one anchor: cacheable changed-file and diff anchor lookups
// decide ok / stale-file / stale-line, with the same reason text the single
// add/remove validation prints. A git failure is returned as err so checks can
// surface it instead of misreporting a stale anchor.
func (e *bookmarkAnchorEvaluator) status(path string, oldLine, newLine int) (status, reason string, err error) {
	if err := e.loadChanged(); err != nil {
		return "", "", err
	}
	target, ok := e.changed[path]
	if !ok {
		return bookmarkStatusStaleFile, fmt.Sprintf("path %q is not in the change set", path), nil
	}
	anchors, cached := e.anchors[path]
	if !cached {
		raw, derr := e.spec.repo.FileDiff(e.spec.mode, e.spec.baseRev, e.spec.head.Rev(), path, target.OldPath, false)
		if derr != nil {
			return "", "", derr
		}
		anchors = parseUnifiedDiffAnchors(raw)
		e.anchors[path] = anchors
	}
	hasNew := newLine > 0
	lineNum := newLine
	if !hasNew {
		lineNum = oldLine
	}
	for _, a := range anchors {
		if hasNew && a.new == lineNum {
			return bookmarkStatusOK, "", nil
		}
		if !hasNew && a.old == lineNum {
			return bookmarkStatusOK, "", nil
		}
	}
	side := "new"
	if !hasNew {
		side = "old"
	}
	return bookmarkStatusStaleLine, fmt.Sprintf("line %s:%d is not in this file's diff", side, lineNum), nil
}

// validateBookmarkAnchor checks that path is a changed file of spec and that
// the anchor exists on the requested side of its diff (new-side anchors are
// present in the head blob, old-side anchors in the base blob), so a CLI
// bookmark always lines up with an anchor the TUI can mark and jump to.
func (c *bookmarkCLI) validateBookmarkAnchor(sub string, spec scopeSpec, path string, oldLine, newLine int) bool {
	ev := newBookmarkAnchorEvaluator(spec)
	st, reason, err := ev.status(path, oldLine, newLine)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark %s: %v\n", sub, err)
		return false
	}
	if st != bookmarkStatusOK {
		fmt.Fprintf(c.stderr, "diffwalk bookmark %s: %s\n", sub, reason)
		return false
	}
	return true
}

// parseBookmarkTarget resolves the target bookmark anchor from either a
// positional PATH:LINE token (new side) or --path with --new/--old.
func (c *bookmarkCLI) parseBookmarkTarget(sub string, pf parsedFlags) (path string, oldLine, newLine int, ok bool) {
	if rawPath, hasPath := pf.values["path"]; hasPath {
		if len(pf.pos) > 0 {
			fmt.Fprintf(c.stderr, "diffwalk bookmark %s: --path cannot be combined with a PATH:LINE argument\n", sub)
			return "", 0, 0, false
		}
		newRaw, hasNew := pf.values["new"]
		oldRaw, hasOld := pf.values["old"]
		if hasNew == hasOld {
			fmt.Fprintf(c.stderr, "diffwalk bookmark %s: --path needs exactly one of --new N or --old M\n", sub)
			return "", 0, 0, false
		}
		raw := newRaw
		if hasOld {
			raw = oldRaw
		}
		n, nerr := strconv.Atoi(strings.TrimSpace(raw))
		if nerr != nil || n <= 0 {
			fmt.Fprintf(c.stderr, "diffwalk bookmark %s: line must be a positive integer (got %q)\n", sub, raw)
			return "", 0, 0, false
		}
		if strings.TrimSpace(rawPath) == "" {
			fmt.Fprintf(c.stderr, "diffwalk bookmark %s: --path needs a value\n", sub)
			return "", 0, 0, false
		}
		if hasOld {
			return rawPath, n, 0, true
		}
		return rawPath, 0, n, true
	}
	if len(pf.pos) != 1 {
		fmt.Fprintf(c.stderr, "diffwalk bookmark %s: need one PATH:LINE argument (or --path PATH --new N|--old M)\n", sub)
		return "", 0, 0, false
	}
	token := pf.pos[0]
	i := strings.LastIndexByte(token, ':')
	if i <= 0 || i == len(token)-1 {
		fmt.Fprintf(c.stderr, "diffwalk bookmark %s: expected PATH:LINE (got %q)\n", sub, token)
		return "", 0, 0, false
	}
	n, nerr := strconv.Atoi(token[i+1:])
	if nerr != nil || n <= 0 {
		fmt.Fprintf(c.stderr, "diffwalk bookmark %s: line must be a positive integer (got %q)\n", sub, token[i+1:])
		return "", 0, 0, false
	}
	return token[:i], 0, n, true
}

// normBookmarkPath resolves a user-supplied path against the working
// directory to a repo-root-relative path.
func normBookmarkPath(repo *git.Repository, dir, p string) (string, error) {
	return repoRelativePath(repo, dir, p)
}

func (c *bookmarkCLI) cmdSet(args []string, add bool) int {
	sub := "remove"
	if add {
		sub = "add"
	}
	if hasHelpFlag(args) {
		fmt.Fprint(c.stdout, usageDocTextFor(c.stdout, bookmarkSubDoc(sub)))
		return 0
	}
	pf, err := parseFlags(args, []string{"path", "new", "old", "scope", "base", "head", "compare"}, []string{"dry-run", "json", "stdin"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark %s: %v\n", sub, err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageTextFor(c.stdout, bookmarkUsage))
		return 0
	}
	if _, ok := pf.values["scope"]; ok {
		fmt.Fprintf(c.stderr, "diffwalk bookmark %s: --scope is only supported by list and checks; bookmark commands derive the current comparison (use --base/--head)\n", sub)
		return 2
	}
	if pf.bools["stdin"] {
		for _, f := range []string{"path", "new", "old"} {
			if _, ok := pf.values[f]; ok {
				fmt.Fprintf(c.stderr, "diffwalk bookmark %s: --stdin cannot be combined with --%s\n", sub, f)
				return 2
			}
		}
		if len(pf.pos) > 0 {
			fmt.Fprintf(c.stderr, "diffwalk bookmark %s: --stdin cannot be combined with a PATH:LINE argument\n", sub)
			return 2
		}
		return c.cmdSetStdin(sub, add, pf)
	}
	path, oldLine, newLine, ok := c.parseBookmarkTarget(sub, pf)
	if !ok {
		return 2
	}
	repo, err := discoverFromDir(c.dir)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark %s: %v\n", sub, err)
		return 1
	}
	spec, err := deriveScope(repo, pf.values["base"], pf.values["head"], pf.values["compare"])
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark %s: %v\n", sub, err)
		return 1
	}
	norm, err := normBookmarkPath(repo, c.dir, path)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark %s: %v\n", sub, err)
		return 1
	}
	if strings.TrimSpace(norm) == "" {
		fmt.Fprintf(c.stderr, "diffwalk bookmark %s: empty path\n", sub)
		return 2
	}
	if !c.validateBookmarkAnchor(sub, spec, norm, oldLine, newLine) {
		return 1
	}
	anchorKey := fmt.Sprintf("n:%d", newLine)
	line := newLine
	if oldLine > 0 {
		anchorKey = fmt.Sprintf("o:%d", oldLine)
		line = oldLine
	}
	dryRun := pf.bools["dry-run"]
	if dryRun {
		db, derr := store.OpenReadOnly(repo)
		if derr != nil {
			fmt.Fprintf(c.stderr, "diffwalk bookmark %s: %v\n", sub, derr)
			return 1
		}
		exists := false
		if db.Available() {
			exists = db.LoadBookmarks(spec.key)[norm][anchorKey]
		}
		db.Close()
		changed := exists != add
		return c.printBookmarkSet(spec, norm, oldLine, newLine, line, anchorKey, changed, dryRun, add, pf.bools["json"])
	}
	db, err := store.Open(repo)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark %s: %v\n", sub, err)
		return 1
	}
	defer db.Close()
	exists := db.LoadBookmarks(spec.key)[norm][anchorKey]
	changed := exists != add
	if changed {
		kind := "range"
		if spec.kind == "mr" {
			kind = "mr"
		}
		if err := db.SetBookmark(spec.key, spec.mode.String(), kind, spec.base, norm, anchorKey, add); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk bookmark %s: %v\n", sub, err)
			return 1
		}
	}
	return c.printBookmarkSet(spec, norm, oldLine, newLine, line, anchorKey, changed, false, add, pf.bools["json"])
}

// bookmarkStdinRow is one JSONL record accepted by add/remove --stdin. The
// extra fields match the bookmark list/checks --jsonl shapes so those streams
// can be piped in directly; they are ignored.
type bookmarkStdinRow struct {
	Path      string `json:"path"`
	New       *int   `json:"new,omitempty"`
	Old       *int   `json:"old,omitempty"`
	Line      *int   `json:"line,omitempty"`
	AnchorKey string `json:"anchorKey,omitempty"`
	Status    string `json:"status,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

type bookmarkStdinTarget struct {
	path      string
	oldLine   int
	newLine   int
	anchorKey string
}

// parseBookmarkStdin parses JSONL bookmark records, validating every line
// before any write. Errors name the 1-based line number.
func parseBookmarkStdin(data string) ([]bookmarkStdinTarget, error) {
	lines := strings.Split(data, "\n")
	out := make([]bookmarkStdinTarget, 0, len(lines))
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		var row bookmarkStdinRow
		if err := decodeStrictObject([]byte(line), &row); err != nil {
			return nil, fmt.Errorf("line %d: invalid JSON: %v", i+1, err)
		}
		row.Path = strings.TrimSpace(row.Path)
		if row.Path == "" {
			return nil, fmt.Errorf("line %d: path is required", i+1)
		}
		path := row.Path
		var oldLine, newLine int
		// list/checks --jsonl always emit both old and new with 0 for the
		// unused side, so an explicit 0 means "not set on that side".
		if row.New != nil && *row.New == 0 {
			row.New = nil
		}
		if row.Old != nil && *row.Old == 0 {
			row.Old = nil
		}
		if row.New != nil && row.Old != nil {
			return nil, fmt.Errorf("line %d: new and old are mutually exclusive", i+1)
		}
		switch {
		case row.AnchorKey != "":
			o, n := bookmarkAnchor(strings.TrimSpace(row.AnchorKey))
			if (n <= 0 && o <= 0) || (n > 0 && o > 0) {
				return nil, fmt.Errorf("line %d: invalid anchorKey %q (use n:N or o:N)", i+1, row.AnchorKey)
			}
			// new/old are optional when anchorKey is given; list --jsonl
			// rows carry all three, and they must agree when they do.
			if row.New != nil && *row.New != n {
				return nil, fmt.Errorf("line %d: new %d disagrees with anchorKey %q", i+1, *row.New, row.AnchorKey)
			}
			if row.Old != nil && *row.Old != o {
				return nil, fmt.Errorf("line %d: old %d disagrees with anchorKey %q", i+1, *row.Old, row.AnchorKey)
			}
			oldLine, newLine = o, n
		case row.New != nil:
			if *row.New <= 0 {
				return nil, fmt.Errorf("line %d: new must be a positive integer", i+1)
			}
			newLine = *row.New
		case row.Old != nil:
			if *row.Old <= 0 {
				return nil, fmt.Errorf("line %d: old must be a positive integer", i+1)
			}
			oldLine = *row.Old
		default:
			// A bare path with a :LINE suffix is a new-side anchor.
			colon := strings.LastIndexByte(path, ':')
			if colon <= 0 || colon == len(path)-1 {
				return nil, fmt.Errorf("line %d: need new, old or anchorKey (or a PATH:LINE path)", i+1)
			}
			n, nerr := strconv.Atoi(path[colon+1:])
			if nerr != nil || n <= 0 {
				return nil, fmt.Errorf("line %d: line must be a positive integer (got %q)", i+1, path[colon+1:])
			}
			path, newLine = path[:colon], n
		}
		anchorKey := fmt.Sprintf("n:%d", newLine)
		if oldLine > 0 {
			anchorKey = fmt.Sprintf("o:%d", oldLine)
		}
		out = append(out, bookmarkStdinTarget{path: path, oldLine: oldLine, newLine: newLine, anchorKey: anchorKey})
	}
	return out, nil
}

// cmdSetStdin applies a batch of add/remove records read from standard input.
// Records are validated upfront; per-record anchor or path failures are
// reported as failed results while the remaining records still apply.
func (c *bookmarkCLI) cmdSetStdin(sub string, add bool, pf parsedFlags) int {
	if c.stdin == nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark %s: --stdin needs a standard input stream\n", sub)
		return 2
	}
	repo, err := discoverFromDir(c.dir)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark %s: %v\n", sub, err)
		return 1
	}
	spec, err := deriveScope(repo, pf.values["base"], pf.values["head"], pf.values["compare"])
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark %s: %v\n", sub, err)
		return 1
	}
	data, rerr := io.ReadAll(c.stdin)
	if rerr != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark %s: read standard input: %v\n", sub, rerr)
		return 2
	}
	targets, perr := parseBookmarkStdin(string(data))
	if perr != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark %s: %v\n", sub, perr)
		return 2
	}
	if len(targets) == 0 {
		fmt.Fprintf(c.stderr, "diffwalk bookmark %s: no bookmark records on standard input\n", sub)
		return 2
	}
	dryRun := pf.bools["dry-run"]
	jsonOut := pf.bools["json"]
	action := "unbookmarked"
	if add {
		action = "bookmarked"
	}
	summary := bookmarkStdinSummary{Action: action, Scope: spec.key, Results: make([]bookmarkStdinResult, 0, len(targets)), DryRun: dryRun}
	ev := newBookmarkAnchorEvaluator(spec)
	// Read the current bookmarks once; each planned write updates the local
	// copy so repeated records for the same anchor stay idempotent.
	var existing map[string]map[string]bool
	var ro *store.DB
	var writable *store.DB
	openReadOnly := func() (*store.DB, error) {
		if ro != nil {
			return ro, nil
		}
		db, derr := store.OpenReadOnly(repo)
		if derr != nil {
			return nil, derr
		}
		ro = db
		existing = map[string]map[string]bool{}
		if db.Available() {
			existing = db.LoadBookmarks(spec.key)
		}
		return db, nil
	}
	defer func() {
		if ro != nil {
			ro.Close()
		}
		if writable != nil {
			writable.Close()
		}
	}()
	fail := func(sub string, res bookmarkStdinResult, msg string) {
		res.Error = msg
		summary.Failed++
		summary.Results = append(summary.Results, res)
		fmt.Fprintf(c.stderr, "diffwalk bookmark %s: %s:%d: %s\n", sub, res.Path, res.Line, msg)
	}
	for _, t := range targets {
		line := bookmarkLine(t.oldLine, t.newLine)
		res := bookmarkStdinResult{Path: t.path, Old: t.oldLine, New: t.newLine, Line: line, AnchorKey: t.anchorKey}
		norm, nerr := normBookmarkPath(repo, c.dir, t.path)
		if nerr != nil {
			fail(sub, res, nerr.Error())
			continue
		}
		if strings.TrimSpace(norm) == "" {
			fail(sub, res, "empty path")
			continue
		}
		res.Path = norm
		st, reason, verr := ev.status(norm, t.oldLine, t.newLine)
		if verr != nil {
			fail(sub, res, verr.Error())
			continue
		}
		if st != bookmarkStatusOK {
			fail(sub, res, reason)
			continue
		}
		if _, oerr := openReadOnly(); oerr != nil {
			fail(sub, res, oerr.Error())
			continue
		}
		exists := existing[norm][t.anchorKey]
		changed := exists != add
		if changed && !dryRun {
			if writable == nil {
				writable, err = store.Open(repo)
				if err != nil {
					fail(sub, res, err.Error())
					continue
				}
			}
			kind := "range"
			if spec.kind == "mr" {
				kind = "mr"
			}
			if werr := writable.SetBookmark(spec.key, spec.mode.String(), kind, spec.base, norm, t.anchorKey, add); werr != nil {
				fail(sub, res, werr.Error())
				continue
			}
			byAnchor := existing[norm]
			if byAnchor == nil {
				byAnchor = map[string]bool{}
				existing[norm] = byAnchor
			}
			if add {
				byAnchor[t.anchorKey] = true
			} else {
				delete(byAnchor, t.anchorKey)
				if len(byAnchor) == 0 {
					delete(existing, norm)
				}
			}
		}
		res.Changed = changed
		if changed {
			summary.Changed++
		} else {
			summary.Unchanged++
		}
		summary.Results = append(summary.Results, res)
		if !jsonOut {
			word := action
			switch {
			case !changed:
				word = "already " + action
			case dryRun:
				word = "would be " + action
			}
			fmt.Fprintf(c.stdout, "%s %s:%d\n", word, norm, line)
		}
	}
	if jsonOut {
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(summary); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk bookmark %s: %v\n", sub, err)
			return 1
		}
	}
	if summary.Failed > 0 {
		return 1
	}
	return 0
}

func (c *bookmarkCLI) printBookmarkSet(spec scopeSpec, path string, oldLine, newLine, line int, anchorKey string, changed, dryRun, add, jsonOut bool) int {
	action := "unbookmarked"
	if add {
		action = "bookmarked"
	}
	if jsonOut {
		res := bookmarkSetResult{
			Action: action, Scope: spec.key, Path: path, Old: oldLine, New: newLine,
			AnchorKey: anchorKey, Changed: changed, DryRun: dryRun,
		}
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(res); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk bookmark: %v\n", err)
			return 1
		}
		return 0
	}
	word := action
	switch {
	case !changed:
		// Already in the requested state: say so instead of claiming a write.
		word = "already " + action
	case dryRun:
		word = "would be " + action
	}
	fmt.Fprintf(c.stdout, "%s %s:%d\n", word, path, line)
	return 0
}

func (c *bookmarkCLI) cmdClear(args []string) int {
	if hasHelpFlag(args) {
		fmt.Fprint(c.stdout, usageDocTextFor(c.stdout, bookmarkSubDoc("clear")))
		return 0
	}
	pf, err := parseFlags(args, []string{"scope", "base", "head", "compare"}, []string{"dry-run", "json"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark clear: %v\n", err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageTextFor(c.stdout, bookmarkUsage))
		return 0
	}
	if len(pf.pos) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk bookmark clear: unexpected argument %q\n", pf.pos[0])
		return 2
	}
	if _, ok := pf.values["scope"]; ok {
		fmt.Fprintln(c.stderr, "diffwalk bookmark clear: --scope is only supported by list and checks; bookmark commands derive the current comparison (use --base/--head)")
		return 2
	}
	repo, err := discoverFromDir(c.dir)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark clear: %v\n", err)
		return 1
	}
	spec, err := deriveScope(repo, pf.values["base"], pf.values["head"], pf.values["compare"])
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark clear: %v\n", err)
		return 1
	}
	dryRun := pf.bools["dry-run"]
	jsonOut := pf.bools["json"]
	if dryRun {
		ro, rerr := store.OpenReadOnly(repo)
		if rerr != nil {
			fmt.Fprintf(c.stderr, "diffwalk bookmark clear: %v\n", rerr)
			return 1
		}
		var byPath map[string]map[string]bool
		if ro.Available() {
			byPath = ro.LoadBookmarks(spec.key)
		}
		ro.Close()
		entries := loadBookmarkEntries(byPath)
		sortBookmarkEntries(entries, false, false)
		return c.printBookmarkClear(spec.key, entries, dryRun, jsonOut)
	}
	// Real clear: open read-only first so an empty scope never creates the
	// database, then delete in one transaction and report exactly the rows
	// that transaction removed.
	ro, rerr := store.OpenReadOnly(repo)
	if rerr != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark clear: %v\n", rerr)
		return 1
	}
	hasAny := false
	if ro.Available() {
		hasAny = len(ro.LoadBookmarks(spec.key)) > 0
	}
	ro.Close()
	if !hasAny {
		return c.printBookmarkClear(spec.key, nil, false, jsonOut)
	}
	db, err := store.Open(repo)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark clear: %v\n", err)
		return 1
	}
	removed, derr := db.DeleteBookmarks(spec.key)
	db.Close()
	if derr != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark clear: %v\n", derr)
		return 1
	}
	entries := make([]bookmarkEntryJSON, 0, len(removed))
	for _, r := range removed {
		o, n := bookmarkAnchor(r.AnchorKey)
		entries = append(entries, bookmarkEntryJSON{Path: r.Path, Old: o, New: n, Line: bookmarkLine(o, n), AnchorKey: r.AnchorKey})
	}
	sortBookmarkEntries(entries, false, false)
	return c.printBookmarkClear(spec.key, entries, false, jsonOut)
}

func (c *bookmarkCLI) printBookmarkClear(scope string, entries []bookmarkEntryJSON, dryRun, jsonOut bool) int {
	paths := make([]string, 0, len(entries))
	for _, e := range entries {
		paths = append(paths, fmt.Sprintf("%s:%d", e.Path, e.Line))
	}
	if jsonOut {
		res := bookmarkClearResult{Action: "cleared", Scope: scope, Paths: paths, Count: len(paths), DryRun: dryRun}
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(res); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk bookmark: %v\n", err)
			return 1
		}
		return 0
	}
	if len(entries) == 0 {
		fmt.Fprintln(c.stdout, "no bookmarks")
		return 0
	}
	label := "cleared"
	if dryRun {
		label = "would be cleared"
	}
	for _, e := range entries {
		fmt.Fprintf(c.stdout, "%s:%d  %s  %s\n", e.Path, e.Line, bookmarkLabel(e.Old, e.New), label)
	}
	return 0
}

// cmdChecks lists each bookmark of the scope with its status against the
// derived change set and diff. Read-only: never creates the database.
func (c *bookmarkCLI) cmdChecks(args []string) int {
	if hasHelpFlag(args) {
		fmt.Fprint(c.stdout, usageDocTextFor(c.stdout, bookmarkSubDoc("checks")))
		return 0
	}
	pathPatterns, rest, perr := extractMarkPaths(args)
	if perr != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark checks: %v\n", perr)
		return 2
	}
	for _, pat := range pathPatterns {
		if verr := validateMarkGlob(pat); verr != nil {
			fmt.Fprintf(c.stderr, "diffwalk bookmark checks: --path %q: %v\n", pat, verr)
			return 2
		}
	}
	pf, err := parseFlags(rest, []string{"scope", "base", "head", "compare", "sort"}, []string{"json", "jsonl", "reverse"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark checks: %v\n", err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageTextFor(c.stdout, bookmarkUsage))
		return 0
	}
	if pf.bools["json"] && pf.bools["jsonl"] {
		fmt.Fprintln(c.stderr, "diffwalk bookmark checks: --jsonl cannot be combined with --json")
		return 2
	}
	if len(pf.pos) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk bookmark checks: unexpected argument %q\n", pf.pos[0])
		return 2
	}
	sortKey := strings.ToLower(strings.TrimSpace(pf.values["sort"]))
	if sortKey == "" {
		sortKey = "path"
	}
	if sortKey != "path" && sortKey != "line" {
		fmt.Fprintf(c.stderr, "diffwalk bookmark checks: unknown sort %q (use path or line)\n", pf.values["sort"])
		return 2
	}
	repo, err := discoverFromDir(c.dir)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark checks: %v\n", err)
		return 1
	}
	db, err := store.OpenReadOnly(repo)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark checks: %v\n", err)
		return 1
	}
	res := bookmarkChecksResult{Bookmarks: []bookmarkCheckEntryJSON{}}
	var entries []bookmarkEntryJSON
	var spec scopeSpec
	storedScope := false
	if sc := pf.values["scope"]; sc != "" {
		for _, f := range []string{"base", "head", "compare"} {
			if _, ok := pf.values[f]; ok {
				db.Close()
				fmt.Fprintf(c.stderr, "diffwalk bookmark checks: --%s cannot be combined with --scope\n", f)
				return 2
			}
		}
		spec = scopeFromFlag(repo, db, sc)
		storedScope = true
		res.Scope = spec.key
		res.Stored = true
	} else {
		var derr error
		spec, derr = deriveScope(repo, pf.values["base"], pf.values["head"], pf.values["compare"])
		if derr != nil {
			db.Close()
			fmt.Fprintf(c.stderr, "diffwalk bookmark checks: %v\n", derr)
			return 1
		}
		res.Scope = spec.key
		res.Base = spec.baseRef.Label()
		res.Head = spec.head.Label()
		res.Compare = spec.mode.String()
	}
	var byPath map[string]map[string]bool
	if db.Available() {
		byPath = db.LoadBookmarks(spec.key)
	}
	db.Close()
	entries = filterBookmarkEntries(loadBookmarkEntries(byPath), pathPatterns)
	sortBookmarkEntries(entries, sortKey == "line", pf.bools["reverse"])
	checkEntries := make([]bookmarkCheckEntryJSON, 0, len(entries))
	errorCount := 0
	var ev *bookmarkAnchorEvaluator
	if !storedScope {
		ev = newBookmarkAnchorEvaluator(spec)
	}
	for _, e := range entries {
		ce := bookmarkCheckEntryJSON{bookmarkEntryJSON: e}
		if storedScope {
			ce.Status = bookmarkStatusStored
		} else {
			st, reason, verr := ev.status(e.Path, e.Old, e.New)
			if verr != nil {
				ce.Status = "error"
				ce.Reason = verr.Error()
				errorCount++
				res.Stale++
			} else {
				ce.Status = st
				ce.Reason = reason
				if st != bookmarkStatusOK {
					res.Stale++
				}
			}
		}
		checkEntries = append(checkEntries, ce)
	}
	res.Bookmarks = checkEntries
	if pf.bools["json"] {
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(res); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk bookmark checks: %v\n", err)
			return 1
		}
		if errorCount > 0 {
			return 1
		}
		return 0
	}
	if pf.bools["jsonl"] {
		enc := json.NewEncoder(c.stdout)
		for _, ce := range checkEntries {
			if err := enc.Encode(ce); err != nil {
				fmt.Fprintf(c.stderr, "diffwalk bookmark checks: %v\n", err)
				return 1
			}
		}
		if errorCount > 0 {
			return 1
		}
		return 0
	}
	if len(checkEntries) == 0 {
		fmt.Fprintln(c.stdout, "no bookmarks")
		if errorCount > 0 {
			return 1
		}
		return 0
	}
	for _, ce := range checkEntries {
		fmt.Fprintf(c.stdout, "%s  %s:%d  %s\n", ce.Status, ce.Path, ce.Line, bookmarkLabel(ce.Old, ce.New))
	}
	if errorCount > 0 {
		return 1
	}
	return 0
}

// staleBookmarkEntries evaluates entries against spec and returns the stale
// ones (path or anchor no longer matching the derived diff). A git error is
// returned so prune never deletes based on an unreadable diff.
func (c *bookmarkCLI) staleBookmarkEntries(ev *bookmarkAnchorEvaluator, entries []bookmarkEntryJSON) ([]bookmarkEntryJSON, error) {
	stale := make([]bookmarkEntryJSON, 0, len(entries))
	for _, e := range entries {
		st, _, verr := ev.status(e.Path, e.Old, e.New)
		if verr != nil {
			return nil, verr
		}
		if st != bookmarkStatusOK {
			stale = append(stale, e)
		}
	}
	return stale, nil
}

func (c *bookmarkCLI) cmdPrune(args []string) int {
	if hasHelpFlag(args) {
		fmt.Fprint(c.stdout, usageDocTextFor(c.stdout, bookmarkSubDoc("prune")))
		return 0
	}
	pf, err := parseFlags(args, []string{"scope", "base", "head", "compare"}, []string{"dry-run", "json"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark prune: %v\n", err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageTextFor(c.stdout, bookmarkUsage))
		return 0
	}
	if len(pf.pos) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk bookmark prune: unexpected argument %q\n", pf.pos[0])
		return 2
	}
	if _, ok := pf.values["scope"]; ok {
		fmt.Fprintln(c.stderr, "diffwalk bookmark prune: --scope is only supported by list and checks; bookmark commands derive the current comparison (use --base/--head)")
		return 2
	}
	repo, err := discoverFromDir(c.dir)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark prune: %v\n", err)
		return 1
	}
	spec, err := deriveScope(repo, pf.values["base"], pf.values["head"], pf.values["compare"])
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark prune: %v\n", err)
		return 1
	}
	dryRun := pf.bools["dry-run"]
	jsonOut := pf.bools["json"]
	ro, rerr := store.OpenReadOnly(repo)
	if rerr != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark prune: %v\n", rerr)
		return 1
	}
	var byPath map[string]map[string]bool
	if ro.Available() {
		byPath = ro.LoadBookmarks(spec.key)
	}
	ro.Close()
	entries := loadBookmarkEntries(byPath)
	ev := newBookmarkAnchorEvaluator(spec)
	stale, serr := c.staleBookmarkEntries(ev, entries)
	if serr != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark prune: %v\n", serr)
		return 1
	}
	totalStale := len(stale)
	sortBookmarkEntries(stale, false, false)
	if dryRun || totalStale == 0 {
		return c.printBookmarkPrune(spec.key, stale, totalStale, dryRun, jsonOut)
	}
	db, err := store.Open(repo)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark prune: %v\n", err)
		return 1
	}
	rows := make([]store.BookmarkRow, 0, len(stale))
	for _, e := range stale {
		rows = append(rows, store.BookmarkRow{Path: e.Path, AnchorKey: e.AnchorKey})
	}
	removed, derr := db.DeleteBookmarksByKeys(spec.key, rows)
	db.Close()
	if derr != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark prune: %v\n", derr)
		return 1
	}
	removedEntries := make([]bookmarkEntryJSON, 0, len(removed))
	for _, r := range removed {
		o, n := bookmarkAnchor(r.AnchorKey)
		removedEntries = append(removedEntries, bookmarkEntryJSON{Path: r.Path, Old: o, New: n, Line: bookmarkLine(o, n), AnchorKey: r.AnchorKey})
	}
	sortBookmarkEntries(removedEntries, false, false)
	return c.printBookmarkPrune(spec.key, removedEntries, totalStale, false, jsonOut)
}

func (c *bookmarkCLI) printBookmarkPrune(scope string, entries []bookmarkEntryJSON, staleFound int, dryRun, jsonOut bool) int {
	paths := make([]string, 0, len(entries))
	for _, e := range entries {
		paths = append(paths, fmt.Sprintf("%s:%d", e.Path, e.Line))
	}
	if jsonOut {
		res := bookmarkPruneResult{Action: "pruned", Scope: scope, Paths: paths, Count: len(paths), Stale: staleFound, DryRun: dryRun}
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(res); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk bookmark: %v\n", err)
			return 1
		}
		return 0
	}
	if len(entries) == 0 {
		fmt.Fprintln(c.stdout, "no stale bookmarks")
		return 0
	}
	label := "pruned"
	if dryRun {
		label = "would be pruned"
	}
	for _, e := range entries {
		fmt.Fprintf(c.stdout, "%s:%d  %s  %s\n", e.Path, e.Line, bookmarkLabel(e.Old, e.New), label)
	}
	return 0
}
