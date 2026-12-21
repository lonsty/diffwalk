// Package git wraps the git command line for diffwalk: repository discovery,
// ref and commit enumeration, change listing and per-file diffs. Every command
// runs at the repository root with a neutralised environment, so paths are
// repo-relative regardless of the caller's working directory.
package git

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/lonsty/diffwalk/internal/diff"
)

// Ref is one end of the comparison. Keeping the branch alongside the commit
// matters when the same commit is reachable from several branches: the picker
// should reopen on the branch the user actually chose, not the first one
// containing the hash. The zero value is the working tree.
type Ref struct {
	Branch string // branch the commit belongs to; "" means the working tree
	Commit string // full hash; "" means the branch tip
	Short  string // abbreviated hash for display, resolved once
	Behind int    // commits between Commit and the branch tip; 0 when at the tip or unknown
	AtTip  bool   // Commit is the latest commit of Branch (resolved by Resolved)
}

// Rev is the argument handed to git.
func (r Ref) Rev() string {
	if r.Commit != "" {
		return r.Commit
	}
	if r.Branch == "" {
		return ""
	}
	return r.Branch
}

// Label is what a chip, list row or debug line shows: "branch", "branch@hash"
// with a " ~N" suffix when the commit sits N behind the branch tip, or just
// the hash when no branch is recorded.
func (r Ref) Label() string {
	var out string
	switch {
	case r.Branch == "" && r.Commit == "":
		return "working tree"
	case r.Commit == "":
		out = r.Branch
	default:
		short := r.Short
		if short == "" {
			short = r.Commit[:min(8, len(r.Commit))]
		}
		if r.Branch == "" {
			out = short
		} else {
			out = r.Branch + "@" + short
		}
	}
	if r.Behind > 0 {
		out += " ~" + strconv.Itoa(r.Behind)
	}
	return out
}

// Resolved fills Short, the full Commit hash and the distance to the branch
// tip from git, once.
func (r Ref) Resolved(repo *Repository) Ref {
	if r.Commit != "" {
		if full, err := repo.Out("rev-parse", "--verify", r.Commit+"^{commit}"); err == nil && full != "" {
			r.Commit = full
		}
	}
	if r.Short == "" && r.Commit != "" {
		if s, err := repo.Out("rev-parse", "--short", r.Commit); err == nil {
			r.Short = s
		}
	}
	if r.Short == "" && r.Branch != "" && r.Commit == "" {
		if s, err := repo.Out("rev-parse", "--short", r.Branch); err == nil {
			r.Short = s
		}
	}
	if r.Commit != "" && r.Branch != "" {
		r.Behind = 0
		r.AtTip = false
		// Fast path: the commit is exactly the branch tip, so no history walk
		// is needed.
		if tip, err := repo.Out("rev-parse", "--verify", r.Branch+"^{commit}"); err == nil && tip != "" && tip == r.Commit {
			r.AtTip = true
		} else if _, err := repo.Out("merge-base", "--is-ancestor", r.Commit, r.Branch); err == nil {
			// Only a commit that is actually reachable from the branch has a
			// meaningful distance to its tip; anything else stays unknown (0).
			if out, err := repo.Out("rev-list", "--count", r.Commit+".."+r.Branch); err == nil {
				if n, err := strconv.Atoi(strings.TrimSpace(out)); err == nil {
					if n > 0 {
						r.Behind = n
					} else {
						r.AtTip = true
					}
				}
			}
		}
	}
	return r
}

// Repository is a git work tree rooted at Dir. It holds only immutable
// configuration; all methods are safe for concurrent use.
type Repository struct {
	Dir     string
	Remotes []string

	// OnCommand, when set, is called with the git arguments of every command
	// the repository starts. Tests use it to assert subprocess counts; leave
	// nil in normal use.
	OnCommand func(args []string)
}

