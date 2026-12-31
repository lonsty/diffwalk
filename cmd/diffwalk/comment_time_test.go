package main

import (
	"database/sql"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/store"
)

func TestParseTimeFilter(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		raw     string
		isUntil bool
		want    time.Time
	}{
		{"2026-12-30T08:00:00Z", false, time.Date(2026, 12, 30, 8, 0, 0, 0, time.UTC)},
		{"2026-12-30T08:00:00+08:00", false, time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)},
		{"2026-12-30", false, time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)},
		{"2026-12-30", true, time.Date(2026, 12, 30, 23, 59, 59, 999999999, time.UTC)},
		{"30m", false, now.Add(-30 * time.Minute)},
		{"2h", true, now.Add(-2 * time.Hour)},
		{"7d", false, now.Add(-7 * 24 * time.Hour)},
		{"1w", false, now.Add(-7 * 24 * time.Hour)},
		{"now", false, now},
	}
	for _, c := range cases {
		got, err := parseTimeFilter(c.raw, c.isUntil, now)
		if err != nil {
			t.Fatalf("parseTimeFilter(%q) err = %v", c.raw, err)
		}
		if !got.Equal(c.want) {
			t.Fatalf("parseTimeFilter(%q, until=%v) = %v, want %v", c.raw, c.isUntil, got, c.want)
		}
	}
	if _, err := parseTimeFilter("0001-01-01T00:00:00Z", false, now); err == nil {
		t.Fatal("zero instant accepted")
	}
	if _, err := parseTimeFilter("3000000h", false, now); err == nil {
		t.Fatal("overflowing relative age accepted")
	}
	for _, bad := range []string{"", "  ", "bogus", "2026-13-40", "-5m", "5x", "1.5h", "99999999999999999999s"} {
		if _, err := parseTimeFilter(bad, false, now); err == nil {
			t.Fatalf("parseTimeFilter(%q) accepted", bad)
		}
	}
}

func TestFilterCommentsByTimeBounds(t *testing.T) {
	since := time.Date(2026, 12, 30, 10, 0, 0, 0, time.UTC)
	until := time.Date(2026, 12, 30, 11, 0, 0, 0, time.UTC)
	cs := map[string]map[string]comment.Comment{
		"a.txt": {
			"before":  {ID: "before", CreatedAt: since.Add(-time.Second)},
			"onsince": {ID: "onsince", CreatedAt: since},
			"mid":     {ID: "mid", CreatedAt: since.Add(30 * time.Minute)},
			"onuntil": {ID: "onuntil", CreatedAt: until},
			"after":   {ID: "after", CreatedAt: until.Add(time.Second)},
		},
	}
	got := filterCommentsByTime(cs, timeWindow{since: since, until: until, hasS: true, hasU: true})
	if len(got["a.txt"]) != 3 {
		t.Fatalf("window kept %d comments: %+v", len(got["a.txt"]), got)
	}
	for _, id := range []string{"onsince", "mid", "onuntil"} {
		if _, ok := got["a.txt"][id]; !ok {
			t.Fatalf("window missing %q", id)
		}
	}
	onlySince := filterCommentsByTime(cs, timeWindow{since: since, hasS: true})
	if len(onlySince["a.txt"]) != 4 {
		t.Fatalf("since-only kept %d", len(onlySince["a.txt"]))
	}
	onlyUntil := filterCommentsByTime(cs, timeWindow{until: until, hasU: true})
	if len(onlyUntil["a.txt"]) != 4 {
		t.Fatalf("until-only kept %d", len(onlyUntil["a.txt"]))
	}
	if got := filterCommentsByTime(cs, timeWindow{}); len(got["a.txt"]) != 5 {
		t.Fatalf("zero window changed set")
	}
	rev := filterCommentsByTime(cs, timeWindow{since: until.Add(time.Hour), until: since, hasS: true, hasU: true})
	if len(rev) != 0 {
		t.Fatalf("reversed window kept %d", len(rev))
	}
}

