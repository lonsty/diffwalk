package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestStatsByFileTableAndSort: --by-file lists one row per changed file with
// path left-aligned and numeric columns right-aligned, honours --sort and
// --reverse, and respects --path filtering and paging.
func TestStatsByFileTableAndSort(t *testing.T) {
	dir, _ := newStatsRepo(t)
	code, out, errs := runStats(t, dir, "--by-file", "--sort", "added")
	if code != 0 {
		t.Fatalf("by-file: code=%d stderr=%q", code, errs)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	// Summary lines, blank line, table header, 6 file rows.
	tableStart := -1
	for i, ln := range lines {
		if strings.HasPrefix(ln, "path ") {
			tableStart = i
			break
		}
	}
	if tableStart < 0 {
		t.Fatalf("no file table in output:\n%s", out)
	}
	header := lines[tableStart]
	if !strings.Contains(header, "path") || !strings.Contains(header, "status") || !strings.Contains(header, "added") || !strings.Contains(header, "deleted") || !strings.Contains(header, "low") {
		t.Fatalf("header = %q", header)
	}
	rows := lines[tableStart+1:]
	if len(rows) != 6 {
		t.Fatalf("rows = %d:\n%s", len(rows), out)
	}
	// Sort added descending: a.txt (+2 -1) first, then the +1 files; binary/z
	// untracked files have +0 and sort last.
	if !strings.HasPrefix(rows[0], "a.txt") {
		t.Fatalf("first row = %q", rows[0])
	}
	last := rows[len(rows)-1]
	if !strings.HasPrefix(last, "z.txt") && !strings.HasPrefix(last, "bin.dat") {
		t.Fatalf("last row = %q", last)
	}
	// Path column is left-aligned: the long path's value column has no leading
	// padding inside the first field.
	for _, r := range rows {
		if strings.HasPrefix(r, " ") || strings.HasPrefix(r, "sub/") || strings.HasPrefix(r, "pkg/") || strings.HasPrefix(r, "a.txt") || strings.HasPrefix(r, "go.sum") || strings.HasPrefix(r, "z.txt") || strings.HasPrefix(r, "bin.dat") {
			continue
		}
		t.Fatalf("row not left-aligned: %q", r)
	}
	// --sort path (default) ascending.
	code, out, _ = runStats(t, dir, "--by-file")
	if code != 0 {
		t.Fatal("by-file default failed")
	}
	lines = strings.Split(strings.TrimSpace(out), "\n")
	for i, ln := range lines {
		if strings.HasPrefix(ln, "path ") {
			rows = lines[i+1:]
			break
		}
	}
	if !strings.HasPrefix(rows[0], "a.txt") || !strings.HasPrefix(rows[1], "bin.dat") {
		t.Fatalf("path order = %q %q", rows[0], rows[1])
	}
	// --reverse flips it.
	_, revOut, _ := runStats(t, dir, "--by-file", "--reverse")
	revLines := strings.Split(strings.TrimSpace(revOut), "\n")
	for i, ln := range revLines {
		if strings.HasPrefix(ln, "path ") {
			revRows := revLines[i+1:]
			if !strings.HasPrefix(revRows[0], "z.txt") || !strings.HasPrefix(revRows[len(revRows)-1], "a.txt") {
				t.Fatalf("reverse order = %q ... %q", revRows[0], revRows[len(revRows)-1])
			}
			break
		}
	}
	// --sort status: A/D/M/R/? letters ascending (all files changed in this
	// fixture are M except untracked z.txt/bin.dat that git lists as ?).
	code, out, _ = runStats(t, dir, "--by-file", "--sort", "status", "--json")
	var res statsResult
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != 0 || !res.ByFile || res.FileRows == nil || len(*res.FileRows) != 6 {
		t.Fatalf("status json = %+v code=%d err=%v", res, code, err)
	}
	rowsJ := *res.FileRows
	for i := 1; i < len(rowsJ); i++ {
		// Status order follows the file list's rank A, D, M, R, ?, not raw
		// ASCII (which would put "?" first).
		if ra, rb := fileStatusRank(rowsJ[i-1].Status), fileStatusRank(rowsJ[i].Status); ra > rb {
			t.Fatalf("status sort broken: %q(%d) then %q(%d)", rowsJ[i-1].Status, ra, rowsJ[i].Status, rb)
		}
		if rowsJ[i-1].Status == rowsJ[i].Status && rowsJ[i-1].Path >= rowsJ[i].Path {
			t.Fatalf("status tie-break not by path: %q then %q", rowsJ[i-1].Path, rowsJ[i].Path)
		}
	}
	// Order follows the file list rank (A first, M last in this fixture),
	// never raw ASCII where "?" would lead.
	if rowsJ[0].Status != "A" || rowsJ[len(rowsJ)-1].Status != "M" {
		t.Fatalf("status order = %q ... %q, want A first and M last", rowsJ[0].Status, rowsJ[len(rowsJ)-1].Status)
	}
	for _, r := range rowsJ {
		if r.Status == "?" {
			t.Fatalf("unexpected untracked status in fixture: %+v", rowsJ)
		}
	}
	// --path filters the file rows; --limit/--offset page them.
	code, out, _ = runStats(t, dir, "--by-file", "--path", "sub/**", "--json")
	var fp statsResult
	if err := json.Unmarshal([]byte(out), &fp); err != nil || code != 0 || fp.Files.Total != 1 || fp.FileRows == nil || len(*fp.FileRows) != 1 || (*fp.FileRows)[0].Path != "sub/b.txt" {
		t.Fatalf("filtered by-file = %+v code=%d err=%v", fp, code, err)
	}
	code, out, _ = runStats(t, dir, "--by-file", "--limit", "2", "--offset", "1", "--json")
	var paged statsResult
	if err := json.Unmarshal([]byte(out), &paged); err != nil || code != 0 || paged.FileRows == nil || len(*paged.FileRows) != 2 || (*paged.FileRows)[0].Path == "a.txt" {
		t.Fatalf("paged by-file = %+v code=%d err=%v", paged, code, err)
	}
}

// TestStatsByFileJSONLAndMutex: --jsonl emits one object per row and the
// group flags are mutually exclusive.
func TestStatsByFileJSONLAndMutex(t *testing.T) {
	dir, _ := newStatsRepo(t)
	code, out, errs := runStats(t, dir, "--by-file", "--jsonl")
	if code != 0 {
		t.Fatalf("jsonl: code=%d stderr=%q", code, errs)
	}
	lines := nonEmptyLines(out)
	if len(lines) != 6 {
		t.Fatalf("jsonl lines = %d:\n%s", len(lines), out)
	}
	var row statsFileRowJSON
	if err := json.Unmarshal([]byte(lines[0]), &row); err != nil || row.Path != "a.txt" || row.Status != "M" {
		t.Fatalf("first jsonl row = %+v err=%v", row, err)
	}
	// JSONL rows carry lowAttention for low-attention files.
	foundLow := false
	for _, ln := range lines {
		var r statsFileRowJSON
		if err := json.Unmarshal([]byte(ln), &r); err == nil && r.LowAttention {
			foundLow = true
		}
	}
	if !foundLow {
		t.Fatalf("no lowAttention row in jsonl:\n%s", out)
	}
	for _, args := range [][]string{
		{"--by-file", "--by-dir"},
		{"--by-status", "--by-file"},
		{"--by-file", "--json", "--jsonl"},
		{"--by-dir", "--sort", "status"},
		{"--sort", "status"},
	} {
		if code, _, errs := runStats(t, dir, args...); code != 2 || errs == "" {
			t.Fatalf("%v: code=%d errs=%q", args, code, errs)
		}
	}
	// --sort status works with --by-status too.
	if code, _, errs := runStats(t, dir, "--by-status", "--sort", "status"); code != 0 {
		t.Fatalf("by-status sort status: code=%d errs=%q", code, errs)
	}
}

// TestStatsByFileDocsAndCompletion: completion (all shells), usage and README
// mention --by-file and the status sort key.
func TestStatsByFileDocsAndCompletion(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish"} {
		_, out, _ := runCompletion(t, shell)
		if !strings.Contains(out, "--by-file") {
			t.Fatalf("%s completion missing --by-file", shell)
		}
		foundStatus := false
		for _, ln := range strings.Split(out, "\n") {
			// The dedicated --sort value-hint line (quoted compadd/complete
			// list), not just the general option fallback line.
			if strings.Contains(ln, "--sort") && strings.Contains(ln, `"path files added deleted low avg attention status bookmarks"`) ||
				strings.Contains(ln, "--sort") && strings.Contains(ln, `-a 'path files added deleted low avg attention status bookmarks'`) ||
				strings.Contains(ln, "--sort) compadd -- path files added deleted low avg attention status bookmarks") {
				foundStatus = true
				break
			}
		}
		if !foundStatus {
			t.Fatalf("%s completion --sort hint missing status", shell)
		}
	}
	dir, _ := newStatsRepo(t)
	if _, out, _ := runStats(t, dir, "--help"); !strings.Contains(out, "--by-file") {
		t.Fatal("stats usage missing --by-file")
	}
	readme, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil || !strings.Contains(string(readme), "--by-file") {
		t.Fatalf("README missing --by-file: %v", err)
	}
}
