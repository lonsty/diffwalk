package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// FileEntry one changed file
type FileEntry struct {
	Path      string // repo-relative path
	Added     int
	Deleted   int
	IsNew     bool
	IsDeleted bool
	IsBinary  bool
	IsNoisy   bool // generated / low-signal file
	Reviewed  bool // viewed during this run
}

// TreeNode one row of the file tree
type TreeNode struct {
	Name     string
	Path     string // repo-relative (directories too)
	IsDir    bool
	Expanded bool
	Children []*TreeNode
	File     *FileEntry // nil when IsDir

	// filled by annotate(); keeps View() free of tree walks
	Files    int
	Reviewed int
}

// Ref is one end of the comparison. Keeping the branch alongside the commit
// matters when the same commit is reachable from several branches: the picker
// should reopen on the branch the user actually chose, not the first one that
// happens to contain the hash.
type Ref struct {
	Branch string // branch the commit belongs to; "" means the working tree
	Commit string // full hash; "" means the branch tip
	Short  string // abbreviated hash for display, resolved once
}

// rev is the argument handed to git.
func (r Ref) rev() string {
	if r.Branch == "" {
		return ""
	}
	if r.Commit != "" {
		return r.Commit
	}
	return r.Branch
}

// Label is what a chip or list row shows: "branch@hash", or just the hash.
func (r Ref) Label() string {
	switch {
	case r.Branch == "" && r.Commit == "":
		return "working tree"
	case r.Commit == "":
		return r.Branch
	case r.Short != "":
		return r.Branch + "@" + r.Short
	}
	return r.Branch + "@" + r.Commit[:min(8, len(r.Commit))]
}

// resolved fills Short and the full Commit hash from git, once.
func (r *Ref) resolved() Ref {
	if r.Commit != "" {
		// store the full hash so it compares equal to listCommits entries
		if full, err := gitOut("rev-parse", "--verify", r.Commit+"^{commit}"); err == nil && full != "" {
			r.Commit = full
		}
	}
	if r.Short == "" && r.Commit != "" {
		if s, err := gitOut("rev-parse", "--short", r.Commit); err == nil {
			r.Short = s
		}
	}
	if r.Short == "" && r.Branch != "" && r.Commit == "" {
		if s, err := gitOut("rev-parse", "--short", r.Branch); err == nil {
			r.Short = s
		}
	}
	return *r
}

// ---------- git: changed files ----------

// listChanged returns the files changed against base
func listChanged(base, head string) ([]FileEntry, error) {
	args := []string{"diff", "--numstat", "--no-renames"}
	if base != "" {
		mb, err := mergeBase(base, head)
		if err != nil {
			return nil, err
		}
		args = append(args, mb)
	} else {
		args = append(args, "HEAD") // no base: working tree vs HEAD
	}

	untracked, _ := gitOut("ls-files", "--others", "--exclude-standard")

	out, err := gitOut(args...)
	if err != nil {
		return nil, err
	}

	// files that exist now but not at the base → status A
	addedSet := map[string]bool{}
	if base != "" {
		if mb, err := mergeBase(base, head); err == nil {
			if names, err := gitOut("diff", "--name-status", "--no-renames", mb, "--diff-filter=A"); err == nil {
				for _, l := range strings.Split(names, "\n") {
					if p := strings.SplitN(l, "\t", 2); len(p) == 2 {
						addedSet[p[1]] = true
					}
				}
			}
		}
	}

	entries := map[string]*FileEntry{}
	for _, line := range strings.Split(out, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) != 3 {
			continue
		}
		a, d, path := parts[0], parts[1], parts[2]
		e := &FileEntry{Path: path}
		if a == "-" || d == "-" { // binary numstat is "-\t-"
			e.IsBinary = true
		} else {
			e.Added, _ = strconv.Atoi(a)
			e.Deleted, _ = strconv.Atoi(d)
		}
		if !fileExists(path) {
			e.IsDeleted = true
		}
		if addedSet[path] {
			e.IsNew = true
		}
		entries[path] = e
	}

	for _, p := range strings.Split(untracked, "\n") {
		if strings.TrimSpace(p) == "" {
			continue
		}
		if _, ok := entries[p]; !ok {
			entries[p] = &FileEntry{Path: p, IsNew: true}
		}
	}

	list := make([]FileEntry, 0, len(entries))
	for _, e := range entries {
		e.IsNoisy = isNoisy(e.Path)
		list = append(list, *e)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Path < list[j].Path })
	return list, nil
}