// Discover locates the work tree containing the current directory.
func Discover() (*Repository, error) {
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return nil, fmt.Errorf("not inside a git work tree")
	}
	dir := strings.TrimRight(string(out), "\n")
	r := &Repository{Dir: dir}
	r.loadRemotes()
	return r, nil
}

// Open returns a Repository for a known work tree directory.
func Open(dir string) *Repository {
	r := &Repository{Dir: dir}
	r.loadRemotes()
	return r
}

func (r *Repository) loadRemotes() {
	out, err := r.Out("remote")
	if err != nil {
		return
	}
	r.Remotes = nil
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			r.Remotes = append(r.Remotes, l)
		}
	}
}

// IsRemote reports whether a path prefix is a configured remote name.
func (r *Repository) IsRemote(name string) bool {
	for _, rem := range r.Remotes {
		if rem == name {
			return true
		}
	}
	return false
}

// Cmd builds a git command that always runs from the repo root.
func (r *Repository) Cmd(args ...string) *exec.Cmd {
	if r.OnCommand != nil {
		r.OnCommand(append([]string(nil), args...))
	}
	// --no-pager: a configured pager (delta, less, ...) can replace or swallow
	// stdout even when it is a pipe, and this program parses that output.
	cmd := exec.Command("git", append([]string{"--no-pager"}, args...)...)
	cmd.Dir = r.Dir
	// Paths come back as UTF-8 instead of the octal escapes git uses by
	// default for non-ASCII names. GIT_PAGER and GIT_TERMINAL_PROMPT are
	// neutralised for the same reason as --no-pager.
	cmd.Env = append(os.Environ(),
		"GIT_CONFIG_COUNT=1",
		"GIT_CONFIG_KEY_0=core.quotepath", "GIT_CONFIG_VALUE_0=false",
		"GIT_PAGER=cat", "GIT_TERMINAL_PROMPT=0",
	)
	return cmd
}

// Out runs git and returns trimmed stdout. On failure it surfaces git's own
// message instead of "exit status 128".
func (r *Repository) Out(args ...string) (string, error) {
	cmd := r.Cmd(args...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return strings.TrimRight(string(out), "\n"),
				fmt.Errorf("%s", strings.TrimPrefix(msg, "fatal: "))
		}
	}
	return strings.TrimRight(string(out), "\n"), err
}

// RawOut runs git and returns stdout unchanged (used for NUL-delimited output).
func (r *Repository) RawOut(args ...string) (string, error) {
	cmd := r.Cmd(args...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return string(out), fmt.Errorf("%s", strings.TrimPrefix(msg, "fatal: "))
		}
	}
	return string(out), err
}

// FetchAll runs `git fetch --all` non-interactively with a timeout. It only
// updates the remote-tracking refs; the working tree and local branches are
// untouched. Credential and SSH prompts are disabled (GIT_TERMINAL_PROMPT=0
// and SSH BatchMode=yes unless the caller already set GIT_SSH_COMMAND), so an
// unreachable remote fails instead of waiting for input.
func (r *Repository) FetchAll(timeout time.Duration) error {
	if r.OnCommand != nil {
		r.OnCommand([]string{"fetch", "--all"})
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "--no-pager", "fetch", "--all")
	cmd.Dir = r.Dir
	env := append(os.Environ(),
		"GIT_CONFIG_COUNT=1",
		"GIT_CONFIG_KEY_0=core.quotepath", "GIT_CONFIG_VALUE_0=false",
		"GIT_PAGER=cat", "GIT_TERMINAL_PROMPT=0",
	)
	if _, ok := os.LookupEnv("GIT_SSH_COMMAND"); !ok {
		env = append(env, "GIT_SSH_COMMAND=ssh -o BatchMode=yes")
	}
	cmd.Env = env
	var stderr strings.Builder
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return fmt.Errorf("fetch timed out after %s", timeout)
		}
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return fmt.Errorf("%s", strings.TrimPrefix(msg, "fatal: "))
		}
		return err
	}
	return nil
}

