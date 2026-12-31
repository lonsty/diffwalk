// Package diff holds the review domain model: changed files, tree building
// and low-attention ignore rules. It depends on nothing else in this module.
package diff

import (
	"sort"
	"strings"
)

// Status is the change kind of one file relative to the comparison range.
type Status byte

const (
	Added     Status = 'A'
	Modified  Status = 'M'
	Deleted   Status = 'D'
	Renamed   Status = 'R'
	Untracked Status = '?'
)

func (s Status) String() string { return string([]byte{byte(s)}) }

// FileEntry is one changed file.
type FileEntry struct {
	Path         string // repo-relative path of the new name
	OldPath      string // previous path when Status is Renamed
	Status       Status
	Added        int
	Deleted      int
	IsBinary     bool
	LowAttention bool // low-attention file (lock, generated, test, ...)
	Reviewed     bool // viewed or marked during this review
}

// TreeNode is one row of the file tree.
type TreeNode struct {
	Name     string
	Path     string // repo-relative (directories too)
	IsDir    bool
	Expanded bool
	Children []*TreeNode
	File     *FileEntry // nil when IsDir

	// Filled by Annotate; keeps View() free of tree walks.
	Files    int
	Reviewed int
}

// Row is one visible line plus the context needed to draw its tree lines.
type Row struct {
	Node  *TreeNode
	Depth int
	Last  bool   // last among siblings
	More  []bool // per ancestor level: does it have later siblings
}

// ---------- tree ----------

// BuildTree groups files by directory. Directory entries come before files
// and each level is sorted by name. File pointers refer into files, so the
// caller must not append to files after building the tree.
func BuildTree(files []FileEntry) []*TreeNode {
	root := &TreeNode{IsDir: true, Expanded: true}

	for i := range files {
		f := files[i]
		cur := root
		rest := f.Path
		for {
			slash := strings.IndexByte(rest, '/')
			if slash < 0 {
				cur.Children = append(cur.Children, &TreeNode{
					Name: rest, Path: f.Path, File: &files[i],
				})
				break
			}
			// name and dirPath are slices of f.Path, so building the tree never
			// allocates per-segment strings or joined directory paths.
			name := rest[:slash]
			dirPath := f.Path[:len(f.Path)-len(rest)+slash]
			var next *TreeNode
			for _, c := range cur.Children {
				if c.IsDir && c.Path == dirPath {
					next = c
					break
				}
			}
			if next == nil {
				next = &TreeNode{Name: name, Path: dirPath, IsDir: true, Expanded: true}
				cur.Children = append(cur.Children, next)
			}
			cur = next
			rest = rest[slash+1:]
		}
	}

	sortTree(root)
	return root.Children
}

// SortOrder selects the sibling order inside each directory of a file tree.
type SortOrder int

const (
	// SortName is the default: directories first, then names ascending.
	SortName SortOrder = iota
	// SortChanges orders files by Added+Deleted descending, ties by name.
	SortChanges
	// SortStatus orders files by status (Added, Modified, Deleted, Renamed,
	// Untracked), ties by name.
	SortStatus
	// SortLow puts low-attention files first, ties by name.
	SortLow
	// SortReviewed puts reviewed files first, ties by name.
	SortReviewed
	// SortUnreviewed puts unreviewed files first, ties by name.
	SortUnreviewed
)

// NextSort cycles name -> changes -> status -> low -> reviewed -> unreviewed
// -> name.
func (o SortOrder) NextSort() SortOrder {
	switch o {
	case SortName:
		return SortChanges
	case SortChanges:
		return SortStatus
	case SortStatus:
		return SortLow
	case SortLow:
		return SortReviewed
	case SortReviewed:
		return SortUnreviewed
	}
	return SortName
}

// PrevSort cycles the other way (name -> unreviewed -> reviewed -> low ->
// status -> changes -> name).
func (o SortOrder) PrevSort() SortOrder {
	switch o {
	case SortName:
		return SortUnreviewed
	case SortUnreviewed:
		return SortReviewed
	case SortReviewed:
		return SortLow
	case SortLow:
		return SortStatus
	case SortStatus:
		return SortChanges
	}
	return SortName
}

// Label is the short name shown in the tree footer hint.
func (o SortOrder) Label() string {
	switch o {
	case SortChanges:
		return "changes"
	case SortStatus:
		return "status"
	case SortLow:
		return "low"
	case SortReviewed:
		return "reviewed"
	case SortUnreviewed:
		return "unreviewed"
	}
	return "name"
}

// statusRank orders statuses for SortStatus: Added, Modified, Deleted,
// Renamed, Untracked; unknown statuses last. A zero status displays as
// Modified in the UI (statusOf), so it sorts with Modified.
func statusRank(s Status) int {
	switch s {
	case Added:
		return 0
	case Modified, 0:
		return 1
	case Deleted:
		return 2
	case Renamed:
		return 3
	case Untracked:
		return 4
	}
	return 9
}

