package ui

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/lonsty/diffwalk/internal/git"
)

// ReviewStore persists review marks under .git/diffwalk/state.json, keyed by
// the comparison range and guarded by the file's fingerprint on both sides.
// Write failures are ignored: marks remain correct for the current session,
// and a read-only git directory must not stop the program.
type ReviewStore struct {
	path          string
	data          map[string]map[string]string             // rangeKey -> path -> fingerprint
	comments      map[string]map[string]map[string]Comment // rangeKey -> path -> comment id -> comment
	nextCommentID int                                      // next repository-wide c<N> id
}

type storeFile struct {
	Ranges        map[string]map[string]string             `json:"ranges"`
	Comments      map[string]map[string]map[string]Comment `json:"comments,omitempty"`
	NextCommentID int                                      `json:"nextCommentId,omitempty"`
}

// NewReviewStore opens (or lazily creates) the store in the repo's git dir.
func NewReviewStore(repo *git.Repository) *ReviewStore {
	s := &ReviewStore{
		path:          filepath.Join(repo.GitDir(), "diffwalk", "state.json"),
		data:          map[string]map[string]string{},
		comments:      map[string]map[string]map[string]Comment{},
		nextCommentID: 1,
	}
	if raw, err := os.ReadFile(s.path); err == nil {
		var f storeFile
		if json.Unmarshal(raw, &f) == nil {
			if f.Ranges != nil {
				s.data = f.Ranges
			}
			s.comments = cleanStoreComments(f.Comments)
			s.nextCommentID = f.NextCommentID
		}
	}
	// Comment ids are repository-wide and never reused. A file without a
	// stored counter (or with a stale one) resumes after the largest loaded
	// id. Only c<N> ids are valid; legacy anchor-keyed comments are dropped.
	if maxID := maxStoredCommentID(s.comments); maxID+1 > s.nextCommentID {
		s.nextCommentID = maxID + 1
	}
	if s.nextCommentID < 1 {
		s.nextCommentID = 1
	}
	return s
}

// validCommentID reports whether id has the c<N> form with N >= 1.
func validCommentID(id string) bool {
	if len(id) < 2 || id[0] != 'c' {
		return false
	}
	n := 0
	for _, r := range id[1:] {
		if r < '0' || r > '9' {
			return false
		}
		n = n*10 + int(r-'0')
	}
	return n > 0
}

// commentIDNum extracts N from a valid c<N> id (0 when invalid).
func commentIDNum(id string) int {
	if !validCommentID(id) {
		return 0
	}
	n := 0
	for _, r := range id[1:] {
		n = n*10 + int(r-'0')
	}
	return n
}

// cleanStoreComments keeps only c<N>-keyed comments whose id key matches the
// stored comment id. Legacy anchor-keyed entries are discarded.
func cleanStoreComments(in map[string]map[string]map[string]Comment) map[string]map[string]map[string]Comment {
	out := map[string]map[string]map[string]Comment{}
	for rangeK, byFile := range in {
		cleanFiles := map[string]map[string]Comment{}
		for path, byID := range byFile {
			cleanIDs := map[string]Comment{}
			for id, c := range byID {
				if !validCommentID(id) || c.ID != id {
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

func maxStoredCommentID(comments map[string]map[string]map[string]Comment) int {
	maxID := 0
	for _, byFile := range comments {
		for _, byID := range byFile {
			for id := range byID {
				if n := commentIDNum(id); n > maxID {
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

// rangeKey identifies a comparison. The two-dot and three-dot modes can
// produce different file sets for the same refs, so the mode is part of the
// key; two-dot keeps the historical key shape so existing marks still load.
func rangeKey(mode git.CompareMode, source, target git.Ref) string {
	key := source.Rev() + ".." + target.Rev()
	if mode == git.CompareThreeDot {
		key = "3dot:" + key
	}
	return key
}

// Load returns the paths marked reviewed for this range whose stored
// fingerprint matches the current one. fps is the per-path fingerprint
// snapshot computed when the change list was loaded (see fingerprintsFor);
// the store never starts git processes of its own.
func (s *ReviewStore) Load(mode git.CompareMode, source, target git.Ref, files []string, fps map[string]string) map[string]bool {
	if s == nil {
		return map[string]bool{}
	}
	stored := s.data[rangeKey(mode, source, target)]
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

// Save writes the marks for this range using the cached fingerprint snapshot,
// so saving a mark never re-hashes every reviewed file.
func (s *ReviewStore) Save(mode git.CompareMode, source, target git.Ref, reviewed map[string]bool, files []string, fps map[string]string) {
	if s == nil {
		return
	}
	key := rangeKey(mode, source, target)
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
	s.write()
}

// LoadComments returns every comment stored for the given range and mode,
// keyed by file path and comment id.
func (s *ReviewStore) LoadComments(repo *git.Repository, mode git.CompareMode, source, target git.Ref) map[string]map[string]Comment {
	if s == nil {
		return map[string]map[string]Comment{}
	}
	src := s.comments[rangeKey(mode, source, target)]
	out := make(map[string]map[string]Comment, len(src))
	for path, byID := range src {
		cp := make(map[string]Comment, len(byID))
		for id, v := range byID {
			if !validCommentID(id) || v.ID != id {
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

// SaveComments replaces the comments for this range with the given map and
// writes the state file. A range with no comments drops its key. Comments
// without a valid id are skipped; the repository-wide id counter is persisted
// with the file.
func (s *ReviewStore) SaveComments(repo *git.Repository, mode git.CompareMode, source, target git.Ref, comments map[string]map[string]Comment) {
	if s == nil {
		return
	}
	key := rangeKey(mode, source, target)
	clean := map[string]map[string]Comment{}
	for path, byID := range comments {
		if len(byID) == 0 {
			continue
		}
		cp := map[string]Comment{}
		for id, v := range byID {
			if !validCommentID(id) || v.ID != id {
				continue
			}
			cp[id] = v
			if n := commentIDNum(id); n >= s.nextCommentID {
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
	s.write()
}

func (s *ReviewStore) write() {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return
	}
	raw, err := json.Marshal(storeFile{Ranges: s.data, Comments: s.comments, NextCommentID: s.nextCommentID})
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
