package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/git"
	"github.com/lonsty/diffwalk/internal/store"
)

const commentUsage = `usage:
  diffwalk comment list [--json] [--status open|resolved|outdated]... [--scope KEY] [--base REF] [--target REF] [--compare MODE] [--commit REF] [--commits OLDEST..NEWEST]
  diffwalk comment show <id> [--json] [--scope KEY] [--base REF] [--target REF] [--compare MODE] [--commit REF] [--commits OLDEST..NEWEST]
  diffwalk comment reply <id> --as NAME --message TEXT|- [--resolve|--reopen]
  diffwalk comment resolve <id> --as NAME
  diffwalk comment reopen <id> --as NAME
  diffwalk comment delete <id> --as NAME

All write commands require --as NAME (agents pass e.g. --as Claude).
--message - reads the reply body from standard input.
Without --scope, list derives the current scope from the work tree the same
way the TUI does. --commit REF targets one commit (REF^..REF); --commits
OLDEST..NEWEST targets a contiguous commit range. --status filters list to
open, resolved or outdated comments (repeatable or comma-separated).
`

// commentCLI holds the injectable environment for testing.
type commentCLI struct {
	stdout io.Writer
	stderr io.Writer
	stdin  io.Reader
	dir    string // working directory used to discover the repository
}

func runCommentCLI(args []string) int {
	c := &commentCLI{stdout: os.Stdout, stderr: os.Stderr, stdin: os.Stdin}
	if len(args) == 0 {
		fmt.Fprint(c.stderr, commentUsage)
		return 2
	}
	return c.run(args)
}

// ---------------------------------------------------------------------------
// JSON output shapes
// ---------------------------------------------------------------------------

type cliMessage struct {
	Seq       int    `json:"seq"`
	Author    string `json:"author"`
	Source    string `json:"source"`
	Body      string `json:"body"`
	CreatedAt string `json:"createdAt"`
}

type cliComment struct {
	ID              string       `json:"id"`
	Scope           string       `json:"scope"`
	Path            string       `json:"path"`
	Old             int          `json:"old"`
	New             int          `json:"new"`
	Quote           string       `json:"quote"`
	Blob            string       `json:"blob"`
	Resolved        bool         `json:"resolved"`
	ResolvedBy      string       `json:"resolvedBy"`
	ResolvedSource  string       `json:"resolvedSource"`
	ResolvedAt      string       `json:"resolvedAt"`
	Author          string       `json:"author"`
	Source          string       `json:"source"`
	CreatedAt       string       `json:"createdAt"`
	UpdatedAt       string       `json:"updatedAt"`
	Outdated        bool         `json:"outdated"`
	OutdatedUnknown bool         `json:"outdatedUnknown,omitempty"`
	Messages        []cliMessage `json:"messages"`
}

