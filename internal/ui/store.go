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
	path     string
	data     map[string]map[string]string             // rangeKey -> path -> fingerprint
	comments map[string]map[string]map[string]Comment // rangeKey -> path -> anchor -> comment
}

type storeFile struct {
	Ranges   map[string]map[string]string             `json:"ranges"`
	Comments map[string]map[string]map[string]Comment `json:"comments,omitempty"`
}

// NewReviewStore opens (or lazily creates) the store in the repo's git dir.
func NewReviewStore(repo *git.Repository) *ReviewStore {
	s := &ReviewStore{
		path:     filepath.Join(repo.GitDir(), "diffwalk", "state.json"),
		data:     map[string]map[string]string{},
		comments: map[string]map[string]map[string]Comment{},
	}
	if raw, err := os.ReadFile(s.path); err == nil {
		var f storeFile
		if json.Unmarshal(raw, &f) == nil {
			if f.Ranges != nil {
				s.data = f.Ranges
			}
			if f.Comments != nil {
				s.comments = f.Comments
			}
		}
	}
	return s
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

// LoadComments returns every comment stored for the given range and mode.
// Unlike review marks, comments are not invalidated by content changes.
func (s *ReviewStore) LoadComments(repo *git.Repository, mode git.CompareMode, source, target git.Ref) map[string]map[string]Comment {
	if s == nil {
		return map[string]map[string]Comment{}
	}
	src := s.comments[rangeKey(mode, source, target)]
	out := make(map[string]map[string]Comment, len(src))
	for path, byAnchor := range src {
		cp := make(map[string]Comment, len(byAnchor))
		for k, v := range byAnchor {
			cp[k] = v
		}
		if len(cp) > 0 {
			out[path] = cp
		}
	}
	return out
}

// SaveComments replaces the comments for this range with the given map and
// writes the state file. A range with no comments drops its key.
func (s *ReviewStore) SaveComments(repo *git.Repository, mode git.CompareMode, source, target git.Ref, comments map[string]map[string]Comment) {
	if s == nil {
		return
	}
	key := rangeKey(mode, source, target)
	clean := map[string]map[string]Comment{}
	for path, byAnchor := range comments {
		if len(byAnchor) == 0 {
			continue
		}
		cp := make(map[string]Comment, len(byAnchor))
		for k, v := range byAnchor {
			cp[k] = v
		}
		clean[path] = cp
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
	raw, err := json.Marshal(storeFile{Ranges: s.data, Comments: s.comments})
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