// ---------- comparison range ----------

// CompareMode selects how the two refs are compared.
//
// CompareTwoDot compares the two ends directly (`git diff source target`),
// matching what an IDE shows when diffing two branches.
// CompareThreeDot first resolves the fork point (`git merge-base`) and
// compares that against the target, so only the target's own changes since
// the fork are listed.
type CompareMode int

const (
	CompareTwoDot CompareMode = iota
	CompareThreeDot
)

func (m CompareMode) String() string {
	switch m {
	case CompareThreeDot:
		return "three-dot"
	default:
		return "two-dot"
	}
}

// ParseCompareMode accepts "two-dot"/"2-dot"/"2"/"two" and the three-dot
// equivalents.
func ParseCompareMode(s string) (CompareMode, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "two-dot", "2-dot", "two", "2", "two_dot", "2dot":
		return CompareTwoDot, nil
	case "three-dot", "3-dot", "three", "3", "three_dot", "3dot":
		return CompareThreeDot, nil
	}
	return CompareTwoDot, fmt.Errorf("unknown compare mode %q (use two-dot or three-dot)", s)
}

// DiffRange returns the two arguments that make `git diff` compare base
// against head.
//
// A single revision makes git compare it with the *working tree*, which is only
// what we want when head is empty. When head names a ref, both must be passed
// or the target branch is silently ignored and the tree shows the difference
// between the source and the checked-out files instead.
func (r *Repository) DiffRange(mode CompareMode, base, head string) ([]string, error) {
	if base == "" {
		return []string{"HEAD"}, nil // no base: working tree vs HEAD
	}
	if mode == CompareTwoDot {
		if head == "" {
			return []string{base}, nil // base vs the working tree
		}
		return []string{base, head}, nil
	}
	mb, err := r.MergeBase(base, head)
	if err != nil {
		return nil, err
	}
	if head == "" {
		return []string{mb}, nil // target is the working tree
	}
	return []string{mb, head}, nil
}

// MergeBase resolves the fork point of two refs. `to` empty means HEAD.
// Without it, comparing against a branch that has moved would also show
// every commit that branch gained since the fork — not just our changes.
func (r *Repository) MergeBase(from, to string) (string, error) {
	if to == "" {
		to = "HEAD"
	}
	if out, err := r.Out("merge-base", from, to); err == nil && out != "" {
		return out, nil
	}
	// no common ancestor (unrelated histories, or a raw commit that is an
	// ancestor of itself): fall back to the ref itself
	if out, err := r.Out("rev-parse", "--verify", from); err == nil && out != "" {
		return out, nil
	}
	return "", fmt.Errorf("unknown ref %q", from)
}

// AutoBase picks a base when none was given.
func (r *Repository) AutoBase() string {
	if len(r.Remotes) > 0 {
		for _, c := range []string{"origin/main", "origin/master", "origin/HEAD"} {
			if _, err := r.Out("rev-parse", "--verify", c); err == nil {
				return c
			}
		}
		if up, err := r.Out("rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}"); err == nil && up != "" {
			return up
		}
	}
	for _, c := range []string{"main", "master"} {
		if _, err := r.Out("rev-parse", "--verify", c); err == nil {
			return c
		}
	}
	return ""
}

// HasCommits reports whether HEAD resolves.
func (r *Repository) HasCommits() bool {
	_, err := r.Out("rev-parse", "--verify", "--quiet", "HEAD")
	return err == nil
}

// ProjectName is the repository directory name.
func (r *Repository) ProjectName() string {
	if r.Dir == "" {
		return "diffwalk"
	}
	return filepath.Base(r.Dir)
}

// GitDir is the absolute path of the repository's git directory.
func (r *Repository) GitDir() string {
	if out, err := r.Out("rev-parse", "--absolute-git-dir"); err == nil && out != "" {
		return out
	}
	return filepath.Join(r.Dir, ".git")
}