func timeStr(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func timeVal(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func toCLIComment(c comment.Comment, scope string, outdated, outdatedUnknown bool) cliComment {
	out := cliComment{
		ID: c.ID, Scope: scope, Path: c.Path, Old: c.Old, New: c.New, Quote: c.Quote, Blob: c.Blob,
		Resolved: c.Resolved, ResolvedBy: c.ResolvedBy, ResolvedSource: string(c.ResolvedSource),
		ResolvedAt: timeStr(c.ResolvedAt), Author: c.Author, Source: string(c.Source),
		CreatedAt: timeVal(c.CreatedAt), UpdatedAt: timeVal(c.UpdatedAt),
		Outdated: outdated, OutdatedUnknown: outdatedUnknown,
	}
	out.Messages = make([]cliMessage, 0, len(c.Messages))
	for _, m := range c.Messages {
		out.Messages = append(out.Messages, cliMessage{
			Seq: m.Seq, Author: m.Author, Source: string(m.Source), Body: m.Body, CreatedAt: timeVal(m.CreatedAt),
		})
	}
	return out
}

// ---------------------------------------------------------------------------
// Scope resolution
// ---------------------------------------------------------------------------

type scopeSpec struct {
	repo    *git.Repository
	key     string
	mode    git.CompareMode
	kind    string
	base    string
	source  string  // source rev used for the derived identity
	target  git.Ref // resolved target ref (zero value = working tree)
	derived bool
	// commitRange is set when the scope comes from --commit or --commits;
	// it replaces the source/target pair for listing and outdated checks.
	commitRange *git.CommitRange
}

// deriveScope computes the review scope from the repository's current refs
// using the same rules as the TUI startup path.
func deriveScope(repo *git.Repository, baseFlag, targetFlag, compareFlag string) (scopeSpec, error) {
	return deriveScopeRange(repo, baseFlag, targetFlag, compareFlag, "", "")
}

// deriveScopeRange is deriveScope extended with commit range selectors: a
// single commit (--commit REF, compared as REF^..REF) or a contiguous range
// (--commits OLDEST..NEWEST). A commit range is always two-dot and derives
// the same scope key the TUI commit/commits modes produce.
func deriveScopeRange(repo *git.Repository, baseFlag, targetFlag, compareFlag, commitFlag, commitsFlag string) (scopeSpec, error) {
	if compareFlag == "" {
		compareFlag = os.Getenv("DIFFWALK_COMPARE")
	}
	mode, err := git.ParseCompareMode(compareFlag)
	if err != nil {
		return scopeSpec{}, err
	}
	if commitFlag != "" || commitsFlag != "" {
		if commitFlag != "" && commitsFlag != "" {
			return scopeSpec{}, fmt.Errorf("use either --commit or --commits, not both")
		}
		oldest, newest := commitFlag, commitFlag
		if commitsFlag != "" {
			if strings.Contains(commitsFlag, "...") {
				return scopeSpec{}, fmt.Errorf("--commits needs OLDEST..NEWEST (two dots)")
			}
			a, b, ok := strings.Cut(commitsFlag, "..")
			if !ok || a == "" || b == "" || strings.Contains(b, "..") || strings.HasPrefix(b, ".") {
				return scopeSpec{}, fmt.Errorf("--commits needs OLDEST..NEWEST")
			}
			oldest, newest = a, b
		}
		cr, err := repo.RangeCommits(oldest, newest)
		if err != nil {
			return scopeSpec{}, err
		}
		source := git.Ref{Commit: cr.Base, Short: repo.ShortRev(cr.Base)}
		if cr.Base == git.EmptyTreeHash {
			source.Short = "empty"
		}
		target := git.Ref{Commit: cr.Newest, Short: repo.ShortRev(cr.Newest)}
		key, _ := store.ReviewIdentity(repo, git.CompareTwoDot, source, target, repo.HeadBranchName())
		return scopeSpec{
			repo: repo, key: key, mode: git.CompareTwoDot, kind: cr.Kind, base: cr.Base,
			source: source.Rev(), target: target, derived: true, commitRange: &cr,
		}, nil
	}
	base := baseFlag
	if base == "" {
		base = os.Getenv("DIFFWALK_BASE")
	}
	if base == "" {
		base = repo.AutoBase()
	}
	if base == "" {
		return scopeSpec{}, fmt.Errorf("cannot determine the source ref; pass --base")
	}
	source, err := resolveRefArg(repo, base)
	if err != nil {
		return scopeSpec{}, fmt.Errorf("--base %q: %w", base, err)
	}
	var target git.Ref
	if targetFlag != "" {
		target, err = resolveRefArg(repo, targetFlag)
		if err != nil {
			return scopeSpec{}, fmt.Errorf("--target %q: %w", targetFlag, err)
		}
	}
	headBranch := repo.HeadBranchName()
	key, mr := store.ReviewIdentity(repo, mode, source, target, headBranch)
	kind := "range"
	if mr {
		kind = "mr"
	}
	baseCommit := store.BaselineCommit(repo, mode, source, target)
	return scopeSpec{repo: repo, key: key, mode: mode, kind: kind, base: baseCommit, source: source.Rev(), target: target, derived: true}, nil
}

// scopeFromFlag builds a scopeSpec for an explicitly passed --scope key,
// backfilling mode, base commit and kind from the stored scope row when the
// key matches one. Outdated state stays unknown for such explicitly supplied
// scopes because their comparison refs are not known here.
func scopeFromFlag(repo *git.Repository, db *store.DB, sc string) scopeSpec {
	spec := scopeSpec{repo: repo, key: sc, derived: false}
	for _, si := range db.ListScopes() {
		if si.Key == sc {
			spec.mode, _ = git.ParseCompareMode(si.Mode)
			spec.base = si.BaseCommit
			spec.kind = si.Kind
		}
	}
	return spec
}

// resolveRefArg turns a CLI ref argument into a git.Ref matching what the
// TUI picker produces: a branch name (or a branch-like ref) becomes a branch
// ref, while a commit hash or other revision becomes a pinned commit ref. The
// argument must resolve to a commit.
func resolveRefArg(repo *git.Repository, arg string) (git.Ref, error) {
	commit, err := repo.Out("rev-parse", "--verify", arg+"^{commit}")
	if err != nil || commit == "" {
		return git.Ref{}, fmt.Errorf("cannot resolve %q to a commit", arg)
	}
	// Only a local or remote-tracking branch name is a branch ref, matching
	// what the TUI picker produces for a branch; commit hashes, tags and other
	// revisions are pinned commits.
	if sym, err := repo.Out("rev-parse", "--symbolic-full-name", arg); err == nil {
		if strings.HasPrefix(sym, "refs/heads/") || strings.HasPrefix(sym, "refs/remotes/") {
			return git.Ref{Branch: arg}.Resolved(repo), nil
		}
	}
	return git.Ref{Commit: commit, Short: shortRev(repo, commit)}.Resolved(repo), nil
}

func shortRev(repo *git.Repository, commit string) string {
	if s, err := repo.Out("rev-parse", "--short", commit); err == nil && s != "" {
		return s
	}
	if len(commit) > 8 {
		return commit[:8]
	}
	return commit
}

// outdatedMap derives outdated state for the comments in scope by comparing
// against the repository's current refs. When the scope was explicitly
// supplied we cannot know which refs it came from, so outdated is left
// unknown for the CLI caller.
func outdatedMap(spec scopeSpec, comments map[string]map[string]comment.Comment) (map[string]map[string]bool, bool) {
	if !spec.derived || spec.repo == nil {
		return nil, false
	}
	files, err := spec.repo.ListChanged(spec.mode, spec.source, spec.target.Rev(), nil)
	if err != nil {
		return nil, false
	}
	target := spec.target
	blobs := comment.AnchorBlobs{Target: map[string]string{}, Base: map[string]string{}}
	targetPaths := make([]string, 0, len(files))
	oldPaths := make([]string, 0, len(files))
	for i := range files {
		targetPaths = append(targetPaths, files[i].Path)
		old := files[i].OldPath
		if old == "" {
			old = files[i].Path
		}
		oldPaths = append(oldPaths, old)
	}
	tfps := spec.repo.Fingerprints(target.Rev(), targetPaths)
	bfps := spec.repo.Fingerprints(spec.base, oldPaths)
	for i := range files {
		p := files[i].Path
		blobs.Target[p] = tfps[p]
		old := files[i].OldPath
		if old == "" {
			old = p
		}
		blobs.Base[old] = bfps[old]
	}
	return comment.ComputeOutdated(spec.repo, spec.base, target, files, blobs, comments), true
}

// ---------------------------------------------------------------------------
// Command implementations
// ---------------------------------------------------------------------------

func (c *commentCLI) run(args []string) int {
	if len(args) == 0 {
		fmt.Fprint(c.stderr, commentUsage)
		return 2
	}
	sub := args[0]
	rest := args[1:]
	switch sub {
	case "help", "-h", "--help":
		fmt.Fprint(c.stdout, commentUsage)
		return 0
	case "list":
		return c.cmdList(rest)
	case "show":
		return c.cmdShow(rest)
	case "reply":
		return c.cmdReply(rest)
	case "resolve":
		return c.cmdResolve(rest, true)
	case "reopen":
		return c.cmdResolve(rest, false)
	case "delete":
		return c.cmdDelete(rest)
	default:
		fmt.Fprintf(c.stderr, "diffwalk comment: unknown subcommand %q\n\n%s", sub, commentUsage)
		return 2
	}
}

// parsedFlags is a tiny flag scanner shared by the comment subcommands.
type parsedFlags struct {
	values map[string]string
	multi  map[string][]string
	bools  map[string]bool
	pos    []string
}

func parseFlags(args []string, valueFlags, boolFlags []string) (parsedFlags, error) {
	return parseFlagsMulti(args, valueFlags, boolFlags, nil)
}

// parseFlagsMulti is parseFlags with a set of repeatable value flags: each
// occurrence (including comma-separated values) is collected into multi.
func parseFlagsMulti(args []string, valueFlags, boolFlags, multiFlags []string) (parsedFlags, error) {
	isValue := map[string]bool{}
	for _, f := range valueFlags {
		isValue[f] = true
	}
	isMulti := map[string]bool{}
	for _, f := range multiFlags {
		isMulti[f] = true
	}
	isBool := map[string]bool{}
	for _, f := range boolFlags {
		isBool[f] = true
	}
	p := parsedFlags{values: map[string]string{}, multi: map[string][]string{}, bools: map[string]bool{}}
	addMulti := func(key, val string) {
		for _, v := range strings.Split(val, ",") {
			if v = strings.TrimSpace(v); v != "" {
				p.multi[key] = append(p.multi[key], v)
			}
		}
		// Record that the flag was supplied even when every segment was
		// empty, so callers can reject "--status=" instead of treating it
		// as if the flag were absent.
		p.bools["__seen_"+key] = true
	}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			p.pos = append(p.pos, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(a, "--") || a == "-" {
			p.pos = append(p.pos, a)
			continue
		}
		name := strings.TrimPrefix(a, "--")
		if eq := strings.IndexByte(name, '='); eq >= 0 {
			key, val := name[:eq], name[eq+1:]
			if isMulti[key] {
				addMulti(key, val)
				continue
			}
			if !isValue[key] {
				return p, fmt.Errorf("unknown flag --%s", key)
			}
			p.values[key] = val
			continue
		}
		switch {
		case isBool[name]:
			p.bools[name] = true
		case isMulti[name]:
			if i+1 >= len(args) {
				return p, fmt.Errorf("flag --%s needs a value", name)
			}
			addMulti(name, args[i+1])
			i++
		case isValue[name]:
			if i+1 >= len(args) {
				return p, fmt.Errorf("flag --%s needs a value", name)
			}
			p.values[name] = args[i+1]
			i++
		default:
			return p, fmt.Errorf("unknown flag --%s", name)
		}
	}
	return p, nil
}

// openRepoDB discovers the repository from the working directory and opens
// the database for it. On failure it writes the error and returns false.
func (c *commentCLI) openRepoDB() (*git.Repository, *store.DB, bool) {
	repo, err := discoverIn(c.dir)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment: %v\n", err)
		return nil, nil, false
	}
	db, err := store.Open(repo)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment: %v\n", err)
		return nil, nil, false
	}
	return repo, db, true
}

