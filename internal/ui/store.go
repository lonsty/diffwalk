package ui

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
)

// ReviewStore persists review marks and comments under .git/diffwalk/state.json.
// Entries are keyed by review identity: branch-pair comparisons form an MR
// keyed by (compare mode, base branch, feature branch); other comparisons use
// a range key built from resolved commits. Write failures are ignored: marks
// remain correct for the current session, and a read-only git directory must
// not stop the program.
type ReviewStore struct {
	path          string
	data          map[string]map[string]string                     // entryKey -> path -> fingerprint
	comments      map[string]map[string]map[string]comment.Comment // entryKey -> path -> comment id -> comment
	meta          map[string]entryMeta                             // entryKey -> entry metadata
	nextCommentID int                                              // next repository-wide c<N> id
}

// entryMeta holds per-entry metadata persisted alongside marks and comments.
type entryMeta struct {
	BaseCommit string `json:"baseCommit,omitempty"` // resolved comparison baseline at the last load
}

type storeFile struct {
	Ranges        map[string]map[string]string                     `json:"ranges"`
	Comments      map[string]map[string]map[string]comment.Comment `json:"comments,omitempty"`
	Meta          map[string]entryMeta                             `json:"meta,omitempty"`
	NextCommentID int                                              `json:"nextCommentId,omitempty"`
}

// NewReviewStore opens (or lazily creates) the store in the repo's git dir.
func NewReviewStore(repo *git.Repository) *ReviewStore {
	s := &ReviewStore{
		path:          filepath.Join(repo.GitDir(), "diffwalk", "state.json"),
		data:          map[string]map[string]string{},
		comments:      map[string]map[string]map[string]comment.Comment{},
		meta:          map[string]entryMeta{},
		nextCommentID: 1,
	}
	if raw, err := os.ReadFile(s.path); err == nil {
		var f storeFile
		if json.Unmarshal(raw, &f) == nil {
			if f.Ranges != nil {
				s.data = f.Ranges
			}
			s.comments = cleanStoreComments(f.Comments)
			if f.Meta != nil {
				s.meta = f.Meta
			}
			s.nextCommentID = f.NextCommentID
		}
	}
	// Comment ids are repository-wide and never reused. A file without a
	// stored counter (or with a stale one) resumes after the largest loaded
	// id. Only c<N> ids are valid.
	if maxID := maxStoredCommentID(s.comments); maxID+1 > s.nextCommentID {
		s.nextCommentID = maxID + 1
	}
	if s.nextCommentID < 1 {
		s.nextCommentID = 1
	}
	return s
}

// cleanStoreComments keeps only c<N>-keyed comments whose id key matches the
// stored comment id.
func cleanStoreComments(in map[string]map[string]map[string]comment.Comment) map[string]map[string]map[string]comment.Comment {
	out := map[string]map[string]map[string]comment.Comment{}
	for rangeK, byFile := range in {
		cleanFiles := map[string]map[string]comment.Comment{}
		for path, byID := range byFile {
			cleanIDs := map[string]comment.Comment{}
			for id, c := range byID {
				if !comment.ValidID(id) || c.ID != id {
					continue
				}
				cleanIDs[id] = c
			}
			if len(cleanIDs) > 0 {
				cleanFiles[path] = cleanIDs
			}
		}
		if len(cleanFiles) > 0 {
			out[rangeK] = cleanFiles
		}
	}
	return out
}

func maxStoredCommentID(comments map[string]map[string]map[string]comment.Comment) int {
	maxID := 0
	for _, byFile := range comments {
		for _, byID := range byFile {
			for id := range byID {
				if n := comment.IDNum(id); n > maxID {
					maxID = n
				}
			}
		}
	}
	return maxID
}

// NextCommentID returns the next repository-wide comment id number.
func (s *ReviewStore) NextCommentID() int {
	if s == nil || s.nextCommentID < 1 {
		return 1
	}
	return s.nextCommentID
}

// modePrefix returns the key prefix for a compare mode: three-dot keys are
// isolated from two-dot keys by a "3dot:" prefix.
func modePrefix(mode git.CompareMode) string {
	if mode == git.CompareThreeDot {
		return "3dot:"
	}
	return ""
}

// reviewIdentity decides whether a comparison is an MR (a branch pair) and
// returns its storage key. An MR requires a branch source (no pinned commit)
// and a branch target, or the working tree on a checked-out branch; the key
// is "<modePrefix><baseBranch>...<featureBranch>". Any other comparison uses
// a range key over resolved commits: "<modePrefix><sourceCommit>..<targetKey>"
// where targetKey is the target commit or "wt@<HEAD>" for a detached working
// tree.
func reviewIdentity(repo *git.Repository, mode git.CompareMode, source, target git.Ref, headBranch string) (key string, mr bool) {
	prefix := modePrefix(mode)
	srcBranch := source.Branch != "" && source.Commit == ""
	if srcBranch {
		feature := ""
		switch {
		case target.Branch == "" && target.Commit == "":
			feature = headBranch
		case target.Branch != "" && target.Commit == "":
			feature = target.Branch
		}
		if feature != "" {
			return prefix + source.Branch + "..." + feature, true
		}
	}
	srcCommit := resolvedCommit(repo, source)
	targetKey := resolvedTargetKey(repo, target)
	return prefix + srcCommit + ".." + targetKey, false
}

