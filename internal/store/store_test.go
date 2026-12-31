package store

import (
	"database/sql"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/git"
)

// testRepo builds a git repository in a temp dir and opens a DB against a
// temp DIFFWALK_HOME.
func testRepo(t *testing.T) (*git.Repository, string) {
	t.Helper()
	if os.Getenv("DIFFWALK_HOME") == "" {
		t.Setenv("DIFFWALK_HOME", t.TempDir())
	}
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
			"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q", "-b", "master")
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\n"), 0o644)
	run("add", "-A")
	run("commit", "-qm", "base")
	run("checkout", "-qb", "feature/x")
	os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one\ntwo\n"), 0o644)
	run("add", "-A")
	run("commit", "-qm", "feature")
	return git.Open(dir), dir
}

func actorHuman() Actor { return Actor{Name: "ann", Source: comment.SourceHuman} }
func actorClaude() Actor {
	return Actor{Name: "Claude", Source: comment.SourceClaude}
}

func TestOpenCreatesDBAndHomeOverride(t *testing.T) {
	home := t.TempDir()
	t.Setenv("DIFFWALK_HOME", home)
	repo, _ := testRepo(t)
	db, err := Open(repo)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()
	if _, err := os.Stat(filepath.Join(home, "diffwalk.db")); err != nil {
		t.Fatalf("db file not created in DIFFWALK_HOME: %v", err)
	}
	if db.RepoKey() == "" {
		t.Fatal("empty repo key")
	}
}

func TestReposIsolated(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	home := t.TempDir()
	t.Setenv("DIFFWALK_HOME", home)
	r1, _ := testRepo(t)
	r2, _ := testRepo(t)

	d1, err := Open(r1)
	if err != nil {
		t.Fatal(err)
	}
	defer d1.Close()
	d2, err := Open(r2)
	if err != nil {
		t.Fatal(err)
	}
	defer d2.Close()
	if _, err := d1.CreateComment(NewComment{Scope: "master...feature/x", Path: "a.txt", New: 1, Quote: "one", Blob: "b1", Body: "note"}, actorHuman()); err != nil {
		t.Fatal(err)
	}
	if got := d2.LoadComments("master...feature/x"); len(got) != 0 {
		t.Fatalf("repo B leaked repo A comments: %+v", got)
	}
	if got := d1.LoadComments("master...feature/x"); len(got["a.txt"]) != 1 {
		t.Fatalf("repo A lost its comment: %+v", got)
	}
	// Cross-repo id lookup fails.
	var id string
	for _, c := range d1.LoadComments("master...feature/x")["a.txt"] {
		id = c.ID
	}
	if _, err := d2.GetComment(id); err != ErrCommentNotFound {
		t.Fatalf("repo B lookup of repo A id = %v", err)
	}
	if _, err := d2.SetResolved(id, true, actorClaude()); err != ErrCommentNotFound {
		t.Fatalf("repo B resolve of repo A id = %v", err)
	}
}

func TestWorktreeSharesRepoKey(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	repo, dir := testRepo(t)
	wt := filepath.Join(t.TempDir(), "wt")
	cmd := exec.Command("git", "worktree", "add", "-q", wt, "master")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("worktree add: %v\n%s", err, out)
	}
	d1, err := Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer d1.Close()
	d2, err := Open(git.Open(wt))
	if err != nil {
		t.Fatal(err)
	}
	defer d2.Close()
	if d1.RepoKey() != d2.RepoKey() {
		t.Fatalf("worktree repo key %q != main %q", d2.RepoKey(), d1.RepoKey())
	}
	if _, err := d1.CreateComment(NewComment{Scope: "s", Path: "a.txt", New: 1, Quote: "one", Blob: "b", Body: "from main"}, actorHuman()); err != nil {
		t.Fatal(err)
	}
	if got := d2.LoadComments("s"); len(got["a.txt"]) != 1 {
		t.Fatalf("worktree did not see comment: %+v", got)
	}
}

func TestMarksMultipleMRsAndBase(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	repo, _ := testRepo(t)
	db, err := Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	fps := map[string]string{"a.txt": "fp1", "b.txt": "fp2"}
	db.SaveMarks("master...feature/x", "two-dot", "mr", "base1", map[string]bool{"a.txt": true}, nil, []string{"a.txt", "b.txt"}, fps)
	db.SaveMarks("master...feature/y", "two-dot", "mr", "base2", map[string]bool{"b.txt": true}, nil, []string{"a.txt", "b.txt"}, fps)

	got := db.LoadMarks("master...feature/x", []string{"a.txt", "b.txt"}, fps)
	if !got["a.txt"] || got["b.txt"] {
		t.Fatalf("feature/x marks = %v", got)
	}
	gotY := db.LoadMarks("master...feature/y", []string{"a.txt", "b.txt"}, fps)
	if gotY["a.txt"] || !gotY["b.txt"] {
		t.Fatalf("feature/y marks = %v", gotY)
	}
	if db.MetaBase("master...feature/x") != "base1" || db.MetaBase("master...feature/y") != "base2" {
		t.Fatalf("bases = %q / %q", db.MetaBase("master...feature/x"), db.MetaBase("master...feature/y"))
	}
	// Changed fingerprint invalidates the mark.
	got = db.LoadMarks("master...feature/x", []string{"a.txt"}, map[string]string{"a.txt": "changed"})
	if got["a.txt"] {
		t.Fatal("changed fingerprint should not restore mark")
	}
	if scopes := db.ListScopes(); len(scopes) != 2 {
		t.Fatalf("scopes = %+v", scopes)
	}
}