// mergeBase resolves the fork point of two refs. `to` empty means HEAD.
// Without it, comparing against a branch that has moved would also show
// every commit that branch gained since the fork — not just our changes.
func mergeBase(from, to string) (string, error) {
	if to == "" {
		to = "HEAD"
	}
	if out, err := gitOut("merge-base", from, to); err == nil && out != "" {
		return out, nil
	}
	// no common ancestor (unrelated histories, or a raw commit that is an
	// ancestor of itself): fall back to the ref itself
	if out, err := gitOut("rev-parse", "--verify", from); err == nil && out != "" {
		return out, nil
	}
	return "", fmt.Errorf("unknown ref %q", from)
}

// autoBase picks a base when none was given
func autoBase() string {
	hasRemote := false
	if out, err := gitOut("remote"); err == nil && out != "" {
		hasRemote = true
	}
	if hasRemote {
		for _, c := range []string{"origin/main", "origin/master", "origin/HEAD"} {
			if _, err := gitOut("rev-parse", "--verify", c); err == nil {
				return c
			}
		}
		if up, err := gitOut("rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}"); err == nil && up != "" {
			return up
		}
	}
	for _, c := range []string{"main", "master"} {
		if _, err := gitOut("rev-parse", "--verify", c); err == nil {
			return c
		}
	}
	return ""
}

func gitTracked(path string) bool {
	_, err := gitOut("ls-files", "--error-unmatch", path)
	return err == nil
}

// repoRoot is resolved once at startup. Every git call runs inside it so
// that repo-relative paths in our output stay valid no matter which
// subdirectory diff-tui was launched from.
var (
	repoRoot string
	rootOnce sync.Once
)

func rootDir() string {
	rootOnce.Do(func() {
		out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
		if err != nil {
			return
		}
		repoRoot = strings.TrimRight(string(out), "\n")
	})
	return repoRoot
}

// gitCmd builds a git command that always runs from the repo root.
func gitCmd(args ...string) *exec.Cmd {
	cmd := exec.Command("git", args...)
	if r := rootDir(); r != "" {
		cmd.Dir = r
	}
	// Paths come back as UTF-8 instead of the é¡¹ octal escapes
	// git uses by default for non-ASCII names.
	cmd.Env = append(os.Environ(), "GIT_CONFIG_COUNT=1",
		"GIT_CONFIG_KEY_0=core.quotepath", "GIT_CONFIG_VALUE_0=false")
	return cmd
}

func gitOut(args ...string) (string, error) {
	out, err := gitCmd(args...).Output()
	return strings.TrimRight(string(out), "\n"), err
}

// ---------- git: baseline candidates ----------

// branchEntry one selectable branch
type branchEntry struct {
	Name    string
	Short   string // tip commit, abbreviated
	When    string
	Current bool
	Local   bool
}

// listBranches returns local and remote branches, newest first.
// Local branches come first so `master` beats `origin/master`.
func listBranches() []branchEntry {
	var locals, remotes []branchEntry

	collect := func(scope string) []branchEntry {
		out, err := gitOut("for-each-ref", "--sort=-committerdate",
			"--format=%(refname:short)\t%(objectname:short)\t%(committerdate:relative)\t%(HEAD)", scope)
		if err != nil {
			return nil
		}
		var res []branchEntry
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
			res = append(res, branchEntry{
				Name: name, Short: f[1], When: f[2], Current: f[3] == "*",
				Local: scope == "refs/heads",
			})
		}
		return res
	}

	locals = collect("refs/heads")
	remotes = collect("refs/remotes")

	// Keep remotes even when a local branch has the same short name: picking
	// origin/master and picking master are different intentions, and hiding
	// one made the list look incomplete.
	var out []branchEntry
	out = append(out, locals...)
	out = append(out, remotes...)
	return out
}

