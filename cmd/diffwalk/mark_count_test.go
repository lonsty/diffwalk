package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMarkListCountAndLowAttention(t *testing.T) {
	r := newMarkRepo(t)
	// newMarkRepo: a.txt, b.txt, pkg/x_test.go (low-attention test file).
	if code, _, errs := runMark(t, r.dir, "add", "a.txt"); code != 0 {
		t.Fatalf("mark add: %s", errs)
	}
	// Plain --json now carries lowAttention over all changed files.
	code, out, errs := runMark(t, r.dir, "list", "--json")
	if code != 0 {
		t.Fatalf("list json: code=%d stderr=%q", code, errs)
	}
	var res markListResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("json: %v\n%s", err, out)
	}
	if res.Total != 3 || res.Reviewed != 1 || res.Unreviewed != 2 || res.LowAttention != 1 {
		t.Fatalf("list json = %+v", res)
	}
	// --count text and JSON.
	code, out, errs = runMark(t, r.dir, "list", "--count")
	if code != 0 || strings.TrimSpace(out) != "3 files" {
		t.Fatalf("count text: code=%d out=%q stderr=%q", code, out, errs)
	}
	code, out, errs = runMark(t, r.dir, "list", "--count", "--json")
	if code != 0 {
		t.Fatalf("count json: code=%d stderr=%q", code, errs)
	}
	var cnt markCountResult
	if err := json.Unmarshal([]byte(out), &cnt); err != nil {
		t.Fatalf("count json decode: %v\n%s", err, out)
	}
	if cnt.Total != 3 || cnt.Reviewed != 1 || cnt.Unreviewed != 2 || cnt.LowAttention != 1 {
		t.Fatalf("count json = %+v", cnt)
	}
	// Filters narrow the count: --unreviewed keeps the 2 unreviewed files.
	code, out, _ = runMark(t, r.dir, "list", "--count", "--json", "--unreviewed")
	if code != 0 {
		t.Fatalf("count unreviewed failed")
	}
	cnt = markCountResult{}
	if err := json.Unmarshal([]byte(out), &cnt); err != nil || cnt.Total != 2 || cnt.Reviewed != 0 || cnt.Unreviewed != 2 || cnt.LowAttention != 1 {
		t.Fatalf("count unreviewed = %+v err=%v", cnt, err)
	}
	// --low-attention narrows to the single low-attention file.
	code, out, _ = runMark(t, r.dir, "list", "--count", "--low-attention")
	if code != 0 || strings.TrimSpace(out) != "1 files" {
		t.Fatalf("count low-attention: code=%d out=%q", code, out)
	}
	// Paging does not change the counts (counts are pre-paging).
	code, out, _ = runMark(t, r.dir, "list", "--count", "--json", "--limit", "1", "--offset", "1")
	cnt = markCountResult{}
	if err := json.Unmarshal([]byte(out), &cnt); err != nil || code != 0 || cnt.Total != 3 || cnt.Reviewed != 1 || cnt.Unreviewed != 2 || cnt.LowAttention != 1 {
		t.Fatalf("count paged = %+v code=%d err=%v", cnt, code, err)
	}
	// --count mutexes exit 2.
	for _, args := range [][]string{
		{"list", "--count", "--jsonl"},
		{"list", "--count", "--stale"},
		{"list", "--count", "--scope", "master...feature/x"},
	} {
		if code, _, errs := runMark(t, r.dir, args...); code != 2 || errs == "" {
			t.Fatalf("%v: code=%d errs=%q", args, code, errs)
		}
	}
}
