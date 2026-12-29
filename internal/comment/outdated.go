package comment

import (
	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
)

// AnchorBlobs holds, for each path in the change set, the blob hash of the
// head-side file and the baseline-side file at load time. Head is the
// head ref's tree (or the working tree when head is empty); Base is the
// resolved baseline commit: base's commit for two-dot, the merge-base for
// three-dot.
type AnchorBlobs struct {
	Head map[string]string // path -> head-side blob hash ("missing" when absent)
	Base map[string]string // path -> baseline-side blob hash ("missing" when absent)
}

// BlobFor returns the blob hash an anchored comment must match: the head
// side for new-side comments, the baseline side for old-side comments.
func (b AnchorBlobs) BlobFor(c Comment, path, oldPath string) string {
	if c.New > 0 {
		if b.Head == nil {
			return ""
		}
		return b.Head[path]
	}
	if b.Base == nil {
		return ""
	}
	if oldPath == "" {
		oldPath = path
	}
	return b.Base[oldPath]
}

// ComputeOutdated derives the outdated state of every comment from the
// current baseline and head file contents. baseRev is the resolved baseline
// commit (base's commit for two-dot, the merge-base for three-dot); head
// may be the working tree (empty Rev). blobs carries both sides' blob hashes
// for the files in the change set. A comment is outdated when its file is no
// longer in the change set, when its anchored side's blob hash is missing or
// differs from the recorded blob, when its anchored line no longer exists, or
// when that line's current full text differs from the saved quote. It never
// re-locates comments: a changed line is outdated and the user reattaches it.
// The result maps path -> comment id -> true and only contains outdated
// entries.
func ComputeOutdated(repo *git.Repository, baseRev string, head git.Ref, files []diff.FileEntry, blobs AnchorBlobs, comments map[string]map[string]Comment) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	if repo == nil || len(comments) == 0 {
		return out
	}
	inRange := make(map[string]bool, len(files))
	for i := range files {
		inRange[files[i].Path] = true
	}
	// Cache file lines per side+path so each file is read once.
	type sidePath struct {
		rev  string
		path string
	}
	cache := map[sidePath][]string{}
	missing := map[sidePath]bool{}
	readLines := func(rev, path string) ([]string, bool) {
		k := sidePath{rev, path}
		if lines, ok := cache[k]; ok {
			return lines, true
		}
		if missing[k] {
			return nil, false
		}
		lines, ok := repo.FileLines(rev, path)
		if !ok {
			missing[k] = true
			return nil, false
		}
		cache[k] = lines
		return lines, true
	}
	// A renamed file's old-side (deletion) comments live under OldPath; other
	// files use their own path on both sides.
	oldPathOf := make(map[string]string, len(files))
	for i := range files {
		old := files[i].OldPath
		if old == "" {
			old = files[i].Path
		}
		oldPathOf[files[i].Path] = old
	}
	// Prefetch every side file whose line text is needed for quote
	// verification in one batch per rev, instead of spawning one git process
	// per anchored file.
	need := map[string][]string{}
	seen := map[sidePath]bool{}
	for path, byFile := range comments {
		if !inRange[path] {
			continue
		}
		oldPath := oldPathOf[path]
		if oldPath == "" {
			oldPath = path
		}
		for _, c := range byFile {
			rev := head.Rev()
			line, readAt := c.New, path
			if c.New <= 0 {
				rev = baseRev
				line, readAt = c.Old, oldPath
			}
			if line <= 0 {
				continue
			}
			curBlob := blobs.BlobFor(c, path, oldPath)
			if c.Blob == "" || curBlob == "" || c.Blob != curBlob {
				continue
			}
			k := sidePath{rev, readAt}
			if seen[k] {
				continue
			}
			seen[k] = true
			need[rev] = append(need[rev], readAt)
		}
	}
	for rev, paths := range need {
		got := repo.FileLinesBatch(rev, paths)
		for _, p := range paths {
			k := sidePath{rev, p}
			if lines, ok := got[p]; ok {
				cache[k] = lines
			} else {
				missing[k] = true
			}
		}
	}
	for path, byFile := range comments {
		marked := map[string]bool{}
		oldPath := oldPathOf[path]
		if oldPath == "" {
			oldPath = path
		}
		for id, c := range byFile {
			if !inRange[path] {
				marked[id] = true
				continue
			}
			rev := head.Rev()
			line, readAt := c.New, path
			if c.New <= 0 {
				rev = baseRev
				line, readAt = c.Old, oldPath
			}
			if line <= 0 {
				marked[id] = true
				continue
			}
			curBlob := blobs.BlobFor(c, path, oldPath)
			if c.Blob == "" || curBlob == "" || c.Blob != curBlob {
				marked[id] = true
				continue
			}
			lines, ok := readLines(rev, readAt)
			if !ok || line > len(lines) {
				marked[id] = true
				continue
			}
			if NormalizeQuote(lines[line-1]) != NormalizeQuote(c.Quote) {
				marked[id] = true
			}
		}
		if len(marked) > 0 {
			out[path] = marked
		}
	}
	return out
}

// NewlyOutdated counts comments that moved from active to unresolved outdated
// between two derived-state snapshots.
func NewlyOutdated(prev, next map[string]map[string]bool, comments map[string]map[string]Comment) int {
	n := 0
	for path, byID := range next {
		for id := range byID {
			if prev[path][id] {
				continue
			}
			if c, ok := comments[path][id]; ok && c.Resolved {
				continue
			}
			n++
		}
	}
	return n
}
