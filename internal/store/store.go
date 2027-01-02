// Package store persists review comments and review marks in a global SQLite
// database shared by the TUI and the comment CLI. The database lives at
// $DIFFWALK_HOME/diffwalk.db (default ~/.diffwalk/diffwalk.db) and is keyed by
// repository (git common dir) and review scope (MR or range identity).
package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/git"
)

// Actor is who performed a comment action: a display name and its source
// (human for the TUI, claude for CLI writes carrying --as).
type Actor struct {
	Name   string
	Source comment.Source
}

// DB is an open handle to the global diffwalk database for one repository.
type DB struct {
	sql      *sql.DB
	repoKey  string
	repoName string
	repoRoot string
}

// HomeDir returns the diffwalk data directory: $DIFFWALK_HOME when set,
// otherwise ~/.diffwalk.
func HomeDir() string {
	if h := strings.TrimSpace(os.Getenv("DIFFWALK_HOME")); h != "" {
		return h
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		home = "."
	}
	return filepath.Join(home, ".diffwalk")
}

const schemaSQL = `
CREATE TABLE IF NOT EXISTS repos (
  repo_key   TEXT PRIMARY KEY,
  name       TEXT NOT NULL,
  root       TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS scopes (
  repo_key    TEXT NOT NULL REFERENCES repos(repo_key) ON DELETE CASCADE,
  scope_key   TEXT NOT NULL,
  mode        TEXT NOT NULL DEFAULT '',
  kind        TEXT NOT NULL DEFAULT '',
  base_commit TEXT NOT NULL DEFAULT '',
  updated_at  INTEGER NOT NULL,
  PRIMARY KEY (repo_key, scope_key)
);
CREATE TABLE IF NOT EXISTS marks (
  repo_key    TEXT NOT NULL,
  scope_key   TEXT NOT NULL,
  path        TEXT NOT NULL,
  fingerprint TEXT NOT NULL,
  PRIMARY KEY (repo_key, scope_key, path),
  FOREIGN KEY (repo_key, scope_key) REFERENCES scopes(repo_key, scope_key) ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS bookmarks (
  repo_key   TEXT NOT NULL,
  scope_key  TEXT NOT NULL,
  path       TEXT NOT NULL,
  anchor_key TEXT NOT NULL,
  PRIMARY KEY (repo_key, scope_key, path, anchor_key),
  FOREIGN KEY (repo_key, scope_key) REFERENCES scopes(repo_key, scope_key) ON DELETE CASCADE
);
CREATE TABLE IF NOT EXISTS comments (
  id              TEXT PRIMARY KEY,
  repo_key        TEXT NOT NULL,
  scope_key       TEXT NOT NULL,
  path            TEXT NOT NULL,
  old_line        INTEGER NOT NULL DEFAULT 0,
  new_line        INTEGER NOT NULL DEFAULT 0,
  quote           TEXT NOT NULL DEFAULT '',
  blob            TEXT NOT NULL DEFAULT '',
  resolved        INTEGER NOT NULL DEFAULT 0,
  resolved_by     TEXT NOT NULL DEFAULT '',
  resolved_source TEXT NOT NULL DEFAULT '',
  resolved_at     INTEGER,
  author          TEXT NOT NULL,
  source          TEXT NOT NULL,
  created_at      INTEGER NOT NULL,
  updated_at      INTEGER NOT NULL,
  FOREIGN KEY (repo_key, scope_key) REFERENCES scopes(repo_key, scope_key) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS comments_scope ON comments(repo_key, scope_key);
CREATE TABLE IF NOT EXISTS messages (
  comment_id TEXT NOT NULL REFERENCES comments(id) ON DELETE CASCADE,
  seq        INTEGER NOT NULL,
  author     TEXT NOT NULL,
  source     TEXT NOT NULL,
  body       TEXT NOT NULL,
  created_at INTEGER NOT NULL,
  PRIMARY KEY (comment_id, seq)
);
`

// Open opens the global database for repo, creating it and the repository
// registration when needed. A nil repo opens the bare database without a
// repository (used for diagnostics).
func Open(repo *git.Repository) (*DB, error) {
	dir := HomeDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create data dir %s: %w", dir, err)
	}
	path := filepath.Join(dir, "diffwalk.db")
	dsn := "file:" + path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)&_txlock=immediate"
	sqldb, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	// SQLite allows one writer at a time; a single connection per process
	// serialises this process's operations and lets busy_timeout handle other
	// processes instead of returning SQLITE_BUSY to callers.
	sqldb.SetMaxOpenConns(1)
	if _, err := sqldb.Exec(schemaSQL); err != nil {
		sqldb.Close()
		return nil, fmt.Errorf("init schema: %w", err)
	}
	d := &DB{sql: sqldb}
	if repo != nil {
		d.repoKey = repo.CommonDir()
		d.repoName = repo.ProjectName()
		d.repoRoot = repo.Dir
		if _, err := d.sql.Exec(
			`INSERT INTO repos(repo_key, name, root, created_at) VALUES(?,?,?,?)
			 ON CONFLICT(repo_key) DO UPDATE SET name=excluded.name, root=excluded.root`,
			d.repoKey, d.repoName, d.repoRoot, nowMillis()); err != nil {
			sqldb.Close()
			return nil, fmt.Errorf("register repo: %w", err)
		}
	}
	return d, nil
}

// OpenReadOnly opens the existing global database for repo without creating
// the data directory, the database file, the schema or the repository
// registration, and without taking a write lock. When the database file does
// not exist it returns (nil, nil): callers treat a nil handle as "no stored
// data". Read paths (like `diffwalk mark list`) use it so looking at state
// never mutates the store.
func OpenReadOnly(repo *git.Repository) (*DB, error) {
	path := filepath.Join(HomeDir(), "diffwalk.db")
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("stat %s: %w", path, err)
	}
	// A WAL-mode database opened read-only normally creates -shm/-wal side
	// files and fails when the directory is read-only. When no -wal file
	// exists the database is fully checkpointed, so immutable=1 is safe and
	// creates nothing; otherwise the normal read-only open is used and the
	// probe below surfaces a read failure.
	immutable := ""
	if _, err := os.Stat(path + "-wal"); os.IsNotExist(err) {
		immutable = "&immutable=1"
	}
	dsn := "file:" + path + "?mode=ro" + immutable + "&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)"
	sqldb, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	sqldb.SetMaxOpenConns(1)
	// sql.Open is lazy: probe the schema so a corrupt or unreadable file is
	// reported as an open error instead of silently reading empty data.
	var n int
	if qerr := sqldb.QueryRow(`SELECT count(*) FROM sqlite_master`).Scan(&n); qerr != nil {
		sqldb.Close()
		return nil, fmt.Errorf("open %s: %w", path, qerr)
	}
	d := &DB{sql: sqldb}
	if repo != nil {
		d.repoKey = repo.CommonDir()
		d.repoName = repo.ProjectName()
		d.repoRoot = repo.Dir
	}
	return d, nil
}

// Available reports whether the handle is open and usable.
func (d *DB) Available() bool { return d != nil && d.sql != nil }

// Ping checks that the database handle actually opens the file (sql.Open is
// lazy), returning a nil handle as an error.
func (d *DB) Ping() error {
	if d == nil || d.sql == nil {
		return fmt.Errorf("database is not open")
	}
	return d.sql.Ping()
}

// QuickCheck runs SQLite's quick_check pragma, reporting a corrupt database
// file (sqlite_open alone does not read the file).
func (d *DB) QuickCheck() error {
	if d == nil || d.sql == nil {
		return fmt.Errorf("database is not open")
	}
	rows, err := d.sql.Query(`PRAGMA quick_check`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var res string
		if err := rows.Scan(&res); err != nil {
			return err
		}
		if res != "ok" {
			return fmt.Errorf("quick_check: %s", res)
		}
	}
	return rows.Err()
}

// RequiredTables lists every table the current schema creates, in schema
// order (used by doctor to report a database created by an older version).
var RequiredTables = []string{"repos", "scopes", "marks", "bookmarks", "comments", "messages"}

// MissingTables returns the RequiredTables names absent from the database
// (a table dropped from an old schema), sorted in schema order, and a query
// error when the schema cannot be read. A nil handle reports every table as
// missing.
func (d *DB) MissingTables() ([]string, error) {
	if d == nil || d.sql == nil {
		return append([]string(nil), RequiredTables...), nil
	}
	present, err := d.tables()
	if err != nil {
		return nil, err
	}
	var missing []string
	for _, t := range RequiredTables {
		if !present[t] {
			missing = append(missing, t)
		}
	}
	return missing, nil
}