// HeadBranchName is the checked-out branch, or "" when detached.
func (r *Repository) HeadBranchName() string {
	n, err := r.Out("rev-parse", "--abbrev-ref", "HEAD")
	if err != nil || n == "HEAD" {
		return ""
	}
	return n
}

// HeadInfo is a one-shot snapshot of HEAD: the checked-out branch ("" when
// detached), the full and abbreviated hashes of HEAD, and the number of
// commits reachable from it. It lets the quick-pick bar be rebuilt without
// asking git the same HEAD questions once per button.
type HeadInfo struct {
	Branch string
	Hash   string
	Short  string
	Count  int
}

// HeadSnapshot reads the HeadInfo in three fixed git calls. A repository
// without commits yields the zero value (all entries unavailable).
func (r *Repository) HeadSnapshot() HeadInfo {
	info := HeadInfo{Branch: r.HeadBranchName()}
	if out, err := r.Out("log", "-1", "--format=%H %h", "HEAD", "--"); err == nil && out != "" {
		if hash, short, ok := strings.Cut(out, " "); ok {
			info.Hash, info.Short = hash, short
		}
	}
	if out, err := r.Out("rev-list", "--count", "HEAD"); err == nil {
		info.Count, _ = strconv.Atoi(out)
	}
	return info
}

// ---------- changed files ----------

// ListChanged returns the files changed between base and head under the
// compare mode. head empty means the working tree, which also contributes
// untracked files. exclude (optional, nil means no filtering) classifies each
// path as a low-attention file: the entries are still returned, only marked.
func (r *Repository) ListChanged(mode CompareMode, base, head string, exclude func(string) bool) ([]diff.FileEntry, error) {
	rng, err := r.DiffRange(mode, base, head)
	if err != nil {
		return nil, err
	}

	// Status letters and rename pairs come from --name-status; line counts
	// come from --numstat. Both use -M to detect renames and -z so that any
	// legal path (tabs, newlines, non-ASCII) parses unambiguously.
	statusOut, err := r.RawOut(append([]string{"diff", "--name-status", "-M", "-z"}, rng...)...)
	if err != nil {
		return nil, err
	}
	numOut, err := r.RawOut(append([]string{"diff", "--numstat", "-M", "-z"}, rng...)...)
	if err != nil {
		return nil, err
	}

	entries := parseNameStatusZ(statusOut)
	for path, st := range entries {
		st.LowAttention = exclude != nil && exclude(path)
		entries[path] = st
	}

	parseNumstatZ(numOut, entries)

	// Untracked files only belong to the comparison when the target is the
	// working tree. Diffing two commits has nothing untracked to contribute.
	if head == "" {
		if untracked, err := r.RawOut("ls-files", "--others", "--exclude-standard", "-z"); err == nil {
			for _, p := range strings.Split(untracked, "\x00") {
				if p == "" {
					continue
				}
				if _, ok := entries[p]; !ok {
					entries[p] = diff.FileEntry{
						Path:         p,
						Status:       diff.Untracked,
						LowAttention: exclude != nil && exclude(p),
					}
				}
			}
		}
	}

	list := make([]diff.FileEntry, 0, len(entries))
	for _, e := range entries {
		list = append(list, e)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Path < list[j].Path })
	return list, nil
}

func parseNameStatusZ(out string) map[string]diff.FileEntry {
	entries := map[string]diff.FileEntry{}
	toks := strings.Split(out, "\x00")
	for i := 0; i < len(toks); {
		code := toks[i]
		i++
		if code == "" {
			continue
		}
		status := diff.Status(code[0])
		switch status {
		case diff.Renamed:
			if i+1 >= len(toks) {
				return entries
			}
			oldPath, newPath := toks[i], toks[i+1]
			i += 2
			entries[newPath] = diff.FileEntry{Path: newPath, OldPath: oldPath, Status: status}
		default:
			if i >= len(toks) {
				return entries
			}
			p := toks[i]
			i++
			if status != diff.Added && status != diff.Deleted && status != diff.Modified {
				status = diff.Modified
			}
			entries[p] = diff.FileEntry{Path: p, Status: status}
		}
	}
	return entries
}