// resolvedCommit returns the full commit hash a ref points at, or its raw
// Rev() when it cannot be resolved.
func resolvedCommit(repo *git.Repository, ref git.Ref) string {
	if ref.Commit != "" {
		return ref.Commit
	}
	if repo == nil || ref.Branch == "" {
		return ""
	}
	if out, err := repo.Out("rev-parse", "--verify", ref.Branch+"^{commit}"); err == nil && out != "" {
		return out
	}
	return ref.Branch
}

// resolvedTargetKey returns the commit key for the target end: the resolved
// commit for a ref target, or "wt@<HEAD>" when the target is the working tree
// (so a detached HEAD still has a stable identity tied to its commit).
func resolvedTargetKey(repo *git.Repository, target git.Ref) string {
	if target.Rev() != "" {
		return resolvedCommit(repo, target)
	}
	head := resolvedCommit(repo, git.Ref{Branch: "HEAD"})
	return "wt@" + head
}

// reviewBaselineCommit returns the commit the comparison's baseline is at:
// the resolved source commit for two-dot, or the merge-base of source and
// target for three-dot. Empty when it cannot be resolved.
func reviewBaselineCommit(repo *git.Repository, mode git.CompareMode, source, target git.Ref) string {
	if repo == nil {
		return ""
	}
	from := source.Rev()
	if mode == git.CompareThreeDot {
		if mb, err := repo.MergeBase(from, target.Rev()); err == nil {
			return mb
		}
	}
	if from == "" {
		from = "HEAD"
	}
	return resolvedCommit(repo, git.Ref{Branch: from})
}

// MetaBase returns the recorded baseline commit for an entry key, or "".
func (s *ReviewStore) MetaBase(key string) string {
	if s == nil {
		return ""
	}
	return s.meta[key].BaseCommit
}

// RecordBase stores the resolved baseline commit for an entry key and writes
// the state file when it changed. Failures are ignored like other writes.
func (s *ReviewStore) RecordBase(key, baseCommit string) {
	if s == nil || key == "" || baseCommit == "" {
		return
	}
	if s.meta == nil {
		s.meta = map[string]entryMeta{}
	}
	if s.meta[key].BaseCommit == baseCommit {
		return
	}
	m := s.meta[key]
	m.BaseCommit = baseCommit
	s.meta[key] = m
	s.write()
}

// Load returns the paths marked reviewed for key whose stored fingerprint
// matches the current one. fps is the per-path fingerprint snapshot computed
// when the change list was loaded (see fingerprintsFor); the store never
// starts git processes of its own.
func (s *ReviewStore) Load(key string, files []string, fps map[string]string) map[string]bool {
	if s == nil {
		return map[string]bool{}
	}
	stored := s.data[key]
	out := map[string]bool{}
	for _, p := range files {
		fp, ok := stored[p]
		if !ok {
			continue
		}
		if fp == fps[p] {
			out[p] = true
		}
	}
	return out
}

// Save writes the marks for key using the cached fingerprint snapshot, so
// saving a mark never re-hashes every reviewed file. baseCommit, when
// non-empty, is recorded as the entry's baseline commit.
func (s *ReviewStore) Save(key, baseCommit string, reviewed map[string]bool, files []string, fps map[string]string) {
	if s == nil {
		return
	}
	entry := map[string]string{}
	for _, p := range files {
		if reviewed[p] {
			entry[p] = fps[p]
		}
	}
	if len(entry) == 0 {
		delete(s.data, key)
	} else {
		s.data[key] = entry
	}
	if baseCommit != "" {
		if s.meta == nil {
			s.meta = map[string]entryMeta{}
		}
		m := s.meta[key]
		m.BaseCommit = baseCommit
		s.meta[key] = m
	}
	s.write()
}

// LoadComments returns every comment stored for key, keyed by file path and
// comment id.
func (s *ReviewStore) LoadComments(repo *git.Repository, key string) map[string]map[string]comment.Comment {
	if s == nil {
		return map[string]map[string]comment.Comment{}
	}
	src := s.comments[key]
	out := make(map[string]map[string]comment.Comment, len(src))
	for path, byID := range src {
		cp := make(map[string]comment.Comment, len(byID))
		for id, v := range byID {
			if !comment.ValidID(id) || v.ID != id {
				continue
			}
			cp[id] = v
		}
		if len(cp) > 0 {
			out[path] = cp
		}
	}
	return out
}