// listCommits returns the newest commits reachable from ref
// commitEntry is one row of the commit column.
type commitEntry struct {
	Short   string
	Hash    string
	When    string
	Author  string
	Subject string
}

func listCommits(ref string, n int) []commitEntry {
	out, err := gitOut("log", "-n", strconv.Itoa(n), "--format=%h\t%H\t%cr\t%an\t%s", ref, "--")
	if err != nil {
		return nil
	}
	var res []commitEntry
	for _, line := range strings.Split(out, "\n") {
		f := strings.SplitN(line, "\t", 5)
		if len(f) < 5 {
			continue
		}
		res = append(res, commitEntry{
			Short: f[0], Hash: f[1], When: f[2], Author: f[3], Subject: f[4],
		})
	}
	return res
}

// headLabel returns what the working-tree target should be called:
// the branch checked out plus its abbreviated commit.
func headLabel() string {
	name, err := gitOut("rev-parse", "--abbrev-ref", "HEAD")
	if err != nil || name == "" {
		return "working tree"
	}
	if name == "HEAD" { // detached
		if short, err := gitOut("rev-parse", "--short", "HEAD"); err == nil && short != "" {
			return "detached @" + short
		}
		return "detached HEAD"
	}
	short, _ := gitOut("rev-parse", "--short", "HEAD")
	if short != "" {
		return name + "@" + short
	}
	return name
}

// remotes is cached at startup; the picker uses it to tell a remote prefix
// from a branch name that happens to contain a slash.
var remotes []string

func loadRemotes() {
	out, err := gitOut("remote")
	if err != nil {
		return
	}
	remotes = nil
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			remotes = append(remotes, l)
		}
	}
}

// projectName is the repository directory name, used as the tree root label.
func projectName() string {
	r := rootDir()
	if r == "" {
		return "diff-tui"
	}
	return filepath.Base(r)
}

// headBranchName is the checked-out branch, or "" when detached.
func headBranchName() string {
	n, err := gitOut("rev-parse", "--abbrev-ref", "HEAD")
	if err != nil || n == "HEAD" {
		return ""
	}
	return n
}

// headShort is the abbreviated hash of HEAD, or "" when unavailable.
func headShort() string {
	if s, err := gitOut("rev-parse", "--short", "HEAD"); err == nil {
		return s
	}
	return ""
}

// refDisplay is the header label for one end of the comparison. Hashing a
// full hash down to a prefix of our own choosing would disagree with git's
// abbreviation, so short hashes are resolved by git itself.
func refDisplay(ref string) string {
	if ref == "" {
		return headLabel()
	}
	short, err := gitOut("rev-parse", "--short", ref)
	if err != nil || short == "" {
		return ref
	}
	if isHexHash(ref) {
		return short
	}
	// Both ends show "name@hash" so the two sides are directly comparable.
	return ref + "@" + short
}