func parseNumstatZ(out string, entries map[string]diff.FileEntry) {
	toks := strings.Split(out, "\x00")
	for i := 0; i < len(toks); {
		tok := toks[i]
		i++
		if tok == "" {
			continue
		}
		parts := strings.SplitN(tok, "\t", 3)
		if len(parts) != 3 {
			continue
		}
		added, deleted, rest := parts[0], parts[1], parts[2]
		path := rest
		if path == "" {
			// rename record: "added\tdeleted\t" NUL old NUL new NUL
			if i+1 >= len(toks) {
				return
			}
			path = toks[i+1]
			i += 2
		}
		e, ok := entries[path]
		if !ok {
			continue
		}
		if added == "-" || deleted == "-" {
			e.IsBinary = true
		} else {
			e.Added, _ = strconv.Atoi(added)
			e.Deleted, _ = strconv.Atoi(deleted)
		}
		entries[path] = e
	}
}

// ---------- branches and commits ----------

// BranchEntry is one selectable branch.
type BranchEntry struct {
	Name    string
	Short   string // tip commit, abbreviated
	When    string
	Current bool
}

// ListBranches returns local and remote branches, newest first.
// Local branches come first so `master` beats `origin/master`.
func (r *Repository) ListBranches() []BranchEntry {
	collect := func(scope string) []BranchEntry {
		out, err := r.Out("for-each-ref", "--sort=-committerdate",
			"--format=%(refname:short)\t%(objectname:short)\t%(committerdate:relative)\t%(HEAD)", scope)
		if err != nil {
			return nil
		}
		var res []BranchEntry
		for _, line := range strings.Split(out, "\n") {
			f := strings.Split(line, "\t")
			if len(f) < 4 || f[0] == "" {
				continue
			}
			name := f[0]
			// refs/remotes/<remote>/HEAD shortens to just "<remote>"
			if !strings.Contains(name, "/") && scope == "refs/remotes" {
				continue
			}
			if strings.HasSuffix(name, "/HEAD") {
				continue
			}
			res = append(res, BranchEntry{
				Name: name, Short: f[1], When: f[2], Current: f[3] == "*",
			})
		}
		return res
	}

	var out []BranchEntry
	out = append(out, collect("refs/heads")...)
	out = append(out, collect("refs/remotes")...)
	return out
}

// CommitEntry is one row of the commit column.
type CommitEntry struct {
	Short   string
	Hash    string
	When    string
	Author  string
	Subject string
}

// ListCommits returns the newest commits reachable from ref.
func (r *Repository) ListCommits(ref string, n int) []CommitEntry {
	return r.ListCommitsPage(ref, 0, n)
}

// ListCommitsPage returns up to n commits reachable from ref, skipping the
// newest skip commits. It lets a caller page through a long history without
// loading every commit up front.
func (r *Repository) ListCommitsPage(ref string, skip, n int) []CommitEntry {
	if n < 1 {
		return nil
	}
	args := []string{"log", "-n", strconv.Itoa(n)}
	if skip > 0 {
		args = append(args, "--skip="+strconv.Itoa(skip))
	}
	args = append(args, "--format=%h\t%H\t%cr\t%an\t%s", ref, "--")
	out, err := r.Out(args...)
	if err != nil {
		return nil
	}
	var res []CommitEntry
	for _, line := range strings.Split(out, "\n") {
		f := strings.SplitN(line, "\t", 5)
		if len(f) < 5 {
			continue
		}
		res = append(res, CommitEntry{
			Short: f[0], Hash: f[1], When: f[2], Author: f[3], Subject: f[4],
		})
	}
	return res
}

