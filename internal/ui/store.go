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
	path string
	data map[string]map[string]string // rangeKey -> path -> fingerprint
}

type storeFile struct {
	Ranges map[string]map[string]string `json:"ranges"`
}

// NewReviewStore opens (or lazily creates) the store in the repo's git dir.
func NewReviewStore(repo *git.Repository) *ReviewStore {
	s := &ReviewStore{
		path: filepath.Join(repo.GitDir(), "diffwalk", "state.json"),
		data: map[string]map[string]string{},
	}
	if raw, err := os.ReadFile(s.path); err == nil {
		var f storeFile
		if json.Unmarshal(raw, &f) == nil && f.Ranges != nil {
			s.data = f.Ranges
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
// fingerprint matches the current one.
func (s *ReviewStore) Load(repo *git.Repository, mode git.CompareMode, source, target git.Ref, files []string) map[string]bool {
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
		if fp == fingerprint(repo, source, target, p) {
			out[p] = true
		}
	}
	return out
}

// Save writes the marks for this range with fresh fingerprints.
func (s *ReviewStore) Save(repo *git.Repository, mode git.CompareMode, source, target git.Ref, reviewed map[string]bool, files []string) {
	if s == nil {
		return
	}
	key := rangeKey(mode, source, target)
	entry := map[string]string{}
	for _, p := range files {
		if reviewed[p] {
			entry[p] = fingerprint(repo, source, target, p)
		}
	}
	if len(entry) == 0 {
		delete(s.data, key)
	} else {
		s.data[key] = entry
	}
	s.write()
}

func (s *ReviewStore) write() {
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return
	}
	raw, err := json.Marshal(storeFile{Ranges: s.data})
	if err != nil {
		return
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return
	}
	_ = os.Rename(tmp, s.path)
}

func fingerprint(repo *git.Repository, source, target git.Ref, path string) string {
	if repo == nil {
		return ""
	}
	return repo.Fingerprint(source.Rev(), path) + ":" + repo.Fingerprint(target.Rev(), path)
}