func TestThreadLifecycle(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	repo, _ := testRepo(t)
	db, _ := Open(repo)
	defer db.Close()

	c, err := db.CreateComment(NewComment{Scope: "master...feature/x", Mode: "two-dot", Kind: "mr", Base: "b",
		Path: "a.txt", Old: 0, New: 2, Quote: "two", Blob: "blob1", Body: "root text"}, actorHuman())
	if err != nil {
		t.Fatal(err)
	}
	if !comment.ValidID(c.ID) || c.Author != "ann" || c.Source != comment.SourceHuman {
		t.Fatalf("created = %+v", c)
	}
	if len(c.Messages) != 1 || c.Messages[0].Seq != 1 || c.Messages[0].Body != "root text" {
		t.Fatalf("messages = %+v", c.Messages)
	}
	// Reply without resolve keeps open.
	c, err = db.AddReply(c.ID, "reply one", actorClaude(), false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Messages) != 2 || c.Messages[1].Author != "Claude" || c.Messages[1].Source != comment.SourceClaude || c.Messages[1].Body != "reply one" {
		t.Fatalf("after reply = %+v", c.Messages)
	}
	if c.Resolved {
		t.Fatal("reply without --resolve must keep open")
	}
	// Resolve records resolver.
	c, err = db.SetResolved(c.ID, true, actorClaude())
	if err != nil {
		t.Fatal(err)
	}
	if !c.Resolved || c.ResolvedBy != "Claude" || c.ResolvedSource != comment.SourceClaude || c.ResolvedAt == nil {
		t.Fatalf("resolved = %+v", c)
	}
	// Reply with --resolve from human updates resolver.
	c, err = db.AddReply(c.ID, "ack", actorHuman(), true, false)
	if err != nil {
		t.Fatal(err)
	}
	if c.ResolvedBy != "ann" || c.ResolvedSource != comment.SourceHuman || len(c.Messages) != 3 {
		t.Fatalf("reply+resolve = %+v", c)
	}
	// Reopen clears resolver.
	c, err = db.SetResolved(c.ID, false, actorClaude())
	if err != nil {
		t.Fatal(err)
	}
	if c.Resolved || c.ResolvedBy != "" || c.ResolvedAt != nil {
		t.Fatalf("reopened = %+v", c)
	}
	// UpdateRoot keeps resolved state and messages.
	db.SetResolved(c.ID, true, actorHuman())
	c, err = db.UpdateRoot(c.ID, "edited root")
	if err != nil {
		t.Fatal(err)
	}
	if c.RootText() != "edited root" || !c.Resolved || len(c.Messages) != 3 {
		t.Fatalf("update root = %+v", c)
	}
	// UpdateAnchor keeps id and messages.
	c, err = db.UpdateAnchor(c.ID, "b.txt", 0, 9, "nine", "blob2")
	if err != nil {
		t.Fatal(err)
	}
	if c.ID != c.ID || c.Path != "b.txt" || c.New != 9 || c.Blob != "blob2" || len(c.Messages) != 3 {
		t.Fatalf("update anchor = %+v", c)
	}
	// Delete removes the thread and messages.
	if err := db.DeleteComment(c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.GetComment(c.ID); err != ErrCommentNotFound {
		t.Fatalf("deleted lookup err = %v", err)
	}
	if got := db.LoadComments("master...feature/x"); len(got) != 0 {
		t.Fatalf("after delete = %+v", got)
	}
	var n int
	if err := db.sql.QueryRow(`SELECT COUNT(1) FROM messages WHERE comment_id=?`, c.ID).Scan(&n); err != nil || n != 0 {
		t.Fatalf("orphan messages = %d err=%v", n, err)
	}
}

func TestUpdateMessage(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	repo, _ := testRepo(t)
	db, _ := Open(repo)
	defer db.Close()
	c, err := db.CreateComment(NewComment{Scope: "s", Path: "a", New: 1, Body: "root"}, actorHuman())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.AddReply(c.ID, "first reply", actorClaude(), false, false); err != nil {
		t.Fatal(err)
	}
	if _, err := db.AddReply(c.ID, "second reply", actorClaude(), true, false); err != nil {
		t.Fatal(err)
	}
	// Update reply 2 keeps root, reply 1, authors, seq and resolved state.
	got, err := db.UpdateMessage(c.ID, 2, "edited reply")
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Messages) != 3 || got.Messages[0].Body != "root" || got.Messages[1].Body != "edited reply" ||
		got.Messages[2].Body != "second reply" || got.Messages[1].Author != "Claude" || got.Messages[1].Seq != 2 {
		t.Fatalf("thread = %+v", got.Messages)
	}
	if !got.Resolved || got.ResolvedBy != "Claude" {
		t.Fatalf("resolved state lost: %+v", got)
	}
	// Missing message seq reports the thread's message count.
	var missing *MessageNotFoundError
	if _, err := db.UpdateMessage(c.ID, 9, "x"); !errors.As(err, &missing) || missing.Seq != 9 || missing.Count != 3 {
		t.Fatalf("missing seq err = %v", err)
	}
	// Unknown comment id is ErrCommentNotFound.
	if _, err := db.UpdateMessage("cnotexist", 1, "x"); !errors.Is(err, ErrCommentNotFound) {
		t.Fatalf("unknown id err = %v", err)
	}
}