// ---------- commit ranges ----------

// EmptyTreeHash is git's well-known empty tree object. A root commit has no
// parent, so its diff is taken against this hash.
const EmptyTreeHash = "4b825dc642cb6eb9a060e54bf8d69288fbee4904"

// CommitRange is an inclusive range of consecutive commits whose diff is
// base..head. Kind is "commit" (one commit), "commits" (a contiguous run),
// or "range" (ordinary ref comparison, see CompareMode).
type CommitRange struct {
	Kind   string // "range", "commit", "commits"
	Base   string // resolved base tree (commit hash or EmptyTreeHash)
	Head   string // resolved head commit hash
	Oldest string // oldest commit of the range (full hash)
	Newest string // newest commit of the range (full hash)
	Count  int    // number of commits in the range
}

// CommitParent returns the first parent of commit, or EmptyTreeHash for a
// root commit. Merge commits use their first parent, matching `commit^`.
func (r *Repository) CommitParent(commit string) string {
	if out, err := r.Out("rev-parse", "--verify", commit+"^1"); err == nil && out != "" {
		return out
	}
	return EmptyTreeHash
}

// ResolveCommitRange turns one or more consecutive commit hashes (oldest..
// newest, newest may be repeated for a single commit) into a CommitRange.
// The caller supplies the resolved full hashes in history order (oldest
// first). Root commits compare against the empty tree; merge commits use
// their first parent.
func (r *Repository) CommitRange(oldest, newest string, count int) CommitRange {
	return CommitRange{
		Kind:   commitRangeKind(count),
		Base:   r.CommitParent(oldest),
		Head:   newest,
		Oldest: oldest,
		Newest: newest,
		Count:  count,
	}
}

// RangeCommits resolves an oldest/newest pair of commit-ish revisions into a
// CommitRange, counting the commits in parent(oldest)..newest.
func (r *Repository) RangeCommits(oldestRev, newestRev string) (CommitRange, error) {
	oldest, err := r.Out("rev-parse", "--verify", oldestRev+"^{commit}")
	if err != nil || oldest == "" {
		return CommitRange{}, fmt.Errorf("cannot resolve %q to a commit", oldestRev)
	}
	newest, err := r.Out("rev-parse", "--verify", newestRev+"^{commit}")
	if err != nil || newest == "" {
		return CommitRange{}, fmt.Errorf("cannot resolve %q to a commit", newestRev)
	}
	base := r.CommitParent(oldest)
	count := 1
	if out, err := r.Out("rev-list", "--count", base+".."+newest); err == nil {
		if n, err := strconv.Atoi(out); err == nil && n > 0 {
			count = n
		}
	}
	return CommitRange{Kind: commitRangeKind(count), Base: base, Head: newest, Oldest: oldest, Newest: newest, Count: count}, nil
}

func commitRangeKind(count int) string {
	if count == 1 {
		return "commit"
	}
	return "commits"
}

// ShortRev returns the abbreviated hash of commit.
func (r *Repository) ShortRev(commit string) string {
	if s, err := r.Out("rev-parse", "--short", commit); err == nil && s != "" {
		return s
	}
	if len(commit) > 8 {
		return commit[:8]
	}
	return commit
}

// ParentOf returns the abbreviated hash of commit's first parent, or "" for a
// root commit (whose parent is the empty tree).
func (r *Repository) ParentOf(commit string) string {
	p := r.CommitParent(commit)
	if p == EmptyTreeHash {
		return ""
	}
	return r.ShortRev(p)
}

// ---------- file diff ----------

