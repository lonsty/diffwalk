package git

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// RepoInfo is one repository found by DiscoverRepos.
type RepoInfo struct {
	Path string // absolute path
	Rel  string // path relative to the scan root, slash-separated
	Name string // base name
}

// skipDirs are never descended into while discovering repositories: hidden
// directories and common dependency/build trees.
var skipDirs = map[string]bool{
	"node_modules": true,
	"vendor":       true,
	"target":       true,
	"dist":         true,
	"build":        true,
}

// maxRepoDepth is the deepest directory that may hold a repository relative
// to the scan root: group/subgroup/repo is three segments.
const maxRepoDepth = 3

func hasGit(dir string) bool {
	_, err := os.Lstat(filepath.Join(dir, ".git"))
	return err == nil
}

// DiscoverRepos walks root looking for git repositories up to
// group/subgroup/repo (three path segments). Once a directory contains .git it
// is recorded and not descended into, so nested repositories are not listed
// separately. Hidden and common dependency directories are skipped, and
// unreadable directories are ignored rather than aborting the scan.
func DiscoverRepos(root string) []RepoInfo {
	repos, _ := DiscoverReposErr(root)
	return repos
}

// DiscoverReposErr is DiscoverRepos with an error when the scan root itself
// cannot be read. Unreadable subdirectories are still skipped silently.
func DiscoverReposErr(root string) ([]RepoInfo, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if _, err := os.ReadDir(root); err != nil {
		return nil, err
	}
	var out []RepoInfo
	var walk func(dir string, depth int)
	walk = func(dir string, depth int) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			name := e.Name()
			if strings.HasPrefix(name, ".") || skipDirs[name] {
				continue
			}
			full := filepath.Join(dir, name)
			if hasGit(full) {
				rel, err := filepath.Rel(root, full)
				if err != nil {
					rel = name
				}
				out = append(out, RepoInfo{
					Path: full,
					Rel:  filepath.ToSlash(rel),
					Name: name,
				})
				continue
			}
			if depth+1 < maxRepoDepth {
				walk(full, depth+1)
			}
		}
	}
	walk(root, 0)
	sort.Slice(out, func(i, j int) bool { return out[i].Rel < out[j].Rel })
	return out, nil
}

// RepoStatus is the summary shown next to a repository in the repo picker,
// styled after shell prompts like p10k/starship.
type RepoStatus struct {
	Branch        string
	Detached      bool
	DetachedShort string
	Empty         bool // repository has no commits yet
	Staged        int  // changes staged in the index
	Modified      int  // unstaged worktree changes (including conflicts)
	Untracked     int  // untracked files
	Ahead         int  // commits ahead of upstream
	Behind        int  // commits behind upstream
	Err           bool // git status could not be read
}

// Clean reports whether the working tree has no staged, unstaged or
// untracked changes.
func (s RepoStatus) Clean() bool {
	return s.Staged == 0 && s.Modified == 0 && s.Untracked == 0
}

// StatusSummary reads the repository state at dir using
// `git status --porcelain=v2 --branch -z`. Missing upstreams and empty
// repositories are reported in the summary rather than as errors.
func StatusSummary(dir string) RepoStatus {
	r := &Repository{Dir: dir}
	out, err := r.RawOut("status", "--porcelain=v2", "--branch", "-z")
	if err != nil {
		return RepoStatus{Err: true}
	}
	return parseStatusV2(out)
}

func parseStatusV2(out string) RepoStatus {
	var st RepoStatus
	toks := strings.Split(out, "\x00")
	for i := 0; i < len(toks); i++ {
		tok := toks[i]
		switch {
		case strings.HasPrefix(tok, "# branch.oid "):
			oid := strings.TrimPrefix(tok, "# branch.oid ")
			if oid == "(initial)" {
				st.Empty = true
			} else if len(oid) >= 7 {
				st.DetachedShort = oid[:7]
			}
		case strings.HasPrefix(tok, "# branch.head "):
			head := strings.TrimPrefix(tok, "# branch.head ")
			if head == "(detached)" {
				st.Detached = true
			} else {
				st.Branch = head
			}
		case strings.HasPrefix(tok, "# branch.ab "):
			fields := strings.Fields(strings.TrimPrefix(tok, "# branch.ab "))
			for _, f := range fields {
				if len(f) < 2 {
					continue
				}
				n, err := strconv.Atoi(f[1:])
				if err != nil {
					continue
				}
				switch f[0] {
				case '+':
					st.Ahead = n
				case '-':
					st.Behind = n
				}
			}
		case strings.HasPrefix(tok, "1 "):
			xy := statusXY(tok)
			if len(xy) == 2 {
				if xy[0] != '.' {
					st.Staged++
				}
				if xy[1] != '.' {
					st.Modified++
				}
			}
		case strings.HasPrefix(tok, "2 "):
			xy := statusXY(tok)
			if len(xy) == 2 {
				if xy[0] != '.' {
					st.Staged++
				}
				if xy[1] != '.' {
					st.Modified++
				}
			}
			// With -z a rename record is followed by the original path as a
			// separate NUL-terminated token.
			i++
		case strings.HasPrefix(tok, "? "):
			st.Untracked++
		case strings.HasPrefix(tok, "u "):
			st.Modified++ // unmerged conflict counts as modified
		}
	}
	return st
}

// statusXY extracts the two-character XY field from an entry or rename
// record ("1 XY ..." / "2 XY ...").
func statusXY(tok string) string {
	parts := strings.SplitN(tok, " ", 3)
	if len(parts) < 2 {
		return ""
	}
	return parts[1]
}