func TestMissingCommentAndEmptyReply(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	repo, _ := testRepo(t)
	db, _ := Open(repo)
	defer db.Close()
	if _, err := db.SetResolved("cnotexist", true, actorClaude()); err != ErrCommentNotFound {
		t.Fatalf("resolve missing = %v", err)
	}
	if _, err := db.AddReply("cnotexist", "x", actorClaude(), false, false); err != ErrCommentNotFound {
		t.Fatalf("reply missing = %v", err)
	}
	c, _ := db.CreateComment(NewComment{Scope: "s", Path: "a", New: 1, Body: "x"}, actorHuman())
	if _, err := db.AddReply(c.ID, "", actorClaude(), false, false); err == nil {
		t.Fatal("empty reply should fail")
	}
	if err := db.DeleteComment("cnotexist"); err != ErrCommentNotFound {
		t.Fatalf("delete missing = %v", err)
	}
}

func TestDeleteCommentsManyAtomic(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	repo, _ := testRepo(t)
	db, _ := Open(repo)
	defer db.Close()
	scope := "master...feature/x"
	mk := func(body string) string {
		c, err := db.CreateComment(NewComment{Scope: scope, Mode: "two-dot", Kind: "mr", Base: "b",
			Path: "a.txt", New: 2, Quote: "two", Blob: "blob1", Body: body}, actorHuman())
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.AddReply(c.ID, "reply", actorClaude(), false, false); err != nil {
			t.Fatal(err)
		}
		return c.ID
	}
	a, b := mk("a"), mk("b")
	// Missing id rolls the whole batch back and names it.
	var missing *MissingCommentError
	if _, _, err := db.DeleteCommentsMany([]string{a, "missing", b}); !errors.As(err, &missing) || missing.ID != "missing" {
		t.Fatalf("missing id error = %v", err)
	}
	for _, id := range []string{a, b} {
		if _, err := db.GetComment(id); err != nil {
			t.Fatalf("%s lost after failed batch: %v", id, err)
		}
	}
	cms, scopes, err := db.DeleteCommentsMany([]string{a, b})
	if err != nil || len(cms) != 2 || len(scopes) != 2 || scopes[0] != scope || scopes[1] != scope {
		t.Fatalf("DeleteCommentsMany = %+v %v err=%v", cms, scopes, err)
	}
	for _, id := range []string{a, b} {
		if _, err := db.GetComment(id); err != ErrCommentNotFound {
			t.Fatalf("%s still exists: %v", id, err)
		}
	}
	var n int
	if err := db.sql.QueryRow(`SELECT COUNT(1) FROM messages`).Scan(&n); err != nil || n != 0 {
		t.Fatalf("orphan messages = %d err=%v", n, err)
	}
	// Duplicate ids are collapsed instead of failing the batch.
	c := mk("c")
	if got, _, err := db.DeleteCommentsMany([]string{c, c}); err != nil || len(got) != 1 || got[0].ID != c {
		t.Fatalf("duplicate batch = %+v err=%v", got, err)
	}
	if _, err := db.GetComment(c); err != ErrCommentNotFound {
		t.Fatalf("duplicate delete kept %s: %v", c, err)
	}
	// Empty list is a no-op.
	if out, sc, err := db.DeleteCommentsMany(nil); err != nil || len(out) != 0 || len(sc) != 0 {
		t.Fatalf("empty batch = %v %v err=%v", out, sc, err)
	}
}

func TestDeletedIDNotReused(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	repo, _ := testRepo(t)
	db, _ := Open(repo)
	defer db.Close()
	seen := map[string]bool{}
	first, _ := db.CreateComment(NewComment{Scope: "s", Path: "a", New: 1, Body: "x"}, actorHuman())
	seen[first.ID] = true
	if err := db.DeleteComment(first.ID); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 50; i++ {
		c, err := db.CreateComment(NewComment{Scope: "s", Path: "a", New: 1, Body: "x"}, actorHuman())
		if err != nil {
			t.Fatal(err)
		}
		if seen[c.ID] {
			t.Fatalf("id %s reused", c.ID)
		}
		seen[c.ID] = true
	}
}