// SaveComments replaces the comments for key with the given map and writes the
// state file. A key with no comments drops its comment section. Comments
// without a valid id are skipped; the repository-wide id counter is persisted
// with the file. baseCommit, when non-empty, is recorded as the entry's
// baseline commit.
func (s *ReviewStore) SaveComments(repo *git.Repository, key, baseCommit string, comments map[string]map[string]comment.Comment) {
	if s == nil {
		return
	}
	clean := map[string]map[string]comment.Comment{}
	for path, byID := range comments {
		if len(byID) == 0 {
			continue
		}
		cp := map[string]comment.Comment{}
		for id, v := range byID {
			if !comment.ValidID(id) || v.ID != id {
				continue
			}
			cp[id] = v
			if n := comment.IDNum(id); n >= s.nextCommentID {
				s.nextCommentID = n + 1
			}
		}
		if len(cp) > 0 {
			clean[path] = cp
		}
	}
	if len(clean) == 0 {
		delete(s.comments, key)
	} else {
		s.comments[key] = clean
	}
	if baseCommit != "" {
		if s.meta == nil {
			s.meta = map[string]entryMeta{}
		}
		m := s.meta[key]
		m.BaseCommit = baseCommit
		s.meta[key] = m
	}
	s.write()
}

func (s *ReviewStore) write() {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return
	}
	raw, err := json.Marshal(storeFile{Ranges: s.data, Comments: s.comments, Meta: s.meta, NextCommentID: s.nextCommentID})
	if err != nil {
		return
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, s.path)
}

// fingerprintsFor computes the "source:target" content fingerprints for
// paths in batch: one git call per side regardless of how many paths there
// are. An empty rev means the working tree.
func fingerprintsFor(repo *git.Repository, source, target git.Ref, paths []string) map[string]string {
	out := make(map[string]string, len(paths))
	if repo == nil || len(paths) == 0 {
		return out
	}
	src := repo.Fingerprints(source.Rev(), paths)
	dst := src
	if target.Rev() != source.Rev() {
		dst = repo.Fingerprints(target.Rev(), paths)
	}
	for _, p := range paths {
		out[p] = src[p] + ":" + dst[p]
	}
	return out
}

// pathFingerprints computes the "source:target" fingerprints for paths using
// an explicit baseline commit on the source side (the merge-base for
// three-dot) and the target's own rev (empty = working tree).
func pathFingerprints(repo *git.Repository, baseCommit string, target git.Ref, paths []string) map[string]string {
	out := make(map[string]string, len(paths))
	if repo == nil || len(paths) == 0 {
		return out
	}
	src := repo.Fingerprints(baseCommit, paths)
	dst := src
	if target.Rev() != baseCommit {
		dst = repo.Fingerprints(target.Rev(), paths)
	}
	for _, p := range paths {
		out[p] = src[p] + ":" + dst[p]
	}
	return out
}

// anchorBlobsFor fetches the target-side and baseline-side blob hashes for
// every file in the change set, in two batch calls: target paths for the
// target side and old paths (renames) for the baseline side.
func anchorBlobsFor(repo *git.Repository, baseCommit string, target git.Ref, files []diff.FileEntry) comment.AnchorBlobs {
	if repo == nil || len(files) == 0 {
		return comment.AnchorBlobs{}
	}
	targetPaths := make([]string, 0, len(files))
	basePaths := make([]string, 0, len(files))
	for i := range files {
		targetPaths = append(targetPaths, files[i].Path)
		old := files[i].OldPath
		if old == "" {
			old = files[i].Path
		}
		basePaths = append(basePaths, old)
	}
	return comment.AnchorBlobs{
		Target: repo.Fingerprints(target.Rev(), targetPaths),
		Base:   repo.Fingerprints(baseCommit, basePaths),
	}
}

// fingerprintsAndBlobs computes the per-file "base:target" fingerprints and
// the target/base blob hashes for the change set from the same batch git
// calls, so a reload with comments does not fetch each side twice.
func fingerprintsAndBlobs(repo *git.Repository, baseCommit string, target git.Ref, files []diff.FileEntry) (map[string]string, comment.AnchorBlobs) {
	fps := make(map[string]string, len(files))
	blobs := comment.AnchorBlobs{Target: map[string]string{}, Base: map[string]string{}}
	if repo == nil || len(files) == 0 {
		return fps, blobs
	}
	targetPaths := make([]string, 0, len(files))
	renamed := false
	for i := range files {
		targetPaths = append(targetPaths, files[i].Path)
		if files[i].OldPath != "" {
			renamed = true
		}
	}
	baseFps := repo.Fingerprints(baseCommit, targetPaths)
	targetFps := baseFps
	if target.Rev() != baseCommit {
		targetFps = repo.Fingerprints(target.Rev(), targetPaths)
	}
	for i := range files {
		p := files[i].Path
		fps[p] = baseFps[p] + ":" + targetFps[p]
		blobs.Target[p] = targetFps[p]
		if files[i].OldPath == "" {
			blobs.Base[p] = baseFps[p]
		}
	}
	if renamed {
		oldPaths := make([]string, 0, len(files))
		for i := range files {
			old := files[i].OldPath
			if old == "" {
				old = files[i].Path
			}
			oldPaths = append(oldPaths, old)
		}
		oldFps := repo.Fingerprints(baseCommit, oldPaths)
		for i := range files {
			if files[i].OldPath != "" {
				blobs.Base[files[i].OldPath] = oldFps[oldPaths[i]]
			}
		}
	}
	return fps, blobs
}