// discoverIn discovers the git repository at or above dir (empty means the
// process working directory).
func discoverIn(dir string) (*git.Repository, error) {
	if dir == "" {
		return git.Discover()
	}
	old, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	if err := os.Chdir(dir); err != nil {
		return nil, err
	}
	defer os.Chdir(old)
	return git.Discover()
}

// cliStatusTypes validates and normalizes --status values: open, resolved and
// outdated, the mutually exclusive three-type vocabulary. Unknown values are
// returned as an error naming the first offender.
func cliStatusTypes(raw []string) ([]string, error) {
	seen := map[string]bool{}
	var out []string
	for _, v := range raw {
		v = strings.ToLower(strings.TrimSpace(v))
		switch v {
		case "open", "resolved", "outdated":
			if !seen[v] {
				seen[v] = true
				out = append(out, v)
			}
		default:
			return nil, fmt.Errorf("unknown --status %q (use open, resolved or outdated)", v)
		}
	}
	return out, nil
}

// commentStatusType returns the three-type classification of one comment:
// outdated (resolved or not), otherwise resolved, otherwise open.
func commentStatusType(resolved, outdated bool) string {
	switch {
	case outdated:
		return "outdated"
	case resolved:
		return "resolved"
	default:
		return "open"
	}
}

func (c *commentCLI) cmdList(args []string) int {
	pf, err := parseFlagsMulti(args, []string{"scope", "base", "target", "compare", "commit", "commits"}, []string{"json"}, []string{"status"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment list: %v\n", err)
		return 2
	}
	if pf.bools["__seen_status"] && len(pf.multi["status"]) == 0 {
		fmt.Fprintln(c.stderr, `diffwalk comment list: --status needs a value (use open, resolved or outdated)`)
		return 2
	}
	statusFilter, err := cliStatusTypes(pf.multi["status"])
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment list: %v\n", err)
		return 2
	}
	if len(pf.pos) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk comment list: unexpected argument %q\n", pf.pos[0])
		return 2
	}
	repo, db, ok := c.openRepoDB()
	if !ok {
		return 1
	}
	defer db.Close()
	var spec scopeSpec
	if sc := pf.values["scope"]; sc != "" {
		spec = scopeFromFlag(repo, db, sc)
	} else {
		spec, err = deriveScopeRange(repo, pf.values["base"], pf.values["target"], pf.values["compare"], pf.values["commit"], pf.values["commits"])
		if err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment list: %v\n", err)
			return 1
		}
	}
	comments := db.LoadComments(spec.key)
	outdated, known := outdatedMap(spec, comments)
	if len(statusFilter) > 0 && !known {
		fmt.Fprintln(c.stderr, "diffwalk comment list: --status needs the comment scope to be derived from the current work tree (pass --base/--target so outdated state is known)")
		return 1
	}
	filterSet := map[string]bool{}
	for _, st := range statusFilter {
		filterSet[st] = true
	}

	// Flatten and order by path, line, creation time, id.
	type entry struct {
		path string
		c    comment.Comment
	}
	var items []entry
	for path, byID := range comments {
		for _, cm := range byID {
			if len(filterSet) > 0 {
				st := commentStatusType(cm.Resolved, known && outdated[path][cm.ID])
				if !filterSet[st] {
					continue
				}
			}
			items = append(items, entry{path: path, c: cm})
		}
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].path != items[j].path {
			return items[i].path < items[j].path
		}
		li, lj := comment.Line(items[i].c), comment.Line(items[j].c)
		if li != lj {
			return li < lj
		}
		if !items[i].c.CreatedAt.Equal(items[j].c.CreatedAt) {
			return items[i].c.CreatedAt.Before(items[j].c.CreatedAt)
		}
		return items[i].c.ID < items[j].c.ID
	})

	if pf.bools["json"] {
		out := make([]cliComment, 0, len(items))
		for _, it := range items {
			out = append(out, toCLIComment(it.c, spec.key, known && outdated[it.path][it.c.ID], !known))
		}
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(out); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment list: %v\n", err)
			return 1
		}
		return 0
	}
	fmt.Fprintf(c.stdout, "scope: %s\n", spec.key)
	if len(items) == 0 {
		fmt.Fprintln(c.stdout, "no comments")
		return 0
	}
	for _, it := range items {
		cm := it.c
		status := "open"
		switch {
		case cm.Resolved:
			status = "resolved"
			if cm.ResolvedBy != "" {
				status += " by " + cm.ResolvedBy
			}
		}
		if known && outdated[it.path][cm.ID] {
			status += " (outdated)"
		}
		anchor := comment.LocationShort(&cm)
		summary := commentSummarySingle(cm.RootText())
		noun := "messages"
		if len(cm.Messages) == 1 {
			noun = "message"
		}
		fmt.Fprintf(c.stdout, "%s  %s  %s  [%s]  %s: %s (%d %s)\n",
			cm.ID, it.path, anchor, status, nonEmpty(cm.RootAuthor(), "unknown"), summary, len(cm.Messages), noun)
	}
	return 0
}