// SortTree orders the tree levels for order without mutating the input
// slices or nodes. Directories always stay before files; directory siblings
// keep name order, while files are ordered by order's comparator (ties by
// name). SortName returns nodes unchanged.
func SortTree(nodes []*TreeNode, order SortOrder) []*TreeNode {
	if order == SortName || len(nodes) == 0 {
		return nodes
	}
	out := make([]*TreeNode, 0, len(nodes))
	var dirs, files []*TreeNode
	for _, n := range nodes {
		if n.IsDir {
			dirs = append(dirs, n)
		} else {
			files = append(files, n)
		}
	}
	out = append(out, dirs...)
	sort.SliceStable(files, func(i, j int) bool {
		a, b := files[i], files[j]
		switch order {
		case SortChanges:
			ca, cb := changeTotal(a), changeTotal(b)
			if ca != cb {
				return ca > cb
			}
		case SortStatus:
			sa, sb := 9, 9
			if a.File != nil {
				sa = statusRank(a.File.Status)
			}
			if b.File != nil {
				sb = statusRank(b.File.Status)
			}
			if sa != sb {
				return sa < sb
			}
		case SortLow:
			la, lb := fileFlag(a, lowAttention), fileFlag(b, lowAttention)
			if la != lb {
				return la > lb
			}
		case SortReviewed:
			ra, rb := fileFlag(a, reviewed), fileFlag(b, reviewed)
			if ra != rb {
				return ra > rb
			}
		case SortUnreviewed:
			ra, rb := fileFlag(a, reviewed), fileFlag(b, reviewed)
			if ra != rb {
				return ra < rb
			}
		}
		return a.Name < b.Name
	})
	out = append(out, files...)
	return out
}

func changeTotal(n *TreeNode) int {
	if n.File == nil {
		return 0
	}
	return n.File.Added + n.File.Deleted
}

func lowAttention(f *FileEntry) bool { return f.LowAttention }
func reviewed(f *FileEntry) bool     { return f.Reviewed }

// fileFlag returns 0/1 for a boolean file predicate (0 for directories).
func fileFlag(n *TreeNode, pred func(*FileEntry) bool) int {
	if n.File == nil || !pred(n.File) {
		return 0
	}
	return 1
}

// SortTreeRecursive applies SortTree to every level of a tree built by
// BuildTree. Directory nodes are copied before their Children slice is
// replaced, so the input tree and its shared nodes are never mutated.
func SortTreeRecursive(nodes []*TreeNode, order SortOrder) []*TreeNode {
	if order == SortName {
		return nodes
	}
	out := SortTree(nodes, order)
	for i, n := range out {
		if n.IsDir && len(n.Children) > 0 {
			cp := *n
			cp.Children = SortTreeRecursive(n.Children, order)
			out[i] = &cp
		}
	}
	return out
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

// PruneTree filters a tree built by BuildTree, keeping only file nodes for
// which keep returns true. File nodes are returned as-is (shared with the
// base tree); directory nodes are copied only when they keep at least one
// descendant, preserving the base order. The result equals BuildTree over the
// kept files (same names, paths, order, directory nodes), without re-sorting
// or reallocating file nodes.
func PruneTree(base []*TreeNode, keep func(*FileEntry) bool) []*TreeNode {
	var out []*TreeNode
	for _, n := range base {
		if !n.IsDir {
			// BuildTree only makes file nodes with a non-nil File; a synthetic
			// nil-File node cannot come from BuildTree and is dropped.
			if n.File != nil && keep(n.File) {
				out = append(out, n)
			}
			continue
		}
		children := PruneTree(n.Children, keep)
		if len(children) == 0 {
			continue
		}
		dir := &TreeNode{Name: n.Name, Path: n.Path, IsDir: true, Expanded: n.Expanded, Children: children}
		out = append(out, dir)
	}
	return out
}

// Annotate fills Files/Reviewed for every directory in one post-order pass,
// so View() never has to walk the tree.
func Annotate(ns []*TreeNode) (files, reviewed int) {
	for _, n := range ns {
		if !n.IsDir {
			files++
			if n.File != nil && n.File.Reviewed {
				reviewed++
			}
			continue
		}
		f, s := Annotate(n.Children)
		n.Files, n.Reviewed = f, s
		files += f
		reviewed += s
	}
	return
}

// VisibleRows flattens the expanded tree.
func VisibleRows(nodes []*TreeNode, depth int, more []bool, out *[]Row) {
	for i, n := range nodes {
		last := i == len(nodes)-1
		*out = append(*out, Row{Node: n, Depth: depth, Last: last, More: more})
		if n.IsDir && n.Expanded {
			next := make([]bool, len(more)+1)
			copy(next, more)
			next[len(more)] = !last
			VisibleRows(n.Children, depth+1, next, out)
		}
	}
}