// tables returns the set of table names in sqlite_master.
func (d *DB) tables() (map[string]bool, error) {
	present := map[string]bool{}
	rows, err := d.sql.Query(`SELECT name FROM sqlite_master WHERE type='table'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		present[name] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return present, nil
}

// HasTable reports whether name exists in sqlite_master; a read error is
// returned rather than treated as absent.
func (d *DB) HasTable(name string) (bool, error) {
	if d == nil || d.sql == nil {
		return false, nil
	}
	present, err := d.tables()
	if err != nil {
		return false, err
	}
	return present[name], nil
}

// BookmarkCounts returns how many bookmark rows and distinct scopes this
// repository has (rows, scopes). A missing bookmarks table (old database) or
// a nil handle yields 0, 0; query errors are returned. The table is checked
// through sqlite_master first so real query errors are never mistaken for an
// absent table.
func (d *DB) BookmarkCounts() (rows, scopes int, err error) {
	if d == nil || d.sql == nil || d.repoKey == "" {
		return 0, 0, nil
	}
	ok, err := d.HasTable("bookmarks")
	if err != nil || !ok {
		return 0, 0, err
	}
	qerr := d.sql.QueryRow(`SELECT COUNT(1), COUNT(DISTINCT scope_key) FROM bookmarks WHERE repo_key=?`, d.repoKey).Scan(&rows, &scopes)
	if qerr != nil {
		return 0, 0, qerr
	}
	return rows, scopes, nil
}

// Close closes the database handle.
func (d *DB) Close() error {
	if d == nil || d.sql == nil {
		return nil
	}
	return d.sql.Close()
}

// RepoKey returns the repository identity key (git common dir).
func (d *DB) RepoKey() string { return d.repoKey }

func nowMillis() int64 { return time.Now().UnixMilli() }

func fromMillis(ms int64) time.Time {
	if ms == 0 {
		return time.Time{}
	}
	return time.UnixMilli(ms).UTC()
}

// ---------- identity helpers ----------

// ModePrefix returns the key prefix for a compare mode: three-dot keys are
// isolated from two-dot keys by a "3dot:" prefix.
func ModePrefix(mode git.CompareMode) string {
	if mode == git.CompareThreeDot {
		return "3dot:"
	}
	return ""
}

// ResolvedCommit returns the full commit hash a ref points at, or its raw
// Rev() when it cannot be resolved.
func ResolvedCommit(repo *git.Repository, ref git.Ref) string {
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

// ResolvedHeadKey returns the key for the head end of a non-MR comparison:
// the resolved commit for a ref head, or "WT" when the head is the working
// tree. WT carries no HEAD hash so commits on the work tree do not change the
// key.
func ResolvedHeadKey(repo *git.Repository, head git.Ref) string {
	if head.Rev() != "" {
		return ResolvedCommit(repo, head)
	}
	return "WT"
}

// ReviewIdentity decides whether a comparison is an MR and returns its
// storage key and whether it is an MR. Identity is a branch pair only when
// base and head are different branches (head may be the checked-out branch's
// working tree); a pinned commit on either branch still belongs to that
// branch, so commits, fetches and branch tips advancing never change the key.
// Comparisons within one branch (HEAD~n..HEAD quick picks), detached working
// trees and commit-only refs use a range key.
func ReviewIdentity(repo *git.Repository, mode git.CompareMode, base, head git.Ref, headBranch string) (key string, mr bool) {
	prefix := ModePrefix(mode)
	if feature := MRFeatureBranch(base, head, headBranch); feature != "" {
		return prefix + base.Branch + "..." + feature, true
	}
	baseCommit := ResolvedCommit(repo, base)
	headKey := ResolvedHeadKey(repo, head)
	return prefix + baseCommit + ".." + headKey, false
}

// MRFeatureBranch returns the feature branch when base and head form a
// branch-pair MR, or "" for a range comparison. It looks only at branch names
// and never resolves commits, so display code can classify the range without
// spawning git.
func MRFeatureBranch(base, head git.Ref, headBranch string) string {
	if base.Branch == "" {
		return ""
	}
	feature := head.Branch
	switch {
	case feature != "":
	case head.Commit == "":
		feature = headBranch
	}
	if feature == "" || feature == base.Branch {
		return ""
	}
	return feature
}

// BaselineCommit returns the commit the comparison's baseline is at: the
// resolved base commit for two-dot, or the merge-base of base and head
// for three-dot. Empty when it cannot be resolved.
func BaselineCommit(repo *git.Repository, mode git.CompareMode, base, head git.Ref) string {
	if repo == nil {
		return ""
	}
	from := base.Rev()
	if mode == git.CompareThreeDot {
		if mb, err := repo.MergeBase(from, head.Rev()); err == nil {
			return mb
		}
	}
	if from == "" {
		from = "HEAD"
	}
	return ResolvedCommit(repo, git.Ref{Branch: from})
}

// ---------- scopes and review marks ----------

func (d *DB) ensureScope(tx *sql.Tx, scope, mode, kind, baseCommit string) error {
	_, err := tx.Exec(
		`INSERT INTO scopes(repo_key, scope_key, mode, kind, base_commit, updated_at) VALUES(?,?,?,?,?,?)
		 ON CONFLICT(repo_key, scope_key) DO UPDATE SET mode=CASE WHEN excluded.mode<>'' THEN excluded.mode ELSE mode END,
		   kind=CASE WHEN excluded.kind<>'' THEN excluded.kind ELSE kind END,
		   base_commit=CASE WHEN excluded.base_commit<>'' THEN excluded.base_commit ELSE base_commit END,
		   updated_at=excluded.updated_at`,
		d.repoKey, scope, mode, kind, baseCommit, nowMillis())
	return err
}

// touchScopeTx advances the scope's updated_at for the scope owning comment
// id inside tx, so comment activity (reply, resolve, edit, reattach, delete)
// moves that scope to the top of ListScopes. A missing comment/scope is a
// no-op; the caller reports not-found separately.
func (d *DB) touchScopeTx(tx *sql.Tx, id string) error {
	_, err := tx.Exec(`UPDATE scopes SET updated_at=?
		WHERE repo_key=? AND scope_key=(SELECT scope_key FROM comments WHERE repo_key=? AND id=?)`,
		nowMillis(), d.repoKey, d.repoKey, id)
	return err
}

// ensureScopeDS is the non-transaction variant used by read paths that record
// a scope row lazily.
func (d *DB) ensureScopeDS(scope, mode, kind, baseCommit string) error {
	_, err := d.sql.Exec(
		`INSERT INTO scopes(repo_key, scope_key, mode, kind, base_commit, updated_at) VALUES(?,?,?,?,?,?)
		 ON CONFLICT(repo_key, scope_key) DO UPDATE SET updated_at=excluded.updated_at,
		   base_commit=CASE WHEN excluded.base_commit<>'' THEN excluded.base_commit ELSE base_commit END`,
		d.repoKey, scope, mode, kind, baseCommit, nowMillis())
	return err
}

// MetaBase returns the recorded baseline commit for a scope, or "".
func (d *DB) MetaBase(scope string) string {
	if d == nil || d.sql == nil {
		return ""
	}
	var base string
	if err := d.sql.QueryRow(`SELECT base_commit FROM scopes WHERE repo_key=? AND scope_key=?`, d.repoKey, scope).Scan(&base); err != nil {
		return ""
	}
	return base
}

// RecordBase stores the resolved baseline commit for a scope when it changed.
// It is a single idempotent upsert: updated_at only advances when the base
// commit actually differs, so repeated reloads with the same baseline neither
// need a prior SELECT nor reorder the scope list.
func (d *DB) RecordBase(scope, baseCommit string) {
	if d == nil || d.sql == nil || scope == "" || baseCommit == "" {
		return
	}
	_, _ = d.sql.Exec(
		`INSERT INTO scopes(repo_key, scope_key, mode, kind, base_commit, updated_at) VALUES(?,?,?,?,?,?)
		 ON CONFLICT(repo_key, scope_key) DO UPDATE SET
		   updated_at=CASE WHEN excluded.base_commit<>'' AND excluded.base_commit<>scopes.base_commit
		     THEN excluded.updated_at ELSE scopes.updated_at END,
		   base_commit=CASE WHEN excluded.base_commit<>'' THEN excluded.base_commit ELSE scopes.base_commit END`,
		d.repoKey, scope, "", "", baseCommit, nowMillis())
}

// PathFingerprints computes the "base:head" review-mark fingerprints for
// paths: the base side is the resolved baseline commit (the merge-base for
// three-dot), the head side the head's own rev (empty = working tree). Files
// whose fingerprint matches this value restore their reviewed mark.
func PathFingerprints(repo *git.Repository, baseCommit string, head git.Ref, paths []string) map[string]string {
	out := make(map[string]string, len(paths))
	if repo == nil || len(paths) == 0 {
		return out
	}
	src := repo.Fingerprints(baseCommit, paths)
	dst := src
	if head.Rev() != baseCommit {
		dst = repo.Fingerprints(head.Rev(), paths)
	}
	for _, p := range paths {
		out[p] = src[p] + ":" + dst[p]
	}
	return out
}

// LoadMarks returns the paths marked reviewed for scope whose stored
// fingerprint matches the current one.
func (d *DB) LoadMarks(scope string, files []string, fps map[string]string) map[string]bool {
	out := map[string]bool{}
	if d == nil || d.sql == nil || scope == "" {
		return out
	}
	rows, err := d.sql.Query(`SELECT path, fingerprint FROM marks WHERE repo_key=? AND scope_key=?`, d.repoKey, scope)
	if err != nil {
		_ = err
		return out
	}
	defer rows.Close()
	stored := map[string]string{}
	for rows.Next() {
		var p, fp string
		if err := rows.Scan(&p, &fp); err == nil {
			stored[p] = fp
		}
	}
	for _, p := range files {
		if fp, ok := stored[p]; ok && fp == fps[p] {
			out[p] = true
		}
	}
	return out
}

// StaleMarks returns the stored review-mark paths for scope whose fingerprint
// no longer verifies (the path left files or its fingerprint changed), in
// ascending path order. Unlike LoadMarks it reports read errors instead of
// returning an empty result, so `diffwalk mark prune` can never delete
// still-valid marks because a read failed.
func (d *DB) StaleMarks(scope string, files []string, fps map[string]string) ([]string, error) {
	if d == nil || d.sql == nil || scope == "" {
		return nil, nil
	}
	changed := make(map[string]bool, len(files))
	for _, p := range files {
		changed[p] = true
	}
	rows, err := d.sql.Query(`SELECT path, fingerprint FROM marks WHERE repo_key=? AND scope_key=? ORDER BY path`, d.repoKey, scope)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var p, fp string
		if err := rows.Scan(&p, &fp); err != nil {
			return nil, err
		}
		if changed[p] && fp == fps[p] {
			continue
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// MarkedPaths returns every path with a stored review mark for scope,
// regardless of its current fingerprint or whether it is still a changed
// file. `diffwalk mark clear` uses it to drop stale marks too.
func (d *DB) MarkedPaths(scope string) []string {
	if d == nil || d.sql == nil || scope == "" {
		return nil
	}
	rows, err := d.sql.Query(`SELECT path FROM marks WHERE repo_key=? AND scope_key=? ORDER BY path`, d.repoKey, scope)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err == nil {
			out = append(out, p)
		}
	}
	return out
}

// BookmarkRow is one deleted bookmark row returned by DeleteBookmarks.
type BookmarkRow struct {
	Path      string
	AnchorKey string
}

// LoadBookmarks returns every stored bookmark of scope as path ->
// anchor key -> true. Read errors and a nil/empty scope yield an empty map.
func (d *DB) LoadBookmarks(scope string) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	if d == nil || d.sql == nil || scope == "" {
		return out
	}
	rows, err := d.sql.Query(`SELECT path, anchor_key FROM bookmarks WHERE repo_key=? AND scope_key=?`, d.repoKey, scope)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var path, key string
		if err := rows.Scan(&path, &key); err != nil {
			continue
		}
		byAnchor := out[path]
		if byAnchor == nil {
			byAnchor = map[string]bool{}
			out[path] = byAnchor
		}
		byAnchor[key] = true
	}
	return out
}

// SetBookmark adds (on=true) or removes (on=false) one bookmark of scope,
// keyed by path and anchor key ("n:<new>" / "o:<old>"). Adding ensures the
// scope row exists and records the compare mode, kind and baseline; removing
// a bookmark whose scope is absent is a no-op and never creates a scope.
func (d *DB) SetBookmark(scope, mode, kind, baseCommit, path, anchorKey string, on bool) error {
	if d == nil || d.sql == nil {
		return fmt.Errorf("bookmark store is not available")
	}
	if scope == "" {
		return fmt.Errorf("bookmark needs a scope key")
	}
	if strings.TrimSpace(path) == "" || strings.TrimSpace(anchorKey) == "" {
		return fmt.Errorf("bookmark needs a path and anchor key")
	}
	if !on {
		_, err := d.sql.Exec(`DELETE FROM bookmarks WHERE repo_key=? AND scope_key=? AND path=? AND anchor_key=?`,
			d.repoKey, scope, path, anchorKey)
		return err
	}
	return d.inTx(func(tx *sql.Tx) error {
		if err := d.ensureScope(tx, scope, mode, kind, baseCommit); err != nil {
			return err
		}
		_, err := tx.Exec(`INSERT OR IGNORE INTO bookmarks(repo_key, scope_key, path, anchor_key) VALUES(?,?,?,?)`,
			d.repoKey, scope, path, anchorKey)
		return err
	})
}

// DeleteBookmarks removes every bookmark of scope in one transaction and
// returns the deleted (path, anchor key) rows in path/anchor order, so a
// caller can report exactly what was removed even when a concurrent writer
// added or removed a bookmark between its read and this delete. A missing
// scope removes nothing and is not created; when rows were deleted the
// scope's updated_at is advanced so the scope list reflects the change.
func (d *DB) DeleteBookmarks(scope string) ([]BookmarkRow, error) {
	if d == nil || d.sql == nil {
		return nil, fmt.Errorf("bookmark store is not available")
	}
	if scope == "" {
		return nil, fmt.Errorf("bookmark needs a scope key")
	}
	var removed []BookmarkRow
	err := d.inTx(func(tx *sql.Tx) error {
		rows, err := tx.Query(`SELECT path, anchor_key FROM bookmarks WHERE repo_key=? AND scope_key=? ORDER BY path, anchor_key`, d.repoKey, scope)
		if err != nil {
			return err
		}
		for rows.Next() {
			var r BookmarkRow
			if err := rows.Scan(&r.Path, &r.AnchorKey); err != nil {
				rows.Close()
				return err
			}
			removed = append(removed, r)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return err
		}
		rows.Close()
		if len(removed) == 0 {
			return nil
		}
		if _, err := tx.Exec(`DELETE FROM bookmarks WHERE repo_key=? AND scope_key=?`, d.repoKey, scope); err != nil {
			return err
		}
		_, err = tx.Exec(`UPDATE scopes SET updated_at=? WHERE repo_key=? AND scope_key=?`, nowMillis(), d.repoKey, scope)
		return err
	})
	if err != nil {
		return nil, err
	}
	return removed, nil
}

// DeleteBookmarksByKeys removes the given (path, anchor key) rows of scope in
// one transaction and returns the rows that were actually deleted (a row that
// disappeared concurrently is not reported). An empty rows slice deletes
// nothing and never creates the database; when at least one row was deleted
// the scope's updated_at is advanced.
func (d *DB) DeleteBookmarksByKeys(scope string, rows []BookmarkRow) ([]BookmarkRow, error) {
	if d == nil || d.sql == nil {
		return nil, fmt.Errorf("bookmark store is not available")
	}
	if scope == "" {
		return nil, fmt.Errorf("bookmark needs a scope key")
	}
	if len(rows) == 0 {
		return nil, nil
	}
	removed := make([]BookmarkRow, 0, len(rows))
	err := d.inTx(func(tx *sql.Tx) error {
		for _, r := range rows {
			res, err := tx.Exec(`DELETE FROM bookmarks WHERE repo_key=? AND scope_key=? AND path=? AND anchor_key=?`,
				d.repoKey, scope, r.Path, r.AnchorKey)
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n > 0 {
				removed = append(removed, r)
			}
		}
		if len(removed) == 0 {
			return nil
		}
		_, err := tx.Exec(`UPDATE scopes SET updated_at=? WHERE repo_key=? AND scope_key=?`, nowMillis(), d.repoKey, scope)
		return err
	})
	if err != nil {
		return nil, err
	}
	return removed, nil
}

// SaveMarks persists the mark changes for scope: reviewed paths in files are
// upserted, and paths in removed are deleted. Rows for paths not mentioned
// are left untouched, so a concurrent writer's marks in the same scope are
// never overwritten. baseCommit, when non-empty, is recorded as the scope's
// baseline. It returns an error when the transaction could not be committed.
func (d *DB) SaveMarks(scope, mode, kind, baseCommit string, reviewed map[string]bool, removed []string, files []string, fps map[string]string) error {
	if d == nil || d.sql == nil || scope == "" {
		return fmt.Errorf("mark store is not available")
	}
	tx, err := d.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := d.ensureScope(tx, scope, mode, kind, baseCommit); err != nil {
		return err
	}
	delStmt, err := tx.Prepare(`DELETE FROM marks WHERE repo_key=? AND scope_key=? AND path=?`)
	if err != nil {
		return err
	}
	defer delStmt.Close()
	for _, p := range removed {
		if _, err := delStmt.Exec(d.repoKey, scope, p); err != nil {
			return err
		}
	}
	// Read the scope's current marks so only new or fingerprint-changed
	// reviewed paths are written; re-upserting every reviewed path on each
	// keypress would rewrite the whole reviewed set each time. If reading the
	// snapshot fails, fall back to writing every reviewed path (existing stays
	// empty) instead of aborting the save.
	existing := map[string]string{}
	if rows, qerr := tx.Query(`SELECT path, fingerprint FROM marks WHERE repo_key=? AND scope_key=?`, d.repoKey, scope); qerr == nil {
		complete := true
		for rows.Next() {
			var p, fp string
			if err := rows.Scan(&p, &fp); err != nil {
				complete = false
				break
			}
			existing[p] = fp
		}
		if rows.Err() != nil {
			complete = false
		}
		rows.Close()
		if !complete {
			// A partially read snapshot could wrongly claim a path is
			// unchanged; clear it so every reviewed path is written.
			existing = map[string]string{}
		}
	}
	stmt, err := tx.Prepare(`INSERT INTO marks(repo_key, scope_key, path, fingerprint) VALUES(?,?,?,?)
		ON CONFLICT(repo_key, scope_key, path) DO UPDATE SET fingerprint=excluded.fingerprint`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, p := range files {
		if !reviewed[p] {
			continue
		}
		if oldFP, ok := existing[p]; ok && oldFP == fps[p] {
			continue
		}
		if _, err := stmt.Exec(d.repoKey, scope, p, fps[p]); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ---------- comments ----------

// Thread row scanning.

type commentRow struct {
	id, path, quote, blob      string
	oldLine, newLine           int
	resolved                   bool
	resolvedBy, resolvedSource string
	resolvedAt                 sql.NullInt64
	author, source             string
	createdAt, updatedAt       int64
}

func scanCommentRows(rows *sql.Rows) ([]*comment.Comment, error) {
	var out []*comment.Comment
	for rows.Next() {
		var r commentRow
		var resolved int
		if err := rows.Scan(&r.id, &r.path, &r.oldLine, &r.newLine, &r.quote, &r.blob,
			&resolved, &r.resolvedBy, &r.resolvedSource, &r.resolvedAt,
			&r.author, &r.source, &r.createdAt, &r.updatedAt); err != nil {
			return nil, err
		}
		c := &comment.Comment{
			ID: r.id, Path: r.path, Old: r.oldLine, New: r.newLine, Quote: r.quote, Blob: r.blob,
			Resolved:   resolved != 0,
			ResolvedBy: r.resolvedBy, ResolvedSource: comment.Source(r.resolvedSource),
			Author: r.author, Source: comment.Source(r.source),
			CreatedAt: fromMillis(r.createdAt), UpdatedAt: fromMillis(r.updatedAt),
		}
		if r.resolvedAt.Valid {
			t := fromMillis(r.resolvedAt.Int64)
			c.ResolvedAt = &t
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

const commentColumns = `id, path, old_line, new_line, quote, blob, resolved, resolved_by, resolved_source, resolved_at, author, source, created_at, updated_at`

// LoadComments returns every comment thread stored for scope, keyed by file
// path and comment id, with messages in seq order.
func (d *DB) LoadComments(scope string) map[string]map[string]comment.Comment {
	out := map[string]map[string]comment.Comment{}
	if d == nil || d.sql == nil || scope == "" {
		return out
	}
	// LoadComments keeps its tolerant contract (a failed load yields an
	// empty map); callers that must distinguish a failure from an empty
	// scope use LoadCommentsChecked.
	got, err := d.LoadCommentsChecked(scope)
	if err != nil {
		return out
	}
	return got
}

// LoadCommentsChecked is LoadComments that reports query and scan failures
// instead of returning an empty map, so callers deriving per-comment state
// (e.g. outdated flags) can tell "no comments" from "could not read".
func (d *DB) LoadCommentsChecked(scope string) (map[string]map[string]comment.Comment, error) {
	out := map[string]map[string]comment.Comment{}
	if d == nil || d.sql == nil || scope == "" {
		return out, nil
	}
	rows, err := d.sql.Query(`SELECT `+commentColumns+` FROM comments WHERE repo_key=? AND scope_key=? ORDER BY created_at, id`, d.repoKey, scope)
	if err != nil {
		return out, err
	}
	list, err := scanCommentRows(rows)
	rows.Close()
	if err != nil {
		return out, err
	}
	msgs, err := d.messagesForScope(scope)
	failed := map[string]bool{}
	if err != nil {
		_ = err
		// A batch failure must not drop the threads: degrade to the
		// per-comment lookup, skipping only threads whose messages fail.
		msgs = map[string][]comment.Message{}
		for _, c := range list {
			got, err := d.messages(c.ID)
			if err != nil {
				failed[c.ID] = true
				continue
			}
			msgs[c.ID] = got
		}
	}
	for _, c := range list {
		if failed[c.ID] {
			continue
		}
		c.Messages = msgs[c.ID]
		if out[c.Path] == nil {
			out[c.Path] = map[string]comment.Comment{}
		}
		out[c.Path][c.ID] = *c
	}
	if err != nil {
		// The per-comment fallback recovered what it could; the scope's own
		// rows and messages still load, but a batch message failure is worth
		// reporting as an error so callers do not treat skipped threads as
		// absent.
		return out, err
	}
	return out, nil
}

// messagesForScope loads every message of the comments in scope in one query,
// keyed by comment id with messages in seq order. It replaces the per-comment
// message lookup so loading a range stays constant-query no matter how many
// threads it holds.
func (d *DB) messagesForScope(scope string) (map[string][]comment.Message, error) {
	rows, err := d.sql.Query(`SELECT m.comment_id, m.seq, m.author, m.source, m.body, m.created_at
		FROM messages m JOIN comments c ON c.id = m.comment_id
		WHERE c.repo_key=? AND c.scope_key=?
		ORDER BY m.comment_id, m.seq`, d.repoKey, scope)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]comment.Message{}
	for rows.Next() {
		var id string
		var m comment.Message
		var src string
		var at int64
		if err := rows.Scan(&id, &m.Seq, &m.Author, &src, &m.Body, &at); err != nil {
			return nil, err
		}
		m.Source = comment.Source(src)
		m.CreatedAt = fromMillis(at)
		out[id] = append(out[id], m)
	}
	return out, rows.Err()
}

func (d *DB) messages(commentID string) ([]comment.Message, error) {
	return d.messagesQ(d.sql, commentID)
}

// messagesQ is messages against an explicit querier (*sql.DB or *sql.Tx).
func (d *DB) messagesQ(q querier, commentID string) ([]comment.Message, error) {
	rows, err := q.Query(`SELECT seq, author, source, body, created_at FROM messages WHERE comment_id=? ORDER BY seq`, commentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []comment.Message
	for rows.Next() {
		var m comment.Message
		var src string
		var at int64
		if err := rows.Scan(&m.Seq, &m.Author, &src, &m.Body, &at); err != nil {
			return nil, err
		}
		m.Source = comment.Source(src)
		m.CreatedAt = fromMillis(at)
		out = append(out, m)
	}
	return out, rows.Err()
}

// ErrCommentNotFound is returned when a comment id does not exist in this
// repository.
var ErrCommentNotFound = errors.New("comment not found")

// GetComment loads one comment thread by id, scoped to this repository.
func (d *DB) GetComment(id string) (comment.Comment, error) {
	if d == nil || d.sql == nil {
		return comment.Comment{}, ErrCommentNotFound
	}
	return d.queryComment(d.sql, id)
}

// querier is the shared QueryContext surface of *sql.DB and *sql.Tx, so the
// read-back helper works both outside and inside a transaction.
type querier interface {
	Query(query string, args ...any) (*sql.Rows, error)
}

func (d *DB) queryComment(q querier, id string) (comment.Comment, error) {
	rows, err := q.Query(`SELECT `+commentColumns+` FROM comments WHERE repo_key=? AND id=?`, d.repoKey, id)
	if err != nil {
		return comment.Comment{}, err
	}
	list, err := scanCommentRows(rows)
	rows.Close()
	if err != nil {
		return comment.Comment{}, err
	}
	if len(list) == 0 {
		return comment.Comment{}, ErrCommentNotFound
	}
	msgs, err := d.messagesQ(q, id)
	if err != nil {
		return comment.Comment{}, err
	}
	c := *list[0]
	c.Messages = msgs
	return c, nil
}

// getCommentTx reads one comment inside tx so the batch write and its
// read-back share the same snapshot.
func (d *DB) getCommentTx(tx *sql.Tx, id string) (comment.Comment, error) {
	return d.queryComment(tx, id)
}

// CommentScope returns the scope key of comment id, limited to this
// repository. It returns ErrCommentNotFound when the comment does not exist
// here.
func (d *DB) CommentScope(id string) (string, error) {
	if d == nil || d.sql == nil {
		return "", ErrCommentNotFound
	}
	var scope string
	if err := d.sql.QueryRow(`SELECT scope_key FROM comments WHERE repo_key=? AND id=?`, d.repoKey, id).Scan(&scope); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrCommentNotFound
		}
		return "", err
	}
	return scope, nil
}

// NewComment is the data needed to create a comment thread.
type NewComment struct {
	Scope    string
	Mode     string
	Kind     string
	Base     string
	Path     string
	Old, New int
	Quote    string
	Blob     string
	Body     string
}

// CreateComment inserts a new comment thread with its root message in one
// transaction, retrying on primary-key collision. It returns the created
// thread.
func (d *DB) CreateComment(nc NewComment, actor Actor) (comment.Comment, error) {
	if d == nil || d.sql == nil {
		return comment.Comment{}, errors.New("store not open")
	}
	var created comment.Comment
	for attempt := 0; attempt < 8; attempt++ {
		id := comment.NewID()
		err := d.inTx(func(tx *sql.Tx) error {
			if err := d.ensureScope(tx, nc.Scope, nc.Mode, nc.Kind, nc.Base); err != nil {
				return err
			}
			now := nowMillis()
			if _, err := tx.Exec(`INSERT INTO comments(id, repo_key, scope_key, path, old_line, new_line, quote, blob, resolved, resolved_by, resolved_source, resolved_at, author, source, created_at, updated_at)
				VALUES(?,?,?,?,?,?,?,?,0,'','',NULL,?,?,?,?)`,
				id, d.repoKey, nc.Scope, nc.Path, nc.Old, nc.New, nc.Quote, nc.Blob, actor.Name, string(actor.Source), now, now); err != nil {
				return err
			}
			if _, err := tx.Exec(`INSERT INTO messages(comment_id, seq, author, source, body, created_at) VALUES(?,1,?,?,?,?)`,
				id, actor.Name, string(actor.Source), nc.Body, now); err != nil {
				return err
			}
			created = comment.Comment{
				ID: id, Path: nc.Path, Old: nc.Old, New: nc.New, Quote: nc.Quote, Blob: nc.Blob,
				Author: actor.Name, Source: actor.Source,
				CreatedAt: fromMillis(now), UpdatedAt: fromMillis(now),
				Messages: []comment.Message{{Seq: 1, Author: actor.Name, Source: actor.Source, Body: nc.Body, CreatedAt: fromMillis(now)}},
			}
			return nil
		})
		if err == nil {
			return created, nil
		}
		if !isUniqueConstraint(err) {
			return comment.Comment{}, err
		}
	}
	return comment.Comment{}, errors.New("could not allocate a unique comment id")
}

func isUniqueConstraint(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToUpper(err.Error())
	return strings.Contains(msg, "UNIQUE") || strings.Contains(msg, "PRIMARY KEY")
}

func (d *DB) inTx(fn func(*sql.Tx) error) error {
	tx, err := d.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// UpdateRoot replaces the root message body of id (editing the comment) and
// keeps the resolved state. It returns the updated comment.
func (d *DB) UpdateRoot(id, body string) (comment.Comment, error) {
	var out comment.Comment
	err := d.inTx(func(tx *sql.Tx) error {
		res, err := tx.Exec(`UPDATE comments SET updated_at=? WHERE repo_key=? AND id=?`, nowMillis(), d.repoKey, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrCommentNotFound
		}
		if _, err = tx.Exec(`UPDATE messages SET body=? WHERE comment_id=? AND seq=1`, body, id); err != nil {
			return err
		}
		if err := d.touchScopeTx(tx, id); err != nil {
			return err
		}
		out, err = d.getCommentTx(tx, id)
		return err
	})
	if err != nil {
		return comment.Comment{}, err
	}
	return out, nil
}

// UpdateAnchor updates the anchor (and optionally path) of id, used when a
// comment is reattached to a new line; its messages and id are preserved.
func (d *DB) UpdateAnchor(id, path string, old, new int, quote, blob string) (comment.Comment, error) {
	var out comment.Comment
	err := d.inTx(func(tx *sql.Tx) error {
		res, err := tx.Exec(`UPDATE comments SET path=?, old_line=?, new_line=?, quote=?, blob=?, updated_at=? WHERE repo_key=? AND id=?`,
			path, old, new, quote, blob, nowMillis(), d.repoKey, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrCommentNotFound
		}
		if err := d.touchScopeTx(tx, id); err != nil {
			return err
		}
		out, err = d.getCommentTx(tx, id)
		return err
	})
	if err != nil {
		return comment.Comment{}, err
	}
	return out, nil
}

// AnchorUpdate is one comment reattachment for UpdateAnchors.
type AnchorUpdate struct {
	ID    string
	Path  string
	Old   int
	New   int
	Quote string
	Blob  string
}

// UpdateAnchors applies several anchor updates in one transaction, keeping
// each comment's id, messages and resolved state. A missing or
// foreign-repository id returns a *MissingCommentError naming it and rolls
// the whole batch back, so either every anchor moves or none does. The
// updated comments are read back inside the transaction and returned in the
// updates' order.
func (d *DB) UpdateAnchors(updates []AnchorUpdate) ([]comment.Comment, error) {
	out := make([]comment.Comment, 0, len(updates))
	if len(updates) == 0 {
		return out, nil
	}
	err := d.inTx(func(tx *sql.Tx) error {
		out = out[:0]
		now := nowMillis()
		touched := map[string]bool{}
		for _, u := range updates {
			res, err := tx.Exec(`UPDATE comments SET path=?, old_line=?, new_line=?, quote=?, blob=?, updated_at=? WHERE repo_key=? AND id=?`,
				u.Path, u.Old, u.New, u.Quote, u.Blob, now, d.repoKey, u.ID)
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n == 0 {
				return &MissingCommentError{ID: u.ID}
			}
			var scopeKey string
			if err := tx.QueryRow(`SELECT scope_key FROM comments WHERE repo_key=? AND id=?`, d.repoKey, u.ID).Scan(&scopeKey); err != nil {
				return err
			}
			if !touched[scopeKey] {
				touched[scopeKey] = true
				if err := d.touchScopeTx(tx, u.ID); err != nil {
					return err
				}
			}
			cm, err := d.getCommentTx(tx, u.ID)
			if err != nil {
				return err
			}
			out = append(out, cm)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// MessageNotFoundError reports that a comment thread has no message with the
// requested seq. Count is the thread's current message count and MaxSeq its
// highest seq (equal to Count while seqs are contiguous; higher after a reply
// deletion left gaps).
type MessageNotFoundError struct {
	ID     string
	Seq    int
	Count  int
	MaxSeq int
}

func (e *MessageNotFoundError) Error() string {
	if e.MaxSeq > e.Count {
		return fmt.Sprintf("comment %s has no message %d (thread has %d messages, highest seq %d)", e.ID, e.Seq, e.Count, e.MaxSeq)
	}
	return fmt.Sprintf("comment %s has no message %d (thread has %d messages)", e.ID, e.Seq, e.Count)
}

// UpdateMessage replaces the body of message seq in thread id, keeping its
// author, source, timestamp and seq, and the comment's id, anchor and
// resolved state. It refreshes the comment's updated_at and the scope
// activity time. A missing comment returns ErrCommentNotFound; a seq outside
// the thread's messages returns *MessageNotFoundError.
func (d *DB) UpdateMessage(id string, seq int, body string) (comment.Comment, error) {
	var out comment.Comment
	err := d.inTx(func(tx *sql.Tx) error {
		var exists int
		if err := tx.QueryRow(`SELECT COUNT(1) FROM comments WHERE repo_key=? AND id=?`, d.repoKey, id).Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			return ErrCommentNotFound
		}
		res, err := tx.Exec(`UPDATE messages SET body=? WHERE comment_id=? AND seq=?`, body, id, seq)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			var count, maxSeq int
			if err := tx.QueryRow(`SELECT COUNT(1), COALESCE(MAX(seq),0) FROM messages WHERE comment_id=?`, id).Scan(&count, &maxSeq); err != nil {
				return err
			}
			return &MessageNotFoundError{ID: id, Seq: seq, Count: count, MaxSeq: maxSeq}
		}
		if _, err := tx.Exec(`UPDATE comments SET updated_at=? WHERE repo_key=? AND id=?`, nowMillis(), d.repoKey, id); err != nil {
			return err
		}
		if err := d.touchScopeTx(tx, id); err != nil {
			return err
		}
		out, err = d.getCommentTx(tx, id)
		return err
	})
	if err != nil {
		return comment.Comment{}, err
	}
	return out, nil
}

// RootMessageDeleteError reports an attempt to delete message seq 1 through
// DeleteMessage: the root message can only be removed by deleting the whole
// comment thread.
type RootMessageDeleteError struct {
	ID string
}

func (e *RootMessageDeleteError) Error() string {
	return fmt.Sprintf("comment %s message 1 is the root message; delete the comment instead", e.ID)
}

// DeleteMessage removes reply message seq (seq >= 2) from thread id, keeping
// the root message, every other reply, their authors and timestamps, the
// comment's id, anchor and resolved state. Remaining messages keep their
// original seq (no renumbering). It refreshes the comment's updated_at and the
// scope activity time and returns the remaining thread read back inside the
// transaction. A missing comment returns ErrCommentNotFound, seq <= 1 returns
// *RootMessageDeleteError and a seq past the thread's messages returns
// *MessageNotFoundError.
func (d *DB) DeleteMessage(id string, seq int) (comment.Comment, error) {
	var out comment.Comment
	err := d.inTx(func(tx *sql.Tx) error {
		var exists int
		if err := tx.QueryRow(`SELECT COUNT(1) FROM comments WHERE repo_key=? AND id=?`, d.repoKey, id).Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			return ErrCommentNotFound
		}
		if seq <= 1 {
			return &RootMessageDeleteError{ID: id}
		}
		res, err := tx.Exec(`DELETE FROM messages WHERE comment_id=? AND seq=?`, id, seq)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			var count, maxSeq int
			if err := tx.QueryRow(`SELECT COUNT(1), COALESCE(MAX(seq),0) FROM messages WHERE comment_id=?`, id).Scan(&count, &maxSeq); err != nil {
				return err
			}
			return &MessageNotFoundError{ID: id, Seq: seq, Count: count, MaxSeq: maxSeq}
		}
		if _, err := tx.Exec(`UPDATE comments SET updated_at=? WHERE repo_key=? AND id=?`, nowMillis(), d.repoKey, id); err != nil {
			return err
		}
		if err := d.touchScopeTx(tx, id); err != nil {
			return err
		}
		out, err = d.getCommentTx(tx, id)
		return err
	})
	if err != nil {
		return comment.Comment{}, err
	}
	return out, nil
}

// AddReply appends a reply message to the thread id. resolve/reopen may be
// applied in the same transaction when set to true (one of them). The
// updated thread is read back inside the transaction so a concurrent delete
// cannot turn a committed reply into a not-found error.
func (d *DB) AddReply(id, body string, actor Actor, resolve, reopen bool) (comment.Comment, error) {
	if body == "" {
		return comment.Comment{}, errors.New("empty reply")
	}
	var out comment.Comment
	err := d.inTx(func(tx *sql.Tx) error {
		var maxSeq sql.NullInt64
		if err := tx.QueryRow(`SELECT MAX(seq) FROM messages WHERE comment_id=?`, id).Scan(&maxSeq); err != nil {
			return err
		}
		if !maxSeq.Valid {
			return ErrCommentNotFound
		}
		var exists int
		if err := tx.QueryRow(`SELECT COUNT(1) FROM comments WHERE repo_key=? AND id=?`, d.repoKey, id).Scan(&exists); err != nil {
			return err
		}
		if exists == 0 {
			return ErrCommentNotFound
		}
		now := nowMillis()
		if _, err := tx.Exec(`INSERT INTO messages(comment_id, seq, author, source, body, created_at) VALUES(?,?,?,?,?,?)`,
			id, maxSeq.Int64+1, actor.Name, string(actor.Source), body, now); err != nil {
			return err
		}
		if resolve {
			if _, err := tx.Exec(`UPDATE comments SET resolved=1, resolved_by=?, resolved_source=?, resolved_at=?, updated_at=? WHERE id=?`,
				actor.Name, string(actor.Source), now, now, id); err != nil {
				return err
			}
		} else if reopen {
			if _, err := tx.Exec(`UPDATE comments SET resolved=0, resolved_by='', resolved_source='', resolved_at=NULL, updated_at=? WHERE id=?`, now, id); err != nil {
				return err
			}
		} else if _, err := tx.Exec(`UPDATE comments SET updated_at=? WHERE id=?`, now, id); err != nil {
			return err
		}
		if err := d.touchScopeTx(tx, id); err != nil {
			return err
		}
		var err error
		out, err = d.getCommentTx(tx, id)
		return err
	})
	if err != nil {
		return comment.Comment{}, err
	}
	return out, nil
}

// ReplyInput is one row of a batched reply (DB.AddReplies).
type ReplyInput struct {
	ID      string
	Body    string
	Resolve bool
	Reopen  bool
}

// AddReplies appends one reply per input, in order, inside a single
// transaction. Repeated ids are allowed and each row gets the next seq. When
// any id is missing from this repository the whole batch rolls back with a
// *MissingCommentError naming it, so no partial replies are left. The updated
// comments are read back inside the transaction.
func (d *DB) AddReplies(inputs []ReplyInput, actor Actor) ([]comment.Comment, error) {
	out := make([]comment.Comment, 0, len(inputs))
	if len(inputs) == 0 {
		return out, nil
	}
	for _, in := range inputs {
		if in.Body == "" {
			return nil, errors.New("empty reply")
		}
	}
	err := d.inTx(func(tx *sql.Tx) error {
		out = out[:0]
		for _, in := range inputs {
			var maxSeq sql.NullInt64
			if err := tx.QueryRow(`SELECT MAX(seq) FROM messages WHERE comment_id=?`, in.ID).Scan(&maxSeq); err != nil {
				return err
			}
			if !maxSeq.Valid {
				return &MissingCommentError{ID: in.ID}
			}
			var exists int
			if err := tx.QueryRow(`SELECT COUNT(1) FROM comments WHERE repo_key=? AND id=?`, d.repoKey, in.ID).Scan(&exists); err != nil {
				return err
			}
			if exists == 0 {
				return &MissingCommentError{ID: in.ID}
			}
			now := nowMillis()
			if _, err := tx.Exec(`INSERT INTO messages(comment_id, seq, author, source, body, created_at) VALUES(?,?,?,?,?,?)`,
				in.ID, maxSeq.Int64+1, actor.Name, string(actor.Source), in.Body, now); err != nil {
				return err
			}
			if in.Resolve {
				if _, err := tx.Exec(`UPDATE comments SET resolved=1, resolved_by=?, resolved_source=?, resolved_at=?, updated_at=? WHERE repo_key=? AND id=?`,
					actor.Name, string(actor.Source), now, now, d.repoKey, in.ID); err != nil {
					return err
				}
			} else if in.Reopen {
				if _, err := tx.Exec(`UPDATE comments SET resolved=0, resolved_by='', resolved_source='', resolved_at=NULL, updated_at=? WHERE repo_key=? AND id=?`, now, d.repoKey, in.ID); err != nil {
					return err
				}
			} else if _, err := tx.Exec(`UPDATE comments SET updated_at=? WHERE repo_key=? AND id=?`, now, d.repoKey, in.ID); err != nil {
				return err
			}
			if err := d.touchScopeTx(tx, in.ID); err != nil {
				return err
			}
			cm, err := d.getCommentTx(tx, in.ID)
			if err != nil {
				return err
			}
			out = append(out, cm)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// MessageEdit is one row of a batched message edit (DB.EditMessages).
type MessageEdit struct {
	ID   string
	Seq  int
	Body string
}

// EditMessages replaces the body of each (ID, Seq) message inside a single
// transaction, keeping the author, source, timestamp, seq and the comment's
// id, anchor and resolved state; each touched comment's updated_at and its
// scope activity time are refreshed once. A missing comment returns a
// *MissingCommentError and a seq outside the thread returns a
// *MessageNotFoundError; either rolls the whole batch back so no partial
// edits are left. The updated comments are read back inside the transaction.
func (d *DB) EditMessages(edits []MessageEdit) ([]comment.Comment, error) {
	out := make([]comment.Comment, 0, len(edits))
	if len(edits) == 0 {
		return out, nil
	}
	for _, e := range edits {
		if e.Body == "" {
			return nil, errors.New("empty message body")
		}
		if e.Seq < 1 {
			return nil, errors.New("message seq must be positive")
		}
	}
	err := d.inTx(func(tx *sql.Tx) error {
		out = out[:0]
		touched := map[string]bool{}
		now := nowMillis()
		for _, e := range edits {
			var exists int
			if err := tx.QueryRow(`SELECT COUNT(1) FROM comments WHERE repo_key=? AND id=?`, d.repoKey, e.ID).Scan(&exists); err != nil {
				return err
			}
			if exists == 0 {
				return &MissingCommentError{ID: e.ID}
			}
			res, err := tx.Exec(`UPDATE messages SET body=? WHERE comment_id=? AND seq=?`, e.Body, e.ID, e.Seq)
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n == 0 {
				var count, maxSeq int
				if err := tx.QueryRow(`SELECT COUNT(1), COALESCE(MAX(seq),0) FROM messages WHERE comment_id=?`, e.ID).Scan(&count, &maxSeq); err != nil {
					return err
				}
				return &MessageNotFoundError{ID: e.ID, Seq: e.Seq, Count: count, MaxSeq: maxSeq}
			}
			if _, err := tx.Exec(`UPDATE comments SET updated_at=? WHERE repo_key=? AND id=?`, now, d.repoKey, e.ID); err != nil {
				return err
			}
			var scopeKey string
			if err := tx.QueryRow(`SELECT scope_key FROM comments WHERE repo_key=? AND id=?`, d.repoKey, e.ID).Scan(&scopeKey); err != nil {
				return err
			}
			if !touched[scopeKey] {
				touched[scopeKey] = true
				if err := d.touchScopeTx(tx, e.ID); err != nil {
					return err
				}
			}
			cm, err := d.getCommentTx(tx, e.ID)
			if err != nil {
				return err
			}
			out = append(out, cm)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// MissingCommentError reports which id was missing when a batch comment
// operation rolled back because one id does not exist in this repository.
type MissingCommentError struct {
	ID string
}

func (e *MissingCommentError) Error() string {
	return "comment " + e.ID + " not found"
}

// Unwrap makes errors.Is(err, ErrCommentNotFound) hold for a missing id.
func (e *MissingCommentError) Unwrap() error { return ErrCommentNotFound }

// ResolveInput is one row of a batch resolve/reopen: the target comment and
// its desired resolved state (true resolves, false reopens).
type ResolveInput struct {
	ID       string
	Resolved bool
}

// SetResolvedEach applies the per-row resolved state in input order inside a
// single transaction, using the same updated rows as SetResolvedMany. A
// missing or foreign-repository id returns a *MissingCommentError naming it
// and rolls the whole batch back, so either every row applies or none do. The
// updated comments and their scope keys are read back inside the transaction
// in input order.
func (d *DB) SetResolvedEach(inputs []ResolveInput, actor Actor) ([]comment.Comment, []string, error) {
	out := make([]comment.Comment, 0, len(inputs))
	scopes := make([]string, 0, len(inputs))
	if len(inputs) == 0 {
		return out, scopes, nil
	}
	err := d.inTx(func(tx *sql.Tx) error {
		out = out[:0]
		scopes = scopes[:0]
		now := nowMillis()
		for _, in := range inputs {
			var res sql.Result
			var err error
			if in.Resolved {
				res, err = tx.Exec(`UPDATE comments SET resolved=1, resolved_by=?, resolved_source=?, resolved_at=?, updated_at=? WHERE repo_key=? AND id=?`,
					actor.Name, string(actor.Source), now, now, d.repoKey, in.ID)
			} else {
				res, err = tx.Exec(`UPDATE comments SET resolved=0, resolved_by='', resolved_source='', resolved_at=NULL, updated_at=? WHERE repo_key=? AND id=?`,
					now, d.repoKey, in.ID)
			}
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n == 0 {
				return &MissingCommentError{ID: in.ID}
			}
			var scopeKey string
			if err := tx.QueryRow(`SELECT scope_key FROM comments WHERE repo_key=? AND id=?`, d.repoKey, in.ID).Scan(&scopeKey); err != nil {
				return &MissingCommentError{ID: in.ID}
			}
			if err := d.touchScopeTx(tx, in.ID); err != nil {
				return err
			}
			cm, err := d.getCommentTx(tx, in.ID)
			if err != nil {
				return err
			}
			out = append(out, cm)
			scopes = append(scopes, scopeKey)
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return out, scopes, nil
}

// SetResolvedMany marks every id resolved (recording actor and time) or
// reopened (clearing the resolver fields) in one transaction. A missing or
// foreign-repository id returns a *MissingCommentError naming it and rolls the
// whole batch back, so either all ids change or none do. The updated comments
// are read back inside the transaction, so a concurrent delete cannot turn a
// committed batch into an error.
func (d *DB) SetResolvedMany(ids []string, resolved bool, actor Actor) ([]comment.Comment, error) {
	out := make([]comment.Comment, 0, len(ids))
	if len(ids) == 0 {
		return out, nil
	}
	err := d.inTx(func(tx *sql.Tx) error {
		out = out[:0]
		now := nowMillis()
		for _, id := range ids {
			var res sql.Result
			var err error
			if resolved {
				res, err = tx.Exec(`UPDATE comments SET resolved=1, resolved_by=?, resolved_source=?, resolved_at=?, updated_at=? WHERE repo_key=? AND id=?`,
					actor.Name, string(actor.Source), now, now, d.repoKey, id)
			} else {
				res, err = tx.Exec(`UPDATE comments SET resolved=0, resolved_by='', resolved_source='', resolved_at=NULL, updated_at=? WHERE repo_key=? AND id=?`,
					now, d.repoKey, id)
			}
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n == 0 {
				return &MissingCommentError{ID: id}
			}
			if err := d.touchScopeTx(tx, id); err != nil {
				return err
			}
			cm, err := d.getCommentTx(tx, id)
			if err != nil {
				return err
			}
			out = append(out, cm)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// SetResolved marks id resolved (recording actor and time) or reopened
// (clearing the resolver fields).
func (d *DB) SetResolved(id string, resolved bool, actor Actor) (comment.Comment, error) {
	var out comment.Comment
	err := d.inTx(func(tx *sql.Tx) error {
		var res sql.Result
		var err error
		now := nowMillis()
		if resolved {
			res, err = tx.Exec(`UPDATE comments SET resolved=1, resolved_by=?, resolved_source=?, resolved_at=?, updated_at=? WHERE repo_key=? AND id=?`,
				actor.Name, string(actor.Source), now, now, d.repoKey, id)
		} else {
			res, err = tx.Exec(`UPDATE comments SET resolved=0, resolved_by='', resolved_source='', resolved_at=NULL, updated_at=? WHERE repo_key=? AND id=?`,
				now, d.repoKey, id)
		}
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrCommentNotFound
		}
		if err := d.touchScopeTx(tx, id); err != nil {
			return err
		}
		out, err = d.getCommentTx(tx, id)
		return err
	})
	if err != nil {
		return comment.Comment{}, err
	}
	return out, nil
}

// MessageDelete is one row of a batch delete: Seq 0 deletes the whole
// thread, Seq >= 2 deletes that reply message (the root message cannot be
// deleted on its own).
type MessageDelete struct {
	ID  string
	Seq int
}

// DeleteMessages applies deletes in input order inside a single transaction.
// Seq 0 removes the whole comment thread and its messages; Seq >= 2 removes
// just that reply message, keeping the root message, the other replies, the
// anchor and the resolved state. A missing comment returns a
// *MissingCommentError, seq 1 returns a *RootMessageDeleteError and a seq past
// the thread's messages returns a *MessageNotFoundError; any error rolls the
// whole batch back so no partial deletes are left. It returns the comment
// snapshots in input order (for a thread delete, the thread as it was before
// deletion). Each touched comment refreshes updated_at and its scope activity
// time.
func (d *DB) DeleteMessages(deletes []MessageDelete) ([]comment.Comment, []string, error) {
	out := make([]comment.Comment, 0, len(deletes))
	scopes := make([]string, 0, len(deletes))
	if len(deletes) == 0 {
		return out, scopes, nil
	}
	err := d.inTx(func(tx *sql.Tx) error {
		out = out[:0]
		scopes = scopes[:0]
		now := nowMillis()
		touched := map[string]bool{}
		for _, del := range deletes {
			cm, err := d.getCommentTx(tx, del.ID)
			if err != nil {
				if errors.Is(err, ErrCommentNotFound) {
					return &MissingCommentError{ID: del.ID}
				}
				return err
			}
			var scopeKey string
			if err := tx.QueryRow(`SELECT scope_key FROM comments WHERE repo_key=? AND id=?`, d.repoKey, del.ID).Scan(&scopeKey); err != nil {
				return &MissingCommentError{ID: del.ID}
			}
			if del.Seq == 0 {
				// Touch the scope before deleting the comment row: touchScopeTx
				// resolves the scope through the comment row, which no longer
				// exists afterwards.
				if !touched[scopeKey] {
					touched[scopeKey] = true
					if err := d.touchScopeTx(tx, del.ID); err != nil {
						return err
					}
				}
				if _, err := tx.Exec(`DELETE FROM messages WHERE comment_id=?`, del.ID); err != nil {
					return err
				}
				if _, err := tx.Exec(`DELETE FROM comments WHERE repo_key=? AND id=?`, d.repoKey, del.ID); err != nil {
					return err
				}
				out = append(out, cm)
				scopes = append(scopes, scopeKey)
				continue
			}
			if del.Seq <= 1 {
				return &RootMessageDeleteError{ID: del.ID}
			}
			r, err := tx.Exec(`DELETE FROM messages WHERE comment_id=? AND seq=?`, del.ID, del.Seq)
			if err != nil {
				return err
			}
			if n, _ := r.RowsAffected(); n == 0 {
				var count, maxSeq int
				if err := tx.QueryRow(`SELECT COUNT(1), COALESCE(MAX(seq),0) FROM messages WHERE comment_id=?`, del.ID).Scan(&count, &maxSeq); err != nil {
					return err
				}
				return &MessageNotFoundError{ID: del.ID, Seq: del.Seq, Count: count, MaxSeq: maxSeq}
			}
			if _, err := tx.Exec(`UPDATE comments SET updated_at=? WHERE repo_key=? AND id=?`, now, d.repoKey, del.ID); err != nil {
				return err
			}
			if !touched[scopeKey] {
				touched[scopeKey] = true
				if err := d.touchScopeTx(tx, del.ID); err != nil {
					return err
				}
			}
			updatedCM, err := d.getCommentTx(tx, del.ID)
			if err != nil {
				return err
			}
			out = append(out, updatedCM)
			scopes = append(scopes, scopeKey)
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return out, scopes, nil
}

// DeleteComment removes the comment thread and all its messages.
func (d *DB) DeleteComment(id string) error {
	return d.inTx(func(tx *sql.Tx) error {
		if err := d.touchScopeTx(tx, id); err != nil {
			return err
		}
		res, err := tx.Exec(`DELETE FROM comments WHERE repo_key=? AND id=?`, d.repoKey, id)
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return ErrCommentNotFound
		}
		return nil
	})
}

// DeleteCommentsMany removes every comment thread in ids (and its messages)
// in one transaction. A missing or foreign-repository id returns a
// *MissingCommentError naming it and rolls the whole batch back, so either
// all threads are deleted or none are. The deleted comments are read back
// inside the transaction in input order.
func (d *DB) DeleteCommentsMany(ids []string) ([]comment.Comment, []string, error) {
	if len(ids) == 0 {
		return []comment.Comment{}, []string{}, nil
	}
	uniq := make([]string, 0, len(ids))
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		uniq = append(uniq, id)
	}
	out := make([]comment.Comment, 0, len(uniq))
	scopes := make([]string, 0, len(uniq))
	err := d.inTx(func(tx *sql.Tx) error {
		out = out[:0]
		scopes = scopes[:0]
		for _, id := range uniq {
			cm, err := d.getCommentTx(tx, id)
			if err != nil {
				if errors.Is(err, ErrCommentNotFound) {
					return &MissingCommentError{ID: id}
				}
				return err
			}
			var scope string
			if err := tx.QueryRow(`SELECT scope_key FROM comments WHERE repo_key=? AND id=?`, d.repoKey, id).Scan(&scope); err != nil {
				return &MissingCommentError{ID: id}
			}
			if err := d.touchScopeTx(tx, id); err != nil {
				return err
			}
			res, err := tx.Exec(`DELETE FROM comments WHERE repo_key=? AND id=?`, d.repoKey, id)
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n == 0 {
				return &MissingCommentError{ID: id}
			}
			// Drop the messages explicitly as well as relying on the
			// foreign key cascade, so a connection without foreign_keys
			// enforcement never leaves orphan rows.
			if _, err := tx.Exec(`DELETE FROM messages WHERE comment_id=?`, id); err != nil {
				return err
			}
			out = append(out, cm)
			scopes = append(scopes, scope)
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return out, scopes, nil
}

// ScopeInfo describes one stored scope for the CLI list/diagnostics.
type ScopeInfo struct {
	Key        string
	Mode       string
	Kind       string
	BaseCommit string
	UpdatedAt  time.Time
	Comments   int
	Bookmarks  int
	Marks      int
}

// ListScopes returns every scope stored for this repository.
func (d *DB) ListScopes() []ScopeInfo {
	var out []ScopeInfo
	if d == nil || d.sql == nil {
		return out
	}
	rows, err := d.sql.Query(`SELECT s.scope_key, s.mode, s.kind, s.base_commit, s.updated_at,
		(SELECT COUNT(1) FROM comments c WHERE c.repo_key=s.repo_key AND c.scope_key=s.scope_key),
		(SELECT COUNT(1) FROM bookmarks b WHERE b.repo_key=s.repo_key AND b.scope_key=s.scope_key),
		(SELECT COUNT(1) FROM marks m WHERE m.repo_key=s.repo_key AND m.scope_key=s.scope_key)
		FROM scopes s WHERE s.repo_key=? ORDER BY s.updated_at DESC, s.scope_key ASC`, d.repoKey)
	if err != nil {
		// An older database may lack the bookmarks/marks tables; fall back to
		// the comment-only query so read-only listings still see the scopes.
		rows, err = d.sql.Query(`SELECT s.scope_key, s.mode, s.kind, s.base_commit, s.updated_at,
			(SELECT COUNT(1) FROM comments c WHERE c.repo_key=s.repo_key AND c.scope_key=s.scope_key)
			FROM scopes s WHERE s.repo_key=? ORDER BY s.updated_at DESC, s.scope_key ASC`, d.repoKey)
		if err != nil {
			return out
		}
		defer rows.Close()
		for rows.Next() {
			var si ScopeInfo
			var at int64
			if err := rows.Scan(&si.Key, &si.Mode, &si.Kind, &si.BaseCommit, &at, &si.Comments); err == nil {
				si.UpdatedAt = fromMillis(at)
				out = append(out, si)
			}
		}
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var si ScopeInfo
		var at int64
		if err := rows.Scan(&si.Key, &si.Mode, &si.Kind, &si.BaseCommit, &at, &si.Comments, &si.Bookmarks, &si.Marks); err == nil {
			si.UpdatedAt = fromMillis(at)
			out = append(out, si)
		}
	}
	return out
}

// DeleteScopes removes every scope row in keys for this repository together
// with its marks, comments and messages in one transaction. It does not
// inspect comment counts: callers that must only remove empty scopes (such as
// `comment scopes --prune`) enforce that before calling. Keys that are not
// stored here (or are empty) are ignored, and the returned count reports how
// many scope rows were actually removed.
func (d *DB) DeleteScopes(keys []string) (int, error) {
	if d == nil || d.sql == nil || len(keys) == 0 {
		return 0, nil
	}
	uniq := make([]string, 0, len(keys))
	seen := make(map[string]bool, len(keys))
	for _, k := range keys {
		if k == "" || seen[k] {
			continue
		}
		seen[k] = true
		uniq = append(uniq, k)
	}
	removed := 0
	err := d.inTx(func(tx *sql.Tx) error {
		for _, k := range uniq {
			// Delete children explicitly instead of relying on the foreign
			// key cascade so a connection without enforcement never leaves
			// orphan rows behind.
			if _, err := tx.Exec(`DELETE FROM messages WHERE comment_id IN
				(SELECT id FROM comments WHERE repo_key=? AND scope_key=?)`, d.repoKey, k); err != nil {
				return err
			}
			if _, err := tx.Exec(`DELETE FROM comments WHERE repo_key=? AND scope_key=?`, d.repoKey, k); err != nil {
				return err
			}
			if _, err := tx.Exec(`DELETE FROM marks WHERE repo_key=? AND scope_key=?`, d.repoKey, k); err != nil {
				return err
			}
			if _, err := tx.Exec(`DELETE FROM bookmarks WHERE repo_key=? AND scope_key=?`, d.repoKey, k); err != nil {
				return err
			}
			res, err := tx.Exec(`DELETE FROM scopes WHERE repo_key=? AND scope_key=?`, d.repoKey, k)
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n > 0 {
				removed += int(n)
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return removed, nil
}
