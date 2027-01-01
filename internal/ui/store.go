package ui

import (
	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/diff"
	"github.com/lonsty/diffwalk/internal/git"
	"github.com/lonsty/diffwalk/internal/store"
)

// ReviewStore adapts the global SQLite store (internal/store) for the UI:
// review marks, scopes and comment threads keyed by the review (MR) identity
// or range key of the current comparison. A failed open leaves db nil; every
// method then behaves as a no-op so the UI keeps working in memory without
// crashing (a read-only or missing data directory must not stop diffwalk).
type ReviewStore struct {
	repo *git.Repository
	db   *store.DB
	err  error
}

// NewReviewStore opens the global database for repo.
func NewReviewStore(repo *git.Repository) *ReviewStore {
	db, err := store.Open(repo)
	return &ReviewStore{repo: repo, db: db, err: err}
}

// Err returns the error from opening the store, if any.
func (s *ReviewStore) Err() error {
	if s == nil {
		return nil
	}
	return s.err
}

// Available reports whether the store opened successfully and can be read and
// written. When false, callers must keep using their in-memory state.
func (s *ReviewStore) Available() bool {
	return s != nil && s.db != nil && s.db.Available()
}

// reviewIdentity decides whether a comparison is an MR (a branch pair) and
// returns its storage key. It delegates to internal/store so the TUI and the
// comment CLI derive identical scope keys.
func reviewIdentity(repo *git.Repository, mode git.CompareMode, base, head git.Ref, headBranch string) (key string, mr bool) {
	return store.ReviewIdentity(repo, mode, base, head, headBranch)
}

// reviewIsMR classifies the comparison without resolving commits.
func reviewIsMR(base, head git.Ref, headBranch string) bool {
	return store.MRFeatureBranch(base, head, headBranch) != ""
}

// resolvedCommit returns the full commit hash a ref points at.
func resolvedCommit(repo *git.Repository, ref git.Ref) string {
	return store.ResolvedCommit(repo, ref)
}

// reviewBaselineCommit returns the commit the comparison's baseline is at.
func reviewBaselineCommit(repo *git.Repository, mode git.CompareMode, base, head git.Ref) string {
	return store.BaselineCommit(repo, mode, base, head)
}

// MetaBase returns the recorded baseline commit for an entry key, or "".
func (s *ReviewStore) MetaBase(key string) string {
	if s == nil || s.db == nil {
		return ""
	}
	return s.db.MetaBase(key)
}

// RecordBase stores the resolved baseline commit for an entry key.
func (s *ReviewStore) RecordBase(key, baseCommit string) {
	if s == nil || s.db == nil {
		return
	}
	s.db.RecordBase(key, baseCommit)
}

// Load returns the paths marked reviewed for key whose stored fingerprint
// matches the current one.
func (s *ReviewStore) Load(key string, files []string, fps map[string]string) map[string]bool {
	if s == nil || s.db == nil {
		return map[string]bool{}
	}
	return s.db.LoadMarks(key, files, fps)
}

func compareModeString(m git.CompareMode) string {
	if m == git.CompareThreeDot {
		return "three-dot"
	}
	return "two-dot"
}

// SaveMarks writes marks recording the compare mode and scope kind as well.
// removed lists paths explicitly unmarked since the last load.
func (s *ReviewStore) SaveMarks(key, baseCommit string, mode git.CompareMode, kind string, reviewed map[string]bool, removed []string, files []string, fps map[string]string) {
	if s == nil || s.db == nil {
		return
	}
	s.db.SaveMarks(key, compareModeString(mode), kind, baseCommit, reviewed, removed, files, fps) // best effort in the TUI
}

// LoadBookmarks returns every stored diff-page bookmark of key as path ->
// anchor key -> true. A nil or unavailable store yields an empty map.
func (s *ReviewStore) LoadBookmarks(key string) map[string]map[string]bool {
	if s == nil || s.db == nil {
		return map[string]map[string]bool{}
	}
	return s.db.LoadBookmarks(key)
}

// SetBookmark persists one bookmark toggle for key, recording the compare
// mode, scope kind and baseline when adding. Best effort in the TUI.
func (s *ReviewStore) SetBookmark(key, baseCommit string, mode git.CompareMode, kind, path, anchorKey string, on bool) {
	if s == nil || s.db == nil {
		return
	}
	_ = s.db.SetBookmark(key, compareModeString(mode), kind, baseCommit, path, anchorKey, on)
}

// LoadComments returns every comment thread stored for key, keyed by file
// path and comment id.
func (s *ReviewStore) LoadComments(key string) map[string]map[string]comment.Comment {
	if s == nil || s.db == nil {
		return map[string]map[string]comment.Comment{}
	}
	return s.db.LoadComments(key)
}

// CreateComment inserts a new thread with its root message.
func (s *ReviewStore) CreateComment(nc store.NewComment, actor store.Actor) (comment.Comment, error) {
	if s == nil || s.db == nil {
		return comment.Comment{}, errStoreUnavailable
	}
	return s.db.CreateComment(nc, actor)
}

// UpdateRoot replaces the root message body of id.
func (s *ReviewStore) UpdateRoot(id, body string) (comment.Comment, error) {
	if s == nil || s.db == nil {
		return comment.Comment{}, errStoreUnavailable
	}
	return s.db.UpdateRoot(id, body)
}

