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
	dir    string // working directory used for repository discovery
}

const bookmarkUsage = `usage:
  diffwalk bookmark list [--json|--jsonl] [--scope KEY] [--path PATTERN]...
    [--sort path|line] [--reverse] [--base REF] [--head REF] [--compare MODE]
  diffwalk bookmark add (PATH:LINE | --path PATH (--new N | --old M))
    [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]
  diffwalk bookmark remove (PATH:LINE | --path PATH (--new N | --old M))
    [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]
  diffwalk bookmark clear [--dry-run] [--json] [--base REF] [--head REF] [--compare MODE]

diffwalk bookmark reads and updates the diff page bookmarks (the B key in the
TUI) from the global SQLite database. Bookmarks are stored per repository and
review scope, keyed by file path and line anchor (new-side line, or old-side
line for deletions).

list prints every bookmark of the current comparison, one "<path>:<line>  new N"
(or "old M") line per bookmark in path order; --sort line orders by line first,
--reverse flips the order. --path PATTERN (repeatable; gitignore-style glob, *
and ? within one segment, ** across segments, case-sensitive; union) keeps only
matching paths. --json prints {scope,base,head,compare,bookmarks:[{path,old,new,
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
writing.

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

The comparison is derived from the work tree like the mark and comment CLIs
(DIFFWALK_BASE and DIFFWALK_COMPARE provide defaults); --scope is only accepted
by list. Read-only commands (list and every --dry-run) and a no-op clear open
the store read-only and never create the database. Every subcommand accepts
-h/--help and prints this usage on stdout (exit 0).
`

func runBookmarkCLI(args []string) int {
	c := &bookmarkCLI{stdout: os.Stdout, stderr: os.Stderr}
	if len(args) == 0 {
		fmt.Fprint(c.stderr, usageText(bookmarkUsage))
		return 2
	}
	return c.run(args)
}

func (c *bookmarkCLI) run(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(c.stderr, usageText(bookmarkUsage))
		return 2
	}
	sub := args[0]
	rest := args[1:]
	switch sub {
	case "help", "-h", "--help":
		fmt.Fprint(c.stdout, usageText(bookmarkUsage))
		return 0
	case "list":
		return c.cmdList(rest)
	case "add":
		return c.cmdSet(rest, true)
	case "remove":
		return c.cmdSet(rest, false)
	case "clear":
		return c.cmdClear(rest)
	default:
		fmt.Fprintf(c.stderr, "diffwalk bookmark: unknown subcommand %q\n\n%s", sub, usageText(bookmarkUsage))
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

func (c *bookmarkCLI) cmdList(args []string) int {
	if hasHelpFlag(args) {
		fmt.Fprint(c.stdout, usageText(bookmarkUsage))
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
	pf, err := parseFlags(rest, []string{"scope", "base", "head", "compare", "sort"}, []string{"json", "jsonl", "reverse"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark list: %v\n", err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageText(bookmarkUsage))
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

// validateBookmarkAnchor checks that path is a changed file of spec and that
// the anchor exists on the requested side of its diff (new-side anchors are
// present in the head blob, old-side anchors in the base blob), so a CLI
// bookmark always lines up with an anchor the TUI can mark and jump to.
func (c *bookmarkCLI) validateBookmarkAnchor(sub string, spec scopeSpec, path string, oldLine, newLine int) bool {
	files, err := spec.repo.ListChanged(spec.mode, spec.baseRev, spec.head.Rev(), nil)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark %s: %v\n", sub, err)
		return false
	}
	var target *diff.FileEntry
	for i := range files {
		if files[i].Path == path {
			target = &files[i]
			break
		}
	}
	if target == nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark %s: path %q is not in the change set\n", sub, path)
		return false
	}
	raw, err := spec.repo.FileDiff(spec.mode, spec.baseRev, spec.head.Rev(), path, target.OldPath, false)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark %s: %v\n", sub, err)
		return false
	}
	hasNew := newLine > 0
	lineNum := newLine
	if !hasNew {
		lineNum = oldLine
	}
	for _, a := range parseUnifiedDiffAnchors(raw) {
		if hasNew && a.new == lineNum {
			return true
		}
		if !hasNew && a.old == lineNum {
			return true
		}
	}
	side := "new"
	if !hasNew {
		side = "old"
	}
	fmt.Fprintf(c.stderr, "diffwalk bookmark %s: line %s:%d is not in this file's diff\n", sub, side, lineNum)
	return false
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
		fmt.Fprint(c.stdout, usageText(bookmarkUsage))
		return 0
	}
	pf, err := parseFlags(args, []string{"path", "new", "old", "scope", "base", "head", "compare"}, []string{"dry-run", "json"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark %s: %v\n", sub, err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageText(bookmarkUsage))
		return 0
	}
	if _, ok := pf.values["scope"]; ok {
		fmt.Fprintf(c.stderr, "diffwalk bookmark %s: --scope is only supported by list; bookmark commands derive the current comparison (use --base/--head)\n", sub)
		return 2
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
		fmt.Fprint(c.stdout, usageText(bookmarkUsage))
		return 0
	}
	pf, err := parseFlags(args, []string{"scope", "base", "head", "compare"}, []string{"dry-run", "json"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk bookmark clear: %v\n", err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, usageText(bookmarkUsage))
		return 0
	}
	if len(pf.pos) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk bookmark clear: unexpected argument %q\n", pf.pos[0])
		return 2
	}
	if _, ok := pf.values["scope"]; ok {
		fmt.Fprintln(c.stderr, "diffwalk bookmark clear: --scope is only supported by list; bookmark commands derive the current comparison (use --base/--head)")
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
