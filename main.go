package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// FileEntry 一个改动文件
type FileEntry struct {
	Path      string // 仓库相对路径
	Added     int
	Deleted   int
	IsNew     bool
	IsDeleted bool
	IsBinary  bool
	IsNoisy   bool // 自动生成/无关紧要的文件
	Seen      bool // 本次会话已看过
}

// TreeNode 目录树节点
type TreeNode struct {
	Name     string
	Path     string // 仓库相对路径（目录也是）
	IsDir    bool
	Expanded bool
	Children []*TreeNode
	File     *FileEntry // IsDir 时为空
}

// ---------- 读取 git 改动 ----------

// listChanged 返回相对基线的改动文件清单
func listChanged(base string) ([]FileEntry, error) {
	args := []string{"diff", "--numstat", "--no-renames"}
	if base != "" {
		mb, err := mergeBase(base)
		if err != nil {
			return nil, err
		}
		args = append(args, mb)
	} else {
		// 无基线：相对 HEAD 的工作区
		args = append(args, "HEAD")
	}

	// 未跟踪文件也要算进去
	untracked, _ := gitOut("ls-files", "--others", "--exclude-standard")
	// 相对基线新增的文件（已提交但基线里没有）
	addedSet := map[string]bool{}

	out, err := gitOut(args...)
	if err != nil {
		return nil, err
	}

	if base != "" {
		if mb, err := mergeBase(base); err == nil {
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
		// 二进制文件的 numstat 是 "-\t-"
		if a == "-" || d == "-" {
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

// mergeBase 解析基线的分叉点
func mergeBase(base string) (string, error) {
	if out, err := gitOut("merge-base", base, "HEAD"); err == nil && out != "" {
		return out, nil
	}
	if out, err := gitOut("rev-parse", "--verify", base); err == nil && out != "" {
		return out, nil
	}
	return "", fmt.Errorf("找不到基线 %q", base)
}

// autoBase 没指定基线时自动选一个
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

func gitOut(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	out, err := cmd.Output()
	return strings.TrimRight(string(out), "\n"), err
}

// ---------- 噪音文件判定 ----------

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

// ---------- 构建树 ----------

func buildTree(files []FileEntry) []*TreeNode {
	root := &TreeNode{IsDir: true, Expanded: true}

	for i := range files {
		f := files[i]
		parts := strings.Split(f.Path, "/")
		cur := root
		for idx, part := range parts {
			isLast := idx == len(parts)-1
			if isLast {
				cur.Children = append(cur.Children, &TreeNode{
					Name: part, Path: f.Path, IsDir: false, File: &files[i],
				})
				continue
			}
			var next *TreeNode
			dirPath := strings.Join(parts[:idx+1], "/")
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
			return a.IsDir // 目录在前
		}
		return a.Name < b.Name
	})
	for _, c := range n.Children {
		if c.IsDir {
			sortTree(c)
		}
	}
}

// row 一行可见内容，带着画树线需要的上下文
type row struct {
	node  *TreeNode
	depth int
	last  bool   // 是同层最后一个
	more  []bool // 各祖先是否还有后续兄弟；len == depth
}

// visibleRows 把树展开成当前可见的行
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

// ---------- git 操作 ----------

// fileDiff 取单个文件的 diff
func fileDiff(base, path string) (string, error) {
	args := []string{"diff", "--no-color"}
	if base != "" {
		mb, err := mergeBase(base)
		if err != nil {
			return "", err
		}
		args = append(args, mb)
	} else {
		args = append(args, "HEAD")
	}
	args = append(args, "--", path)

	// 未跟踪文件：用 --no-index 对比 /dev/null
	if !gitTracked(path) && fileExists(path) {
		cmd := exec.Command("git", "diff", "--no-color", "--no-index", "/dev/null", path)
		out, _ := cmd.Output()
		return string(out), nil
	}

	cmd := exec.Command("git", args...)
	out, err := cmd.Output()
	return string(out), err
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
