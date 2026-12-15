// Package diff holds the review domain model: changed files, tree building
// and noise filtering. It depends on nothing else in this module.
package diff

import (
	"path/filepath"
	"sort"
	"strings"
)

// Status is the change kind of one file relative to the comparison range.
type Status byte

const (
	Added    Status = 'A'
	Modified Status = 'M'
	Deleted  Status = 'D'
	Renamed  Status = 'R'
)

func (s Status) String() string { return string([]byte{byte(s)}) }

// FileEntry is one changed file.
type FileEntry struct {
	Path     string // repo-relative path of the new name
	OldPath  string // previous path when Status is Renamed
	Status   Status
	Added    int
	Deleted  int
	IsBinary bool
	IsNoisy  bool // generated / low-signal file
	Reviewed bool // viewed or marked during this review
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

// ---------- noisy files ----------

var noisySuffixes = []string{
	".sum", ".lock", "_test.go", ".pb.go", ".gen.go", ".min.js", ".min.css",
}

var noisyNames = map[string]bool{
	"go.sum": true, "package-lock.json": true, "yarn.lock": true,
	"pnpm-lock.yaml": true, "uv.lock": true, "Cargo.lock": true,
}

// IsNoisy reports whether a path is generated, a lock file or test-only.
func IsNoisy(path string) bool {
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

// BuildTree groups files by directory. Directory entries come before files
// and each level is sorted by name. File pointers refer into files, so the
// caller must not append to files after building the tree.
func BuildTree(files []FileEntry) []*TreeNode {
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