// UpdateAnchor moves a comment to a new line anchor.
func (s *ReviewStore) UpdateAnchor(id, path string, old, new int, quote, blob string) (comment.Comment, error) {
	if s == nil || s.db == nil {
		return comment.Comment{}, errStoreUnavailable
	}
	return s.db.UpdateAnchor(id, path, old, new, quote, blob)
}

// AddReply appends a reply to thread id, optionally resolving/reopening.
func (s *ReviewStore) AddReply(id, body string, actor store.Actor, resolve, reopen bool) (comment.Comment, error) {
	if s == nil || s.db == nil {
		return comment.Comment{}, errStoreUnavailable
	}
	return s.db.AddReply(id, body, actor, resolve, reopen)
}

// SetResolved marks id resolved or reopened.
func (s *ReviewStore) SetResolved(id string, resolved bool, actor store.Actor) (comment.Comment, error) {
	if s == nil || s.db == nil {
		return comment.Comment{}, errStoreUnavailable
	}
	return s.db.SetResolved(id, resolved, actor)
}

// SetResolvedMany marks every id resolved or reopened in one transaction
// (see store.DB.SetResolvedMany); a missing id rolls the whole batch back.
func (s *ReviewStore) SetResolvedMany(ids []string, resolved bool, actor store.Actor) ([]comment.Comment, error) {
	if s == nil || s.db == nil {
		return nil, errStoreUnavailable
	}
	return s.db.SetResolvedMany(ids, resolved, actor)
}

// DeleteCommentsMany removes every thread in ids in one transaction (see
// store.DB.DeleteCommentsMany); a missing id rolls the whole batch back.
func (s *ReviewStore) DeleteCommentsMany(ids []string) ([]comment.Comment, []string, error) {
	if s == nil || s.db == nil {
		return nil, nil, errStoreUnavailable
	}
	return s.db.DeleteCommentsMany(ids)
}

// DeleteComment removes the thread id and its messages.
func (s *ReviewStore) DeleteComment(id string) error {
	if s == nil || s.db == nil {
		return errStoreUnavailable
	}
	return s.db.DeleteComment(id)
}

type storeError string

func (e storeError) Error() string { return string(e) }

const errStoreUnavailable = storeError("comment store unavailable")

// fingerprintsFor computes the "base:head" content fingerprints for
// paths in batch: one git call per side regardless of how many paths there
// are. An empty rev means the working tree.
func fingerprintsFor(repo *git.Repository, base, head git.Ref, paths []string) map[string]string {
	out := make(map[string]string, len(paths))
	if repo == nil || len(paths) == 0 {
		return out
	}
	src := repo.Fingerprints(base.Rev(), paths)
	dst := src
	if head.Rev() != base.Rev() {
		dst = repo.Fingerprints(head.Rev(), paths)
	}
	for _, p := range paths {
		out[p] = src[p] + ":" + dst[p]
	}
	return out
}

// pathFingerprints computes the "base:head" fingerprints for paths using
// an explicit baseline commit on the base side (the merge-base for
// three-dot) and the head's own rev (empty = working tree).
func pathFingerprints(repo *git.Repository, baseCommit string, head git.Ref, paths []string) map[string]string {
	return store.PathFingerprints(repo, baseCommit, head, paths)
}

// anchorBlobsFor fetches the head-side and baseline-side blob hashes for
// every file in the change set, in two batch calls.
func anchorBlobsFor(repo *git.Repository, baseCommit string, head git.Ref, files []diff.FileEntry) comment.AnchorBlobs {
	if repo == nil || len(files) == 0 {
		return comment.AnchorBlobs{}
	}
	headPaths := make([]string, 0, len(files))
	basePaths := make([]string, 0, len(files))
	for i := range files {
		headPaths = append(headPaths, files[i].Path)
		old := files[i].OldPath
		if old == "" {
			old = files[i].Path
		}
		basePaths = append(basePaths, old)
	}
	return comment.AnchorBlobs{
		Head: repo.Fingerprints(head.Rev(), headPaths),
		Base: repo.Fingerprints(baseCommit, basePaths),
	}
}

// fingerprintsAndBlobs computes the per-file "base:head" fingerprints and
// the head/base blob hashes for the change set from the same batch git
// calls, so a reload with comments does not fetch each side twice.
func fingerprintsAndBlobs(repo *git.Repository, baseCommit string, head git.Ref, files []diff.FileEntry) (map[string]string, comment.AnchorBlobs) {
	fps := make(map[string]string, len(files))
	blobs := comment.AnchorBlobs{Head: map[string]string{}, Base: map[string]string{}}
	if repo == nil || len(files) == 0 {
		return fps, blobs
	}
	headPaths := make([]string, 0, len(files))
	renamed := false
	for i := range files {
		headPaths = append(headPaths, files[i].Path)
		if files[i].OldPath != "" {
			renamed = true
		}
	}
	baseFps := repo.Fingerprints(baseCommit, headPaths)
	headFps := baseFps
	if head.Rev() != baseCommit {
		headFps = repo.Fingerprints(head.Rev(), headPaths)
	}
	for i := range files {
		p := files[i].Path
		fps[p] = baseFps[p] + ":" + headFps[p]
		blobs.Head[p] = headFps[p]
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