func isHexHash(s string) bool {
	if len(s) < 7 || len(s) > 40 {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

// ---------- noisy files ----------

var noisySuffixes = []string{
	".sum", ".lock", "_test.go", ".pb.go", ".gen.go", ".min.js", ".min.css",
}

var noisyNames = map[string]bool{
	"go.sum": true, "package-lock.json": true, "yarn.lock": true,
	"pnpm-lock.yaml": true, "uv.lock": true, "Cargo.lock": true,
}

func isNoisy(path string) bool {
	name := filepath.Base(path)
	if noisyNames[name] {
		return true
	}
	for _, s := range noisySuffixes {
		if strings.HasSuffix(name, s) {
			return true
		}
	}
	return false
}

// ---------- tree ----------

func buildTree(files []FileEntry) []*TreeNode {
	root := &TreeNode{IsDir: true, Expanded: true}

	for i := range files {
		f := files[i]
		parts := strings.Split(f.Path, "/")
		cur := root
		for idx, part := range parts {
			if idx == len(parts)-1 {
				cur.Children = append(cur.Children, &TreeNode{
					Name: part, Path: f.Path, File: &files[i],
				})
				continue
			}
			dirPath := strings.Join(parts[:idx+1], "/")
			var next *TreeNode
			for _, c := range cur.Children {
				if c.IsDir && c.Path == dirPath {
					next = c
					break
				}
			}
			if next == nil {
				next = &TreeNode{Name: part, Path: dirPath, IsDir: true, Expanded: true}
				cur.Children = append(cur.Children, next)
			}
			cur = next
		}
	}

	sortTree(root)
	return root.Children
}

func sortTree(n *TreeNode) {
	sort.SliceStable(n.Children, func(i, j int) bool {
		a, b := n.Children[i], n.Children[j]
		if a.IsDir != b.IsDir {
			return a.IsDir // directories first
		}
		return a.Name < b.Name
	})
	for _, c := range n.Children {
		if c.IsDir {
			sortTree(c)
		}
	}
}

// annotate fills Files/Reviewed for every directory in one post-order pass,
// so View() never has to walk the tree
func annotate(ns []*TreeNode) (files, reviewed int) {
	for _, n := range ns {
		if !n.IsDir {
			files++
			if n.File != nil && n.File.Reviewed {
				reviewed++
			}
			continue
		}
		f, s := annotate(n.Children)
		n.Files, n.Reviewed = f, s
		files += f
		reviewed += s
	}
	return
}

// row one visible line plus the context needed to draw its tree lines
type row struct {
	node  *TreeNode
	depth int
	last  bool   // last among siblings
	more  []bool // per ancestor level: does it have later siblings
}

// visibleRows flattens the expanded tree
func visibleRows(nodes []*TreeNode, depth int, more []bool, out *[]row) {
	for i, n := range nodes {
		last := i == len(nodes)-1
		*out = append(*out, row{node: n, depth: depth, last: last, more: more})
		if n.IsDir && n.Expanded {
			next := make([]bool, len(more)+1)
			copy(next, more)
			next[len(more)] = !last
			visibleRows(n.Children, depth+1, next, out)
		}
	}
}

// ---------- git: diff ----------

// fileDiff returns the diff of one file between two refs.
// full=true expands the context to the whole file (IDE-style "show file").
func fileDiff(from, to, path string, full bool) (string, error) {
	ctx := []string{"--unified=3"}
	if full {
		// larger than any real file; git clamps to the file length
		ctx = []string{"--unified=1000000"}
	}
	args := []string{"diff", "--no-color"}
	args = append(args, ctx...)
	if from != "" {
		mb, err := mergeBase(from, to)
		if err != nil {
			return "", err
		}
		args = append(args, mb)
	} else {
		args = append(args, "HEAD")
	}
	args = append(args, "--", path)

	// untracked file: compare against /dev/null
	if !gitTracked(path) && fileExists(path) {
		a := []string{"diff", "--no-color", "--no-index"}
		a = append(a, ctx...)
		a = append(a, "/dev/null", path)
		out, _ := gitCmd(a...).Output()
		return string(out), nil
	}

	out, err := gitCmd(args...).Output()
	return string(out), err
}

// fileExists reports whether a repo-relative path exists. It must be joined
// with the repo root: from a subdirectory, checking the bare relative path
// looks at the wrong file, and every deleted file then appears to still exist.
func fileExists(p string) bool {
	full := p
	if r := rootDir(); r != "" {
		full = filepath.Join(r, p)
	}
	_, err := os.Stat(full)
	return err == nil
}