// FileDiff returns the unified diff of one file between two refs under the
// compare mode. full=true expands the context to the whole file (IDE-style
// "show file"). oldPath is the source-side path for a renamed file; pass ""
// otherwise.
func (r *Repository) FileDiff(mode CompareMode, from, to, path, oldPath string, full bool) (string, error) {
	ctx := []string{"--unified=3"}
	if full {
		// larger than any real file; git clamps to the file length
		ctx = []string{"--unified=1000000"}
	}

	// Untracked file: compare against /dev/null.
	if to == "" && !r.Tracked(path) && r.Exists(path) {
		a := []string{"diff", "--no-color", "--no-index"}
		a = append(a, ctx...)
		a = append(a, "/dev/null", path)
		out, _ := r.Cmd(a...).Output()
		return string(out), nil
	}

	rng, err := r.DiffRange(mode, from, to)
	if err != nil {
		return "", err
	}
	args := append([]string{"diff", "--no-color", "-M"}, ctx...)
	args = append(args, rng...)
	args = append(args, "--", path)
	if oldPath != "" && oldPath != path {
		args = append(args, oldPath)
	}
	out, err := r.Cmd(args...).Output()
	return string(out), err
}

// Tracked reports whether path is known to the index.
func (r *Repository) Tracked(path string) bool {
	_, err := r.Out("ls-files", "--error-unmatch", path)
	return err == nil
}

// Exists reports whether path exists in the work tree.
func (r *Repository) Exists(path string) bool {
	_, err := os.Stat(filepath.Join(r.Dir, path))
	return err == nil
}

// Fingerprint returns a short content identifier for path at rev ("" means
// working tree). "missing" means the file does not exist at that side.
func (r *Repository) Fingerprint(rev, path string) string {
	if rev == "" {
		if !r.Exists(path) {
			return "missing"
		}
		out, err := r.Out("hash-object", "--", path)
		if err != nil || out == "" {
			return ""
		}
		return out
	}
	out, err := r.Out("rev-parse", "--verify", rev+":"+path)
	if err != nil || out == "" {
		return "missing"
	}
	return out
}

// FileLines returns the lines of path at rev ("" means the working tree),
// without their trailing newline. A trailing "\r" on each line is stripped.
// ok is false when the file cannot be read at that side (missing, unreadable,
// or a directory).
func (r *Repository) FileLines(rev, path string) (lines []string, ok bool) {
	var raw string
	if rev == "" {
		b, err := os.ReadFile(filepath.Join(r.Dir, filepath.FromSlash(path)))
		if err != nil {
			return nil, false
		}
		raw = string(b)
	} else {
		out, err := r.RawOut("show", rev+":"+path)
		if err != nil {
			return nil, false
		}
		raw = out
	}
	if raw == "" {
		return nil, true
	}
	raw = strings.TrimSuffix(raw, "\n")
	lines = strings.Split(raw, "\n")
	for i := range lines {
		lines[i] = strings.TrimSuffix(lines[i], "\r")
	}
	return lines, true
}

// Fingerprints returns the content identifiers for paths at rev in batch: one
// process for a ref (ls-tree) or a fixed number for the working tree
// (hash-object --stdin-paths, plus a per-file call for paths that contain a
// newline, which --stdin-paths cannot encode). The result maps every
// requested path to the same value Fingerprint returns ("missing" when absent
// at that side, "" when unreadable). It is equivalent to calling Fingerprint
// once per path.
func (r *Repository) Fingerprints(rev string, paths []string) map[string]string {
	out := make(map[string]string, len(paths))
	if len(paths) == 0 {
		return out
	}
	if rev == "" {
		return r.worktreeFingerprints(paths)
	}
	return r.revFingerprints(rev, paths)
}

