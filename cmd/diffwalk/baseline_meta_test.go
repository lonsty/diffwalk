package main

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestBaselineRecordedExposedInReviewAndMarkList drives the store's recorded
// baseline (written by comment/mark creation and the TUI) through comment
// review's text, JSON, JSONL and Markdown outputs and through mark list
// --json / --jsonl.
func TestBaselineRecordedExposedInReviewAndMarkList(t *testing.T) {
	r := newReviewRepo(t)
	baseCommit := strings.TrimSpace(gitOut(t, r.dir, "rev-parse", "master"))
	short := baseCommit[:8]
	// No writes yet: review JSON omits baseline, text says (none), markdown
	// says (none), mark list JSON omits it.
	code, out, errs := r.run(t, "", "review", "--json")
	if code != 0 {
		t.Fatalf("review json: code=%d stderr=%q", code, errs)
	}
	var res reviewResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("review json: %v\n%s", err, out)
	}
	if res.Baseline != "" || strings.Contains(out, `"baseline"`) {
		t.Fatalf("baseline should be absent before any write: %+v\n%s", res, out)
	}
	code, out, _ = r.run(t, "", "review")
	if code != 0 || !strings.Contains(out, "baseline: (none)\n") {
		t.Fatalf("review text baseline (none): code=%d\n%s", code, out)
	}
	code, out, _ = r.run(t, "", "review", "--markdown")
	if code != 0 || !strings.Contains(out, "- baseline: (none)\n") {
		t.Fatalf("review markdown baseline (none): code=%d\n%s", code, out)
	}
	code, out, errs = runMark(t, r.dir, "list", "--json")
	if code != 0 {
		t.Fatalf("mark list json: code=%d stderr=%q", code, errs)
	}
	if strings.Contains(out, `"baseline"`) {
		t.Fatalf("mark list json should omit baseline before any write:\n%s", out)
	}

	// A review mark records the scope's baseline commit.
	if code, _, errs := runMark(t, r.dir, "add", "a.txt"); code != 0 {
		t.Fatalf("mark add: code=%d stderr=%q", code, errs)
	}
	code, out, errs = r.run(t, "", "review")
	if code != 0 {
		t.Fatalf("review text: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(out, "baseline: "+short+"\n") || strings.Contains(out, "baseline: (none)") {
		t.Fatalf("review text baseline missing:\n%s", out)
	}
	// The baseline line sits after marks, before the first file row.
	iMarks := strings.Index(out, "marks   :")
	iBase := strings.Index(out, "baseline: ")
	iFile := strings.Index(out, "reviewed  M  a.txt")
	if !(iMarks >= 0 && iMarks < iBase && iBase < iFile) {
		t.Fatalf("baseline line order wrong: marks=%d baseline=%d file=%d\n%s", iMarks, iBase, iFile, out)
	}

	code, out, errs = r.run(t, "", "review", "--json")
	if code != 0 {
		t.Fatalf("review json: code=%d stderr=%q", code, errs)
	}
	res = reviewResult{}
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("review json: %v\n%s", err, out)
	}
	if res.Baseline != short {
		t.Fatalf("review baseline = %q, want %q", res.Baseline, short)
	}

	code, out, errs = r.run(t, "", "review", "--jsonl")
	if code != 0 {
		t.Fatalf("review jsonl: code=%d stderr=%q", code, errs)
	}
	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	var header reviewHeaderLineJSON
	if err := json.Unmarshal([]byte(lines[0]), &header); err != nil {
		t.Fatalf("review jsonl header: %v\n%s", err, lines[0])
	}
	if header.Baseline != short {
		t.Fatalf("jsonl header baseline = %q, want %q", header.Baseline, short)
	}

	// The header line is padded to the 8-character label width (colon at
	// column 9, aligned with marks/comments/check), so the text says
	// "baseline: <short>" with no space before the colon.
	for _, line := range strings.Split(out, "\n") {
		if strings.HasPrefix(line, "baseline") && !strings.HasPrefix(line, "baseline: "+short) {
			t.Fatalf("baseline header line misaligned: %q", line)
		}
	}

	code, out, errs = r.run(t, "", "review", "--markdown")
	if code != 0 {
		t.Fatalf("review markdown: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(out, "- baseline: `"+short+"`\n") {
		t.Fatalf("markdown baseline missing:\n%s", out)
	}
	iCmp := strings.Index(out, "- compare: two-dot\n")
	iMdBase := strings.Index(out, "- baseline: `"+short+"`")
	iMdMarks := strings.Index(out, "- marks:")
	if !(iCmp >= 0 && iCmp < iMdBase && iMdBase < iMdMarks) {
		t.Fatalf("markdown baseline order wrong: compare=%d baseline=%d marks=%d\n%s", iCmp, iMdBase, iMdMarks, out)
	}

	// mark list --json carries the same short baseline; --jsonl stays
	// file-row only.
	code, out, errs = runMark(t, r.dir, "list", "--json")
	if code != 0 {
		t.Fatalf("mark list json: code=%d stderr=%q", code, errs)
	}
	var markRes markListResult
	if err := json.Unmarshal([]byte(out), &markRes); err != nil {
		t.Fatalf("mark list json: %v\n%s", err, out)
	}
	if markRes.Baseline != short {
		t.Fatalf("mark list baseline = %q, want %q", markRes.Baseline, short)
	}
	code, out, errs = runMark(t, r.dir, "list", "--jsonl")
	if code != 0 || strings.Contains(out, "baseline") {
		t.Fatalf("mark list jsonl changed: code=%d out=%q errs=%q", code, out, errs)
	}
}

// TestBaselineFromCommentRecordsScopeBaseline ensures a comment write also
// records the scope baseline that review and mark list then expose.
func TestBaselineFromCommentRecordsScopeBaseline(t *testing.T) {
	r := newReviewRepo(t)
	baseCommit := strings.TrimSpace(gitOut(t, r.dir, "rev-parse", "master"))
	short := baseCommit[:8]
	r.seedComment(t, "root note")
	code, out, errs := r.run(t, "", "review", "--json")
	if code != 0 {
		t.Fatalf("review json: code=%d stderr=%q", code, errs)
	}
	var res reviewResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("review json: %v\n%s", err, out)
	}
	if res.Baseline != short {
		t.Fatalf("review baseline after comment write = %q, want %q", res.Baseline, short)
	}
	code, out, errs = runMark(t, r.dir, "list", "--json")
	if code != 0 {
		t.Fatalf("mark list json: code=%d stderr=%q", code, errs)
	}
	var markRes markListResult
	if err := json.Unmarshal([]byte(out), &markRes); err != nil {
		t.Fatalf("mark list json: %v\n%s", err, out)
	}
	if markRes.Baseline != short {
		t.Fatalf("mark list baseline after comment write = %q, want %q", markRes.Baseline, short)
	}
}

// TestShortBaselineHexGuard: only hex object ids are shortened to 8 chars;
// a non-hex stored value is returned as recorded rather than truncated.
func TestShortBaselineHexGuard(t *testing.T) {
	if got := shortBaseline("0123456789abcdef0123456789abcdef01234567"); got != "01234567" {
		t.Fatalf("hex baseline = %q, want 01234567", got)
	}
	if got := shortBaseline("abc"); got != "abc" {
		t.Fatalf("short hex baseline = %q, want abc", got)
	}
	if got := shortBaseline("feature/long-name"); got != "feature/long-name" {
		t.Fatalf("non-hex baseline = %q, want full value", got)
	}
	if got := shortBaseline(""); got != "" {
		t.Fatalf("empty baseline = %q, want empty", got)
	}
}