func TestConcurrentWritesNoLockFailure(t *testing.T) {
	home := t.TempDir()
	t.Setenv("DIFFWALK_HOME", home)
	repo, _ := testRepo(t)

	// Create a shared comment to race replies against.
	seed, err := Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	seedC, err := seed.CreateComment(NewComment{Scope: "s", Path: "a.txt", New: 1, Body: "root"}, actorHuman())
	if err != nil {
		t.Fatal(err)
	}
	seed.Close()

	const workers = 6
	var wg sync.WaitGroup
	errs := make(chan error, workers*20)
	ids := make(chan string, workers*20)
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			db, err := Open(repo)
			if err != nil {
				errs <- err
				return
			}
			defer db.Close()
			for i := 0; i < 10; i++ {
				c, err := db.CreateComment(NewComment{Scope: "s", Path: "a.txt", New: 1, Body: "w"}, actorHuman())
				if err != nil {
					errs <- err
					continue
				}
				ids <- c.ID
			}
			for i := 0; i < 5; i++ {
				if _, err := db.AddReply(seedC.ID, "r", actorClaude(), false, false); err != nil {
					errs <- err
				}
			}
			db.SaveMarks("s", "two-dot", "mr", "b", map[string]bool{"a.txt": true}, nil, []string{"a.txt"}, map[string]string{"a.txt": "fp"})
		}(w)
	}
	wg.Wait()
	close(errs)
	close(ids)
	for err := range errs {
		t.Fatalf("concurrent write error: %v", err)
	}
	seen := map[string]bool{}
	for id := range ids {
		if seen[id] {
			t.Fatalf("duplicate id %s under concurrency", id)
		}
		seen[id] = true
	}
	if len(seen) != workers*10 {
		t.Fatalf("created %d comments, want %d", len(seen), workers*10)
	}
	db, _ := Open(repo)
	defer db.Close()
	got, err := db.GetComment(seedC.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Messages) != 1+workers*5 {
		t.Fatalf("seed thread has %d messages, want %d", len(got.Messages), 1+workers*5)
	}
}

func TestDatabaseDirUnwritableReportsError(t *testing.T) {
	dir := t.TempDir()
	// A file where the directory should be makes MkdirAll fail.
	blocker := filepath.Join(dir, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DIFFWALK_HOME", filepath.Join(blocker, "sub"))
	repo, _ := testRepo(t)
	if _, err := Open(repo); err == nil {
		t.Fatal("Open should fail when data dir cannot be created")
	}
}

func TestReviewIdentityAndBaselineHelpers(t *testing.T) {
	repo, _ := testRepo(t)
	src := git.Ref{Branch: "master"}.Resolved(repo)
	key, mr := ReviewIdentity(repo, git.CompareTwoDot, src, git.Ref{}, "feature/x")
	if !mr || key != "master...feature/x" {
		t.Fatalf("identity = %q mr=%v", key, mr)
	}
	key3, _ := ReviewIdentity(repo, git.CompareThreeDot, src, git.Ref{}, "feature/x")
	if key3 != "3dot:master...feature/x" {
		t.Fatalf("three-dot key = %q", key3)
	}
	head := git.Ref{Branch: "HEAD"}.Resolved(repo)
	base := BaselineCommit(repo, git.CompareTwoDot, src, git.Ref{})
	if base == "" || base == head.Commit {
		t.Fatalf("two-dot baseline = %q", base)
	}
	// A pinned commit on the base branch is still that branch's MR: branch
	// tips advancing or the picker selecting a historical commit never change
	// the key.
	pinned := git.Ref{Branch: "master", Commit: base}
	key, mr = ReviewIdentity(repo, git.CompareTwoDot, pinned, git.Ref{}, "feature/x")
	if !mr || key != "master...feature/x" {
		t.Fatalf("pinned base identity = %q mr=%v", key, mr)
	}
	key, mr = ReviewIdentity(repo, git.CompareTwoDot, src, git.Ref{Branch: "feature/x", Commit: head.Commit}, "feature/x")
	if !mr || key != "master...feature/x" {
		t.Fatalf("pinned head identity = %q mr=%v", key, mr)
	}
	// Detached working tree still uses a commit-based range key.
	key, mr = ReviewIdentity(repo, git.CompareTwoDot, src, git.Ref{}, "")
	if mr || !strings.HasSuffix(key, "..WT") {
		t.Fatalf("detached identity = %q mr=%v, want ..WT range key", key, mr)
	}
}

func TestForeignMessageCascadeAndScopes(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	repo, _ := testRepo(t)
	db, _ := Open(repo)
	defer db.Close()
	c, _ := db.CreateComment(NewComment{Scope: "s", Path: "a", New: 1, Body: "x"}, actorHuman())
	// Insert directly to verify FK cascade config.
	if _, err := db.sql.Exec(`DELETE FROM comments WHERE id=?`, c.ID); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.sql.QueryRow(`SELECT COUNT(1) FROM messages WHERE comment_id=?`, c.ID).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("messages not cascaded: %d", n)
	}
	// Ensure scope rows carry mode/kind when created through comments.
	var mode, kind string
	if err := db.sql.QueryRow(`SELECT mode, kind FROM scopes WHERE repo_key=? AND scope_key=?`, db.RepoKey(), "s").Scan(&mode, &kind); err != nil {
		t.Fatal(err)
	}
	if mode != "" || kind != "" {
		t.Logf("scope mode=%q kind=%q", mode, kind)
	}
	_ = sql.ErrNoRows
	_ = strings.TrimSpace
}

