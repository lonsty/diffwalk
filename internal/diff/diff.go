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