func commentSummarySingle(s string) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	for i := range lines {
		lines[i] = strings.TrimRight(lines[i], "\r")
	}
	return strings.Join(lines, " ↵ ")
}

func nonEmpty(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}

func (c *commentCLI) cmdShow(args []string) int {
	pf, err := parseFlags(args, []string{"scope", "base", "target", "compare", "commit", "commits"}, []string{"json"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment show: %v\n", err)
		return 2
	}
	if len(pf.pos) != 1 {
		fmt.Fprintf(c.stderr, "diffwalk comment show: need exactly one comment id\n")
		return 2
	}
	repo, db, ok := c.openRepoDB()
	if !ok {
		return 1
	}
	defer db.Close()
	cm, err := db.GetComment(pf.pos[0])
	if err != nil {
		return c.failLookup(err, pf.pos[0])
	}
	commentScope, err := db.CommentScope(cm.ID)
	if err != nil {
		return c.failLookup(err, pf.pos[0])
	}
	var spec scopeSpec
	if sc := pf.values["scope"]; sc != "" {
		spec = scopeFromFlag(repo, db, sc)
	} else {
		spec, err = deriveScopeRange(repo, pf.values["base"], pf.values["target"], pf.values["compare"], pf.values["commit"], pf.values["commits"])
		if err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment show: %v\n", err)
			return 1
		}
	}
	scopeOut := commentScope
	outdated := false
	outdatedUnknown := true
	if spec.key == commentScope {
		comments := db.LoadComments(spec.key)
		if outdatedMapAll, known := outdatedMap(spec, comments); known {
			outdated = outdatedMapAll[cm.Path][cm.ID]
			outdatedUnknown = false
		}
	}
	if pf.bools["json"] {
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(toCLIComment(cm, scopeOut, outdated, outdatedUnknown)); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment show: %v\n", err)
			return 1
		}
		return 0
	}
	status := "open"
	if cm.Resolved {
		status = "resolved"
		if cm.ResolvedBy != "" {
			status += " by " + cm.ResolvedBy + " (" + string(cm.ResolvedSource) + ")"
		}
		if cm.ResolvedAt != nil {
			status += " at " + timeStr(cm.ResolvedAt)
		}
	}
	if outdated {
		status += " (outdated)"
	}
	fmt.Fprintf(c.stdout, "id: %s\n", cm.ID)
	fmt.Fprintf(c.stdout, "scope: %s\n", scopeOut)
	fmt.Fprintf(c.stdout, "path: %s  (%s)\n", cm.Path, comment.LocationShort(&cm))
	fmt.Fprintf(c.stdout, "status: %s\n", status)
	if cm.Quote != "" {
		fmt.Fprintf(c.stdout, "quote: %s\n", cm.Quote)
	}
	fmt.Fprintln(c.stdout, "messages:")
	for _, m := range cm.Messages {
		fmt.Fprintf(c.stdout, "  #%d %s [%s] %s\n", m.Seq, m.Author, m.Source, timeVal(m.CreatedAt))
		for _, ln := range strings.Split(strings.TrimRight(m.Body, "\n"), "\n") {
			fmt.Fprintf(c.stdout, "    %s\n", ln)
		}
	}
	return 0
}