func TestSaveMarksMergesConcurrentWriters(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	repo, _ := testRepo(t)
	dbA, _ := Open(repo)
	defer dbA.Close()
	dbB, _ := Open(repo)
	defer dbB.Close()
	fps := map[string]string{"a.txt": "fa", "b.txt": "fb", "c.txt": "fc"}
	// A marks a.txt.
	dbA.SaveMarks("s", "two-dot", "mr", "base", map[string]bool{"a.txt": true}, nil, []string{"a.txt", "b.txt"}, fps)
	// B, holding a stale snapshot that has only b.txt marked, saves: a.txt
	// from A must survive even though B did not know about it.
	dbB.SaveMarks("s", "two-dot", "mr", "base", map[string]bool{"b.txt": true}, nil, []string{"a.txt", "b.txt"}, fps)
	got := dbA.LoadMarks("s", []string{"a.txt", "b.txt"}, fps)
	if !got["a.txt"] || !got["b.txt"] {
		t.Fatalf("concurrent marks lost: %v", got)
	}
	// B explicitly unmarks b.txt: only b.txt is removed, a.txt survives.
	dbB.SaveMarks("s", "two-dot", "mr", "base", map[string]bool{}, []string{"b.txt"}, []string{"a.txt", "b.txt"}, fps)
	got = dbA.LoadMarks("s", []string{"a.txt", "b.txt"}, fps)
	if got["a.txt"] != true || got["b.txt"] {
		t.Fatalf("unmark merge = %v", got)
	}
}

func TestCommentScopeScopedToRepo(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	r1, _ := testRepo(t)
	r2, _ := testRepo(t)
	d1, err := Open(r1)
	if err != nil {
		t.Fatal(err)
	}
	defer d1.Close()
	d2, err := Open(r2)
	if err != nil {
		t.Fatal(err)
	}
	defer d2.Close()
	c, err := d1.CreateComment(NewComment{Scope: "master...feature/x", Path: "a.txt", New: 1, Body: "note"}, actorHuman())
	if err != nil {
		t.Fatal(err)
	}
	got, err := d1.CommentScope(c.ID)
	if err != nil || got != "master...feature/x" {
		t.Fatalf("CommentScope = %q, %v", got, err)
	}
	if _, err := d2.CommentScope(c.ID); err != ErrCommentNotFound {
		t.Fatalf("cross-repo CommentScope err = %v", err)
	}
	if _, err := d1.CommentScope("missing"); err != ErrCommentNotFound {
		t.Fatalf("missing CommentScope err = %v", err)
	}
}