func (r *Repository) revFingerprints(rev string, paths []string) map[string]string {
	out := make(map[string]string, len(paths))
	// :(literal) keeps pathspec magic, globs and leading colons in real file
	// names from being interpreted by ls-tree.
	args := []string{"ls-tree", "-z", rev, "--"}
	for _, p := range paths {
		args = append(args, ":(literal)"+p)
	}
	raw, err := r.RawOut(args...)
	if err != nil {
		// A rev that does not resolve makes every path missing, matching the
		// single-file lookup.
		for _, p := range paths {
			out[p] = "missing"
		}
		return out
	}
	for _, rec := range strings.Split(raw, "\x00") {
		if rec == "" {
			continue
		}
		// "<mode> <type> <object>\t<path>"
		tab := strings.IndexByte(rec, '\t')
		if tab < 0 {
			continue
		}
		fields := strings.Fields(rec[:tab])
		if len(fields) < 3 {
			continue
		}
		out[rec[tab+1:]] = fields[2]
	}
	for _, p := range paths {
		if _, ok := out[p]; !ok {
			out[p] = "missing"
		}
	}
	return out
}

func (r *Repository) worktreeFingerprints(paths []string) map[string]string {
	out := make(map[string]string, len(paths))
	var batch []string
	for _, p := range paths {
		if !r.Exists(p) {
			out[p] = "missing"
			continue
		}
		if strings.ContainsAny(p, "\n\r") {
			// --stdin-paths is newline-delimited and cannot carry these; a
			// single-file call keeps them correct and is rare.
			out[p] = r.Fingerprint("", p)
			continue
		}
		batch = append(batch, p)
	}
	if len(batch) == 0 {
		return out
	}
	hashes, err := r.hashObjectPaths(batch)
	if err != nil {
		// Fall back to per-file calls only if the batch form fails; one
		// unreadable path should not fail the whole set, so filter to the
		// paths that still exist and hash those individually.
		for _, p := range batch {
			out[p] = r.Fingerprint("", p)
		}
		return out
	}
	for i, p := range batch {
		if i < len(hashes) && hashes[i] != "" {
			out[p] = hashes[i]
		} else {
			out[p] = ""
		}
	}
	return out
}

func (r *Repository) hashObjectPaths(paths []string) ([]string, error) {
	cmd := r.Cmd("hash-object", "--stdin-paths")
	cmd.Stdin = strings.NewReader(strings.Join(paths, "\n") + "\n")
	var stderr strings.Builder
	cmd.Stderr = &stderr
	raw, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("hash-object: %s", strings.TrimSpace(stderr.String()))
	}
	lines := strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
	if len(lines) != len(paths) {
		return nil, fmt.Errorf("hash-object returned %d lines for %d paths", len(lines), len(paths))
	}
	return lines, nil
}

// CommonDir returns the absolute path of the repository's shared git
// directory (the common dir): the main .git of a normal clone, shared by all
// linked worktrees created with `git worktree add`. It identifies one
// repository across its worktrees.
func (r *Repository) CommonDir() string {
	if out, err := r.Out("rev-parse", "--path-format=absolute", "--git-common-dir"); err == nil && out != "" {
		if filepath.IsAbs(out) {
			return out
		}
		if abs, err := filepath.Abs(filepath.Join(r.Dir, out)); err == nil {
			return abs
		}
	}
	if out, err := r.Out("rev-parse", "--git-common-dir"); err == nil && out != "" {
		if filepath.IsAbs(out) {
			return out
		}
		if abs, err := filepath.Abs(filepath.Join(r.Dir, out)); err == nil {
			return abs
		}
		return out
	}
	return filepath.Join(r.Dir, ".git")
}

// UserIdentity returns the name recorded as the author of human actions: the
// repository's effective git user.name, falling back to user.email and then
// to the USER environment variable. The git config is read from the
// repository's effective config (worktree, repository and global); callers in
// a repository get its configured identity, others get the global one.
func (r *Repository) UserIdentity() string {
	if name, err := r.Out("config", "user.name"); err == nil && strings.TrimSpace(name) != "" {
		return strings.TrimSpace(name)
	}
	if email, err := r.Out("config", "user.email"); err == nil && strings.TrimSpace(email) != "" {
		return strings.TrimSpace(email)
	}
	if u := strings.TrimSpace(os.Getenv("USER")); u != "" {
		return u
	}
	return "unknown"
}
