package ui

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/lonsty/diffwalk/internal/store"
)

// historyVersion is the schema version written to history.json. A file with
// another version is treated as unreadable so a future format change never
// silently misparses old entries.
const historyVersion = 1

// historyFile is the on-disk shape of $DIFFWALK_HOME/history.json: each text
// input kind maps to its committed queries, oldest first.
type historyFile struct {
	Version   int                 `json:"version"`
	Histories map[string][]string `json:"histories"`
}

// historyKey returns the stable file key for a text input kind (the names are
// part of history.json; never rename them without a version bump). Inputs that
// keep no history (inputNone, the line-number jump) return "".
func (k textInputKind) historyKey() string {
	switch k {
	case inputTreeFilter:
		return "tree-filter"
	case inputDiffSearch:
		return "diff-search"
	case inputPickerSearch:
		return "picker-search"
	case inputRepoFilter:
		return "repo-filter"
	case inputHelpSearch:
		return "help-search"
	case inputClaudeFilter:
		return "claude-filter"
	case inputCommentsFilter:
		return "comments-filter"
	}
	return ""
}

// errHistoryVersion reports a history.json written by an incompatible
// version: it is never overwritten, so a newer build's entries survive.
var errHistoryVersion = errors.New("unsupported history version")

// historyKindByKey is the reverse of historyKey, used when loading the file.
// Empty keys are never matched (the jump input keeps no history).
func historyKindByKey(key string) (textInputKind, bool) {
	if key == "" {
		return inputNone, false
	}
	for k := inputTreeFilter; k <= inputCommentsFilter; k++ {
		if hk := k.historyKey(); hk != "" && hk == key {
			return k, true
		}
	}
	return inputNone, false
}

// historyPath returns $DIFFWALK_HOME/history.json (empty when the data
// directory cannot be determined).
func historyPath() string {
	home := store.HomeDir()
	if home == "" {
		return ""
	}
	return filepath.Join(home, "history.json")
}

// loadHistory reads the persisted query histories. A missing file (or empty
// path) is not an error and yields no entries. A malformed or unknown-version
// file returns the error together with an empty map so callers keep working
// with no history and can report the problem. Entries are normalised through
// the same push rules as live commits (blank skipped, adjacent duplicates
// dropped, capped at histLimit).
func loadHistory() (map[textInputKind]*histBrowse, error) {
	path := historyPath()
	if path == "" {
		return nil, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var hf historyFile
	if err := json.Unmarshal(data, &hf); err != nil {
		return nil, err
	}
	if hf.Version != historyVersion {
		return nil, errHistoryVersion
	}
	var out map[textInputKind]*histBrowse
	for key, entries := range hf.Histories {
		kind, ok := historyKindByKey(key)
		if !ok {
			continue
		}
		for _, q := range entries {
			if q == "" {
				continue
			}
			if out == nil {
				out = map[textInputKind]*histBrowse{}
			}
			h := out[kind]
			if h == nil {
				h = &histBrowse{}
				out[kind] = h
			}
			h.push(q)
		}
	}
	return out, nil
}

// saveHistory writes the model's input histories to history.json atomically
// (unique temp file in the same directory + rename). Input kinds with entries
// in memory are authoritative; kinds absent from the map keep whatever the
// file already holds, so an instance that started on another page (the repo
// picker) or a concurrent session never drops other kinds. When nothing is
// recorded anywhere it is a no-op and never creates the directory or file.
func saveHistory(m map[textInputKind]*histBrowse) error {
	path := historyPath()
	if path == "" {
		return errors.New("no data directory for history")
	}
	histories := map[string][]string{}
	// Keep on-disk entries of kinds this process never loaded; an unreadable
	// or unknown-version file is not merged (and the caller refuses to save).
	if data, err := os.ReadFile(path); err == nil {
		var existing historyFile
		if json.Unmarshal(data, &existing) == nil && existing.Version == historyVersion {
			for key, entries := range existing.Histories {
				if k, ok := historyKindByKey(key); ok && m[k] == nil && len(entries) > 0 {
					histories[key] = append([]string(nil), entries...)
				}
			}
		}
	}
	for kind, h := range m {
		if h == nil || len(h.entries) == 0 {
			continue
		}
		key := kind.historyKey()
		if key == "" {
			continue
		}
		histories[key] = append([]string(nil), h.entries...)
	}
	if len(histories) == 0 {
		return nil
	}
	hf := historyFile{Version: historyVersion, Histories: histories}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(hf, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	f, err := os.CreateTemp(filepath.Dir(path), "history.json.tmp-*")
	if err != nil {
		return err
	}
	tmp := f.Name()
	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Chmod(tmp, 0o644); err != nil {
		os.Remove(tmp)
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// persistHistory saves the model's current histories, reporting a failure as
// a notice without discarding the in-memory entries. A history.json from an
// unsupported version is never overwritten.
func (m *model) persistHistory() {
	if m.historyBlocked {
		return
	}
	if err := saveHistory(m.hist); err != nil && m.notice != "history: "+err.Error() {
		m.setNotice("history: " + err.Error())
	}
}