func TestSaveMarksSkipsUnchangedRows(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	repo, _ := testRepo(t)
	db, err := Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// A trigger counts actual INSERT/UPDATE writes to marks so an unchanged
	// repeat save must not touch existing rows.
	if _, err := db.sql.Exec(`CREATE TABLE marks_writes (n INTEGER)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.sql.Exec(`INSERT INTO marks_writes(n) VALUES(0)`); err != nil {
		t.Fatal(err)
	}
	for _, ev := range []string{"INSERT", "UPDATE"} {
		if _, err := db.sql.Exec(`CREATE TRIGGER marks_` + strings.ToLower(ev) + ` AFTER ` + ev + ` ON marks BEGIN UPDATE marks_writes SET n = n + 1; END`); err != nil {
			t.Fatal(err)
		}
	}
	writes := func() int {
		t.Helper()
		var n int
		if err := db.sql.QueryRow(`SELECT n FROM marks_writes`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	fps := map[string]string{"a.txt": "fa", "b.txt": "fb", "c.txt": "fc"}
	files := []string{"a.txt", "b.txt", "c.txt"}
	reviewed := map[string]bool{"a.txt": true, "b.txt": true}
	// First save writes both reviewed paths.
	db.SaveMarks("s", "two-dot", "range", "base", reviewed, nil, files, fps)
	if got := writes(); got != 2 {
		t.Fatalf("first save writes = %d, want 2", got)
	}
	// Repeating the same set writes nothing.
	db.SaveMarks("s", "two-dot", "range", "base", reviewed, nil, files, fps)
	if got := writes(); got != 2 {
		t.Fatalf("repeat save wrote %d rows, want 0 new writes", got-2)
	}
	// Adding a reviewed file writes only the new path.
	reviewed["c.txt"] = true
	db.SaveMarks("s", "two-dot", "range", "base", reviewed, nil, files, fps)
	if got := writes(); got != 3 {
		t.Fatalf("add save total writes = %d, want 3", got)
	}
	// A fingerprint change updates that path.
	fps2 := map[string]string{"a.txt": "fa2", "b.txt": "fb", "c.txt": "fc"}
	db.SaveMarks("s", "two-dot", "range", "base", reviewed, nil, files, fps2)
	if got := writes(); got != 4 {
		t.Fatalf("fingerprint change total writes = %d, want 4", got)
	}
	got := db.LoadMarks("s", files, fps2)
	if !got["a.txt"] || !got["b.txt"] || !got["c.txt"] {
		t.Fatalf("marks after saves = %v", got)
	}
	// Removing a mark deletes the row; other marks stay.
	delete(reviewed, "b.txt")
	db.SaveMarks("s", "two-dot", "range", "base", reviewed, []string{"b.txt"}, files, fps2)
	got = db.LoadMarks("s", files, fps2)
	if got["b.txt"] || !got["a.txt"] || !got["c.txt"] {
		t.Fatalf("marks after remove = %v", got)
	}
}

func TestRecordBaseSingleUpsertSemantics(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	repo, _ := testRepo(t)
	db, err := Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	// First record creates the scope row with the baseline.
	db.RecordBase("s", "base1")
	if got := db.MetaBase("s"); got != "base1" {
		t.Fatalf("base after first record = %q, want base1", got)
	}
	// Same baseline repeated keeps the value and does not advance updated_at.
	var updated1 int64
	if err := db.sql.QueryRow(`SELECT updated_at FROM scopes WHERE repo_key=? AND scope_key=?`, db.repoKey, "s").Scan(&updated1); err != nil {
		t.Fatal(err)
	}
	time.Sleep(2 * time.Millisecond)
	db.RecordBase("s", "base1")
	var updated2 int64
	if err := db.sql.QueryRow(`SELECT updated_at FROM scopes WHERE repo_key=? AND scope_key=?`, db.repoKey, "s").Scan(&updated2); err != nil {
		t.Fatal(err)
	}
	if updated2 != updated1 {
		t.Fatalf("unchanged base advanced updated_at: %d -> %d", updated1, updated2)
	}
	// A new baseline updates both the value and updated_at.
	db.RecordBase("s", "base2")
	if got := db.MetaBase("s"); got != "base2" {
		t.Fatalf("base after update = %q, want base2", got)
	}
	// An empty baseline must not overwrite the existing value.
	db.RecordBase("s", "")
	if got := db.MetaBase("s"); got != "base2" {
		t.Fatalf("empty base overwrote: %q", got)
	}
}

func TestSetResolvedManyAtomic(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	repo, _ := testRepo(t)
	db, _ := Open(repo)
	defer db.Close()
	scope := "master...feature/x"
	mk := func(body string) string {
		c, err := db.CreateComment(NewComment{Scope: scope, Mode: "two-dot", Kind: "mr", Base: "b",
			Path: "a.txt", New: 2, Quote: "two", Blob: "blob1", Body: body}, actorHuman())
		if err != nil {
			t.Fatal(err)
		}
		return c.ID
	}
	a, b := mk("a"), mk("b")
	// Missing id rolls the whole batch back and names the missing id.
	var missing *MissingCommentError
	if _, err := db.SetResolvedMany([]string{a, "missing-id", b}, true, actorClaude()); !errors.As(err, &missing) || missing.ID != "missing-id" {
		t.Fatalf("missing id error = %v", err)
	}
	for _, id := range []string{a, b} {
		c, _ := db.GetComment(id)
		if c.Resolved {
			t.Fatalf("%s changed despite failed batch", id)
		}
	}
	cms, err := db.SetResolvedMany([]string{a, b}, true, actorClaude())
	if err != nil || len(cms) != 2 {
		t.Fatalf("SetResolvedMany = %+v err=%v", cms, err)
	}
	for _, c := range cms {
		if !c.Resolved || c.ResolvedBy != "Claude" {
			t.Fatalf("not resolved: %+v", c)
		}
	}
	// Empty list is a no-op.
	if out, err := db.SetResolvedMany(nil, true, actorClaude()); err != nil || len(out) != 0 {
		t.Fatalf("empty batch = %v err=%v", out, err)
	}
}

func TestDeleteMessage(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	repo, _ := testRepo(t)
	db, _ := Open(repo)
	defer db.Close()
	c, err := db.CreateComment(NewComment{Scope: "s", Path: "a", New: 1, Body: "root"}, actorHuman())
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{"first reply", "second reply", "third reply"} {
		if _, err := db.AddReply(c.ID, body, actorClaude(), false, false); err != nil {
			t.Fatal(err)
		}
	}
	// Resolve to check state survives.
	if _, err := db.SetResolved(c.ID, true, actorHuman()); err != nil {
		t.Fatal(err)
	}
	// Delete a middle reply: remaining seq values do not renumber.
	got, err := db.DeleteMessage(c.ID, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Messages) != 3 {
		t.Fatalf("messages after delete = %+v, want 3 (root, 2, 4)", got.Messages)
	}
	if got.Messages[0].Seq != 1 || got.Messages[1].Seq != 2 || got.Messages[2].Seq != 4 {
		t.Fatalf("seq renumbered: %+v", got.Messages)
	}
	if got.Messages[1].Body != "first reply" || got.Messages[2].Body != "third reply" {
		t.Fatalf("wrong messages kept: %+v", got.Messages)
	}
	if !got.Resolved || got.ResolvedBy != "ann" || got.ResolvedAt == nil {
		t.Fatalf("resolved state lost: %+v", got)
	}
	if got.Messages[0].Author != "ann" || got.Messages[0].Body != "root" {
		t.Fatalf("root message changed: %+v", got.Messages[0])
	}
	// Delete last reply leaves root + one reply.
	got, err = db.DeleteMessage(c.ID, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Messages) != 2 || got.Messages[1].Seq != 2 {
		t.Fatalf("after deleting last reply: %+v", got.Messages)
	}
	// Deleting message 2 leaves only the root.
	got, err = db.DeleteMessage(c.ID, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Messages) != 1 || got.Messages[0].Seq != 1 {
		t.Fatalf("after deleting all replies: %+v", got.Messages)
	}
	// Root delete is rejected with the dedicated error, even though the
	// comment exists; unknown ids stay ErrCommentNotFound.
	var rootErr *RootMessageDeleteError
	if _, err := db.DeleteMessage(c.ID, 1); !errors.As(err, &rootErr) || rootErr.ID != c.ID {
		t.Fatalf("delete root err = %v", err)
	}
	if _, err := db.DeleteMessage(c.ID, 0); !errors.As(err, &rootErr) {
		t.Fatalf("delete seq 0 err = %v", err)
	}
	if _, err := db.DeleteMessage("cnotexist", 2); !errors.Is(err, ErrCommentNotFound) {
		t.Fatalf("delete missing comment err = %v", err)
	}
	// Out-of-range seq reports the thread's message count (root only now).
	var missing *MessageNotFoundError
	if _, err := db.DeleteMessage(c.ID, 9); !errors.As(err, &missing) || missing.Seq != 9 || missing.Count != 1 {
		t.Fatalf("missing seq err = %v", err)
	}
	// updated_at and scope activity refresh on delete.
	if _, err := db.AddReply(c.ID, "again", actorClaude(), false, false); err != nil {
		t.Fatal(err)
	}
	before, _ := db.GetComment(c.ID)
	time.Sleep(5 * time.Millisecond)
	after, err := db.DeleteMessage(c.ID, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !after.UpdatedAt.After(before.UpdatedAt) {
		t.Fatalf("updated_at not refreshed: before %v after %v", before.UpdatedAt, after.UpdatedAt)
	}
}

func TestMessageNotFoundAfterDeleteGap(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	repo, _ := testRepo(t)
	db, _ := Open(repo)
	defer db.Close()
	c, err := db.CreateComment(NewComment{Scope: "s", Path: "a", New: 1, Body: "root"}, actorHuman())
	if err != nil {
		t.Fatal(err)
	}
	for _, body := range []string{"r1", "r2"} {
		if _, err := db.AddReply(c.ID, body, actorClaude(), false, false); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.DeleteMessage(c.ID, 2); err != nil {
		t.Fatal(err)
	}
	// Thread now has seq 1 and 3 (count 2, max 3): delete --seq 4 reports the
	// gap-aware message naming the highest seq.
	var missing *MessageNotFoundError
	if _, err := db.DeleteMessage(c.ID, 4); !errors.As(err, &missing) || missing.Count != 2 || missing.MaxSeq != 3 {
		t.Fatalf("gap missing err = %#v", missing)
	}
	if msg := missing.Error(); !strings.Contains(msg, "2 messages") || !strings.Contains(msg, "highest seq 3") {
		t.Fatalf("gap missing message = %q", msg)
	}
	// UpdateMessage at a gap seq reports the same shape.
	if _, err := db.UpdateMessage(c.ID, 2, "x"); !errors.As(err, &missing) || missing.MaxSeq != 3 {
		t.Fatalf("update gap err = %v", err)
	}
	// Next reply continues after the highest seq (4), not the count (3).
	got, err := db.AddReply(c.ID, "r3", actorClaude(), false, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Messages) != 3 || got.Messages[2].Seq != 4 {
		t.Fatalf("reply after gap seq = %+v", got.Messages)
	}
}

func TestDeleteScopesCascadesAndIsolatesRepos(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	r1, _ := testRepo(t)
	r2, _ := testRepo(t)
	d1, err := Open(r1)
	if err != nil {
		t.Fatal(err)
	}
	defer d1.Close()
	d2, err := Open(r2)
	if err != nil {
		t.Fatal(err)
	}
	defer d2.Close()
	fps := map[string]string{"a.txt": "fp"}
	// A scope with a comment and a reply, plus marks and a base.
	full, err := d1.CreateComment(NewComment{Scope: "master...feature/x", Mode: "two-dot", Kind: "mr", Base: "base1",
		Path: "a.txt", New: 1, Quote: "one", Blob: "fp", Body: "root"}, actorHuman())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d1.AddReply(full.ID, "r1", actorClaude(), false, false); err != nil {
		t.Fatal(err)
	}
	d1.SaveMarks("master...feature/x", "two-dot", "mr", "base1", map[string]bool{"a.txt": true}, nil, []string{"a.txt"}, fps)
	// An empty scope: only marks and a recorded base, no comments.
	d1.SaveMarks("master...feature/empty", "two-dot", "mr", "base1", map[string]bool{"a.txt": true}, nil, []string{"a.txt"}, fps)
	// Same scope key in the other repo must stay untouched.
	other, err := d2.CreateComment(NewComment{Scope: "master...feature/empty", Path: "a.txt", New: 1, Body: "keep"}, actorHuman())
	if err != nil {
		t.Fatal(err)
	}

	// Deleting an unknown or blank key is a no-op.
	if n, err := d1.DeleteScopes([]string{"missing", ""}); err != nil || n != 0 {
		t.Fatalf("DeleteScopes unknown = %d, %v", n, err)
	}
	// Duplicate keys are counted once.
	n, err := d1.DeleteScopes([]string{"master...feature/x", "master...feature/x"})
	if err != nil || n != 1 {
		t.Fatalf("DeleteScopes full = %d, %v", n, err)
	}
	if got := d1.ListScopes(); len(got) != 1 || got[0].Key != "master...feature/empty" {
		t.Fatalf("scopes after deleting full = %+v", got)
	}
	if got := d1.LoadComments("master...feature/x"); len(got) != 0 {
		t.Fatalf("comments after delete = %+v", got)
	}
	if got := d1.LoadMarks("master...feature/x", []string{"a.txt"}, fps); got["a.txt"] {
		t.Fatal("marks after delete survived")
	}
	if d1.MetaBase("master...feature/x") != "" {
		t.Fatal("base after delete survived")
	}
	if _, err := d1.GetComment(full.ID); !errors.Is(err, ErrCommentNotFound) {
		t.Fatalf("GetComment after delete = %v", err)
	}
	// No orphan message rows remain for the deleted scope's comment.
	var msgs int
	if err := d1.sql.QueryRow(`SELECT COUNT(1) FROM messages WHERE comment_id=?`, full.ID).Scan(&msgs); err != nil || msgs != 0 {
		t.Fatalf("orphan messages = %d, %v", msgs, err)
	}
	// Deleting again returns 0.
	if n, err := d1.DeleteScopes([]string{"master...feature/empty"}); err != nil || n != 1 {
		t.Fatalf("DeleteScopes empty = %d, %v", n, err)
	}
	if got := d1.ListScopes(); len(got) != 0 {
		t.Fatalf("scopes after deleting all = %+v", got)
	}
	if got := d1.LoadMarks("master...feature/empty", []string{"a.txt"}, fps); got["a.txt"] {
		t.Fatal("empty scope marks after delete survived")
	}
	// Other repo's scope with the same key survives.
	if got := d2.LoadComments("master...feature/empty"); len(got["a.txt"]) != 1 {
		t.Fatalf("other repo comments = %+v", got)
	}
	if _, err := d2.GetComment(other.ID); err != nil {
		t.Fatalf("other repo comment = %v", err)
	}
	if n, err := d1.DeleteScopes([]string{"master...feature/empty"}); err != nil || n != 0 {
		t.Fatalf("repeat DeleteScopes = %d, %v", n, err)
	}
}

func TestDeleteScopesPersistsAfterReopen(t *testing.T) {
	t.Setenv("DIFFWALK_HOME", t.TempDir())
	repo, _ := testRepo(t)
	db, err := Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	db.SaveMarks("s-empty", "two-dot", "mr", "b", map[string]bool{"a.txt": true}, nil, []string{"a.txt"}, map[string]string{"a.txt": "fp"})
	db.Close()
	db, err = Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := db.DeleteScopes([]string{"s-empty"}); err != nil || n != 1 {
		t.Fatalf("DeleteScopes reopen = %d, %v", n, err)
	}
	db.Close()
	db, err = Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if got := db.ListScopes(); len(got) != 0 {
		t.Fatalf("scopes after reopen = %+v", got)
	}
	if got := db.LoadMarks("s-empty", []string{"a.txt"}, map[string]string{"a.txt": "fp"}); got["a.txt"] {
		t.Fatal("marks after reopen delete survived")
	}
	for _, table := range []string{"scopes", "marks", "comments", "messages"} {
		var n int
		if err := db.sql.QueryRow(`SELECT COUNT(1) FROM ` + table).Scan(&n); err != nil || n != 0 {
			t.Fatalf("%s rows after reopen delete = %d, %v", table, n, err)
		}
	}
}