func TestCommentCLITimeFilterListExportSummary(t *testing.T) {
	r := newCLIRepo(t)
	oldID := r.seedComment(t, "old note")
	freshID := r.seedComment(t, "fresh note")
	t.Setenv("DIFFWALK_HOME", r.home)
	repo, err := discoverIn(r.dir)
	if err != nil {
		t.Fatal(err)
	}
	db, err := store.Open(repo)
	if err != nil {
		t.Fatal(err)
	}
	// Move the first comment's created_at into the past via the store's
	// message/comment update path is not timestamp-controllable, so instead
	// seed the old comment through a raw connection to the same DB file using
	// the store's exported API only where possible.
	db.Close()
	// Use the database file with sqlite driver directly through database/sql.
	if err := setCommentCreatedAt(r.home, oldID, time.Now().UTC().Add(-72*time.Hour)); err != nil {
		t.Fatal(err)
	}

	code, out, errs := r.run(t, "", "list", "--since", "24h")
	if code != 0 {
		t.Fatalf("list --since 24h: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(out, freshID) || strings.Contains(out, oldID) {
		t.Fatalf("list --since 24h = %q", out)
	}
	code, out, errs = r.run(t, "", "list", "--since", "24h", "--json")
	if code != 0 {
		t.Fatalf("list --since json: code=%d stderr=%q", code, errs)
	}
	var items []cliComment
	if err := json.Unmarshal([]byte(out), &items); err != nil || len(items) != 1 || items[0].ID != freshID {
		t.Fatalf("list --since json = %+v (%v)", items, err)
	}
	code, out, errs = r.run(t, "", "list", "--until", "24h")
	if code != 0 || !strings.Contains(out, oldID) || strings.Contains(out, freshID) {
		t.Fatalf("list --until 24h: code=%d out=%q errs=%q", code, out, errs)
	}
	// Both bounds in the past cover only the older one.
	code, out, errs = r.run(t, "", "list", "--since", "96h", "--until", "48h", "--json")
	if code != 0 {
		t.Fatalf("list window: code=%d stderr=%q", code, errs)
	}
	if err := json.Unmarshal([]byte(out), &items); err != nil || len(items) != 1 || items[0].ID != oldID {
		t.Fatalf("list window json = %+v (%v)", items, err)
	}
	// Reversed window: empty result, exit 0.
	code, out, errs = r.run(t, "", "list", "--since", "2027-01-01", "--until", "2026-01-01")
	if code != 0 || !strings.Contains(out, "no comments") || strings.Contains(out, "stored scopes") {
		t.Fatalf("list reversed: code=%d out=%q errs=%q", code, out, errs)
	}
	code, out, _ = r.run(t, "", "list", "--since", "2027-01-01", "--until", "2026-01-01", "--json")
	if code != 0 || strings.TrimSpace(out) != "[]" {
		t.Fatalf("list reversed json: code=%d out=%q", code, out)
	}
	code, out, _ = r.run(t, "", "list", "--since", "24h", "--count")
	if code != 0 || out != "1 comment\n" {
		t.Fatalf("list --since --count = %q (code=%d)", out, code)
	}

	// export honors the window.
	code, out, errs = r.run(t, "", "export", "--since", "24h")
	if code != 0 || !strings.Contains(out, freshID) || strings.Contains(out, oldID) {
		t.Fatalf("export --since: code=%d out=%q errs=%q", code, out, errs)
	}
	code, out, errs = r.run(t, "", "export", "--until", "24h", "--json")
	if code != 0 {
		t.Fatalf("export --until json: code=%d stderr=%q", code, errs)
	}
	var exp struct {
		IDs   []string `json:"ids"`
		Count int      `json:"count"`
	}
	if err := json.Unmarshal([]byte(out), &exp); err != nil || exp.Count != 1 || len(exp.IDs) != 1 || exp.IDs[0] != oldID {
		t.Fatalf("export --until json = %+v (%v)", exp, err)
	}

	// summary honors the window.
	code, out, errs = r.run(t, "", "summary", "--since", "24h")
	if code != 0 || !strings.Contains(out, "total 1") {
		t.Fatalf("summary --since: code=%d out=%q errs=%q", code, out, errs)
	}
	code, out, _ = r.run(t, "", "summary", "--since", "24h", "--json")
	var sum cliSummary
	if err := json.Unmarshal([]byte(out), &sum); err != nil || sum.Counts.Total != 1 || sum.Counts.Open != 1 {
		t.Fatalf("summary --since json = %+v (%v)", sum, err)
	}

	// Errors: empty and invalid values.
	if code, _, errs := r.run(t, "", "list", "--since="); code != 2 || !strings.Contains(errs, "--since") {
		t.Fatalf("--since=: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "list", "--until", "bogus"); code != 2 || !strings.Contains(errs, "--until") || !strings.Contains(errs, "RFC3339") {
		t.Fatalf("--until bogus: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "summary", "--since", "nope"); code != 2 || !strings.Contains(errs, "--since") {
		t.Fatalf("summary bogus since: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "export", "--until", "nope"); code != 2 || !strings.Contains(errs, "--until") {
		t.Fatalf("export bogus until: code=%d stderr=%q", code, errs)
	}
}

func TestCommentCLITimeFilterBulkCommands(t *testing.T) {
	r := newCLIRepo(t)
	oldID := r.seedComment(t, "old note")
	freshID := r.seedComment(t, "fresh note")
	if err := setCommentCreatedAt(r.home, oldID, time.Now().UTC().Add(-72*time.Hour)); err != nil {
		t.Fatal(err)
	}

	// Explicit-id modes reject --since/--until with exit code 2.
	for _, args := range [][]string{
		{"resolve", oldID, "--since", "24h", "--as", "Claude"},
		{"reopen", oldID, "--until", "24h", "--as", "Claude"},
		{"delete", oldID, "--since", "24h", "--as", "Claude"},
	} {
		code, _, errs := r.run(t, "", args...)
		if code != 2 || !strings.Contains(errs, "only applies with --all") {
			t.Fatalf("%v: code=%d stderr=%q", args, code, errs)
		}
	}
	// resolve --all --since 24h resolves only the fresh comment.
	code, out, errs := r.run(t, "", "resolve", "--all", "--since", "24h", "--as", "Claude")
	if code != 0 || !strings.Contains(out, freshID) || strings.Contains(out, oldID) {
		t.Fatalf("resolve --all --since: code=%d out=%q errs=%q", code, out, errs)
	}
	// Resolve the remaining old comment too so reopen has both to choose from.
	if code, _, errs := r.run(t, "", "resolve", "--all", "--as", "Claude"); code != 0 {
		t.Fatalf("resolve all: code=%d stderr=%q", code, errs)
	}
	// reopen --all --since 96h --until 48h reopens only the old comment.
	code, out, errs = r.run(t, "", "reopen", "--all", "--since", "96h", "--until", "48h", "--as", "Claude")
	if code != 0 {
		t.Fatalf("reopen --all window: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(out, oldID) {
		t.Fatalf("reopen --all window out = %q", out)
	}
	// delete --all --since 24h deletes only the fresh comment.
	code, out, errs = r.run(t, "", "delete", "--all", "--since", "24h", "--as", "Claude")
	if code != 0 || !strings.Contains(out, freshID) || strings.Contains(out, oldID) {
		t.Fatalf("delete --all --since: code=%d out=%q errs=%q", code, out, errs)
	}
	code, out, _ = r.run(t, "", "list", "--json")
	var items []cliComment
	if err := json.Unmarshal([]byte(out), &items); err != nil || len(items) != 1 || items[0].ID != oldID {
		t.Fatalf("after delete --all --since = %+v (%v)", items, err)
	}
	// Invalid values on bulk commands exit 2.
	if code, _, errs := r.run(t, "", "resolve", "--all", "--since", "bogus", "--as", "Claude"); code != 2 || !strings.Contains(errs, "--since") {
		t.Fatalf("resolve bogus since: code=%d stderr=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "delete", "--all", "--until", "nope", "--as", "Claude"); code != 2 || !strings.Contains(errs, "--until") {
		t.Fatalf("delete bogus until: code=%d stderr=%q", code, errs)
	}
}

// setCommentCreatedAt rewrites a comment's created_at in the global DB file so
// tests can place threads at known times without manipulating the clock.
func setCommentCreatedAt(home, id string, at time.Time) error {
	path := filepath.Join(home, "diffwalk.db")
	dsn := "file:" + path + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec(`UPDATE comments SET created_at=? WHERE id=?`, at.UnixMilli(), id)
	return err
}