func (c *commentCLI) failLookup(err error, id string) int {
	if errors.Is(err, store.ErrCommentNotFound) {
		fmt.Fprintf(c.stderr, "diffwalk comment: comment %q not found in this repository\n", id)
	} else {
		fmt.Fprintf(c.stderr, "diffwalk comment: %v\n", err)
	}
	return 1
}

func (c *commentCLI) cmdReply(args []string) int {
	pf, err := parseFlags(args, []string{"as", "message"}, []string{"resolve", "reopen"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment reply: %v\n", err)
		return 2
	}
	if len(pf.pos) != 1 {
		fmt.Fprintf(c.stderr, "diffwalk comment reply: need exactly one comment id\n")
		return 2
	}
	actor, ok := requireActor(c, pf)
	if !ok {
		return 2
	}
	if pf.bools["resolve"] && pf.bools["reopen"] {
		fmt.Fprintln(c.stderr, "diffwalk comment reply: --resolve and --reopen are mutually exclusive")
		return 2
	}
	msg, has := pf.values["message"]
	if !has {
		fmt.Fprintln(c.stderr, "diffwalk comment reply: --message is required")
		return 2
	}
	if msg == "-" {
		b, err := io.ReadAll(c.stdin)
		if err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment reply: read stdin: %v\n", err)
			return 1
		}
		msg = string(b)
	}
	body := strings.TrimSpace(msg)
	if body == "" {
		fmt.Fprintln(c.stderr, "diffwalk comment reply: reply message is empty")
		return 2
	}
	_, db, ok := c.openRepoDB()
	if !ok {
		return 1
	}
	defer db.Close()
	cm, err := db.AddReply(pf.pos[0], body, actor, pf.bools["resolve"], pf.bools["reopen"])
	if err != nil {
		return c.failLookup(err, pf.pos[0])
	}
	status := "open"
	if cm.Resolved {
		status = "resolved"
	}
	fmt.Fprintf(c.stdout, "replied to %s (message %d, %s)\n", cm.ID, len(cm.Messages), status)
	return 0
}

