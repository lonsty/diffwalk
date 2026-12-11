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

const (
	ansiReset = "\033[0m"
	ansiDim   = "\033[2m"
	ansiBold  = "\033[1m"
)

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

	out, err := gitOut(args...)
	if err != nil {
		return nil, err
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
		added, _ := strconv.Atoi(a)
		deleted, _ := strconv.Atoi(d)
		entries[path] = &FileEntry{Path: path, Added: added, Deleted: deleted}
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
		if !gitTracked(e.Path) {
			e.IsDeleted = false
		}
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

// visibleRows 把树展开成当前可见的行
func visibleRows(nodes []*TreeNode, depth int, out *[]row) {
	for _, n := range nodes {
		*out = append(*out, row{node: n, depth: depth})
		if n.IsDir && n.Expanded {
			visibleRows(n.Children, depth+1, out)
		}
	}
}

type row struct {
	node  *TreeNode
	depth int
}

// ---------- 渲染 ----------

func renderRow(r row, selected bool, width int) string {
	indent := strings.Repeat("  ", r.depth)
	var line string

	if r.node.IsDir {
		arrow := "▸"
		if r.node.Expanded {
			arrow = "▾"
		}
		line = fmt.Sprintf("%s%s %s%s/%s", indent, arrow, ansiBold, r.node.Name, ansiReset)
	} else {
		f := r.node.File
		mark := " "
		if f.Seen {
			mark = "✓"
		}
		name := r.node.Name
		stat := ""
		if f.IsNew {
			stat = "new"
		} else {
			if f.Added > 0 {
				stat += "+" + strconv.Itoa(f.Added)
			}
			if f.Deleted > 0 {
				stat += " -" + strconv.Itoa(f.Deleted)
			}
		}
		if f.IsNoisy {
			line = fmt.Sprintf("%s%s %s%s  %s%s", indent, mark, ansiDim, name, stat, ansiReset)
		} else {
			line = fmt.Sprintf("%s%s %s  %s", indent, mark, name, stat)
		}
	}

	pad := width - visibleLen(line)
	if pad < 0 {
		pad = 0
	}
	if selected {
		return "\033[7m" + line + strings.Repeat(" ", pad) + ansiReset
	}
	return line + strings.Repeat(" ", pad)
}

// visibleLen 去掉 ANSI 后的显示宽度（中文按 2 计）
func visibleLen(s string) int {
	n := 0
	inEsc := false
	for _, r := range s {
		if r == '\033' {
			inEsc = true
			continue
		}
		if inEsc {
			if r == 'm' {
				inEsc = false
			}
			continue
		}
		if r > 127 {
			n += 2
		} else {
			n++
		}
	}
	return n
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