func (c *commentCLI) cmdResolve(args []string, resolved bool) int {
	sub := "resolve"
	if !resolved {
		sub = "reopen"
	}
	pf, err := parseFlags(args, []string{"as"}, nil)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment %s: %v\n", sub, err)
		return 2
	}
	if len(pf.pos) != 1 {
		fmt.Fprintf(c.stderr, "diffwalk comment %s: need exactly one comment id\n", sub)
		return 2
	}
	actor, ok := requireActor(c, pf)
	if !ok {
		return 2
	}
	_, db, ok := c.openRepoDB()
	if !ok {
		return 1
	}
	defer db.Close()
	cm, err := db.SetResolved(pf.pos[0], resolved, actor)
	if err != nil {
		return c.failLookup(err, pf.pos[0])
	}
	if resolved {
		fmt.Fprintf(c.stdout, "%s resolved by %s\n", cm.ID, actor.Name)
	} else {
		fmt.Fprintf(c.stdout, "%s reopened by %s\n", cm.ID, actor.Name)
	}
	return 0
}

func (c *commentCLI) cmdDelete(args []string) int {
	pf, err := parseFlags(args, []string{"as"}, nil)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment delete: %v\n", err)
		return 2
	}
	if len(pf.pos) != 1 {
		fmt.Fprintf(c.stderr, "diffwalk comment delete: need exactly one comment id\n")
		return 2
	}
	if _, ok := requireActor(c, pf); !ok {
		return 2
	}
	_, db, ok := c.openRepoDB()
	if !ok {
		return 1
	}
	defer db.Close()
	if err := db.DeleteComment(pf.pos[0]); err != nil {
		return c.failLookup(err, pf.pos[0])
	}
	fmt.Fprintf(c.stdout, "%s deleted\n", pf.pos[0])
	return 0
}

// requireActor parses the mandatory --as identity for CLI writes. The source
// recorded for CLI writes is always claude.
func requireActor(c *commentCLI, pf parsedFlags) (store.Actor, bool) {
	name := strings.TrimSpace(pf.values["as"])
	if name == "" {
		fmt.Fprintln(c.stderr, "diffwalk comment: --as <name> is required (for example --as Claude)")
		return store.Actor{}, false
	}
	return store.Actor{Name: name, Source: comment.SourceClaude}, true
}
