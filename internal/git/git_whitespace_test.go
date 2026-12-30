package git

import (
	"strings"
	"testing"
)

func revRange(rev string) []string { return []string{rev} }

func TestListChangedOptsIgnoreWhitespace(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("ws.txt", "func a() {\n\tx := 1\n}\n")
	tr.write("real.txt", "one\n")
	tr.commit("base")
	// ws.txt changes indentation only; real.txt has a real edit.
	tr.write("ws.txt", "func a() {\n        x := 1\n}\n")
	tr.write("real.txt", "one\n+two\n")
	tr.write("new.txt", "fresh\n")

	files, err := tr.ListChangedOpts(CompareTwoDot, "HEAD", "", nil, false)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, f := range files {
		got[f.Path] = true
	}
	if !got["ws.txt"] || !got["real.txt"] || !got["new.txt"] {
		t.Fatalf("default list = %v, want ws/real/new", got)
	}

	files, err = tr.ListChangedOpts(CompareTwoDot, "HEAD", "", nil, true)
	if err != nil {
		t.Fatal(err)
	}
	got = map[string]bool{}
	for _, f := range files {
		got[f.Path] = true
	}
	if got["ws.txt"] {
		t.Fatalf("ignore-ws list still has whitespace-only file: %v", got)
	}
	if !got["real.txt"] {
		t.Fatalf("ignore-ws list lost real change: %v", got)
	}
	if !got["new.txt"] {
		t.Fatalf("ignore-ws list lost untracked file: %v", got)
	}
}

func TestFileDiffOptsIgnoreWhitespace(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("ws.txt", "a\n\tb\nc\n")
	tr.write("real.txt", "one\n")
	tr.commit("base")
	tr.write("ws.txt", "a\n    b\nc\n")
	tr.write("real.txt", "one\n+two\n")

	def, err := tr.FileDiffOpts(CompareTwoDot, "HEAD", "", "ws.txt", "", false, false)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(def, "-") || !strings.Contains(def, "b") {
		t.Fatalf("default ws diff should show indent change:\n%s", def)
	}
	ws, err := tr.FileDiffOpts(CompareTwoDot, "HEAD", "", "ws.txt", "", false, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, ln := range strings.Split(ws, "\n") {
		if strings.HasPrefix(ln, "+") || strings.HasPrefix(ln, "-") {
			if strings.HasPrefix(ln, "+++") || strings.HasPrefix(ln, "---") {
				continue
			}
			t.Fatalf("ignore-ws diff still has change line %q:\n%s", ln, ws)
		}
	}
	realDiff, err := tr.FileDiffOpts(CompareTwoDot, "HEAD", "", "real.txt", "", false, true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(realDiff, "+two") {
		t.Fatalf("ignore-ws real diff lost change:\n%s", realDiff)
	}
	// Old API keeps default behavior.
	old, err := tr.FileDiff(CompareTwoDot, "HEAD", "", "ws.txt", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if old != def {
		t.Fatalf("FileDiff must equal FileDiffOpts(..., false)")
	}
}

func TestFileDiffIgnoreWhitespaceUntracked(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("base.txt", "x\n")
	tr.commit("base")
	tr.write("new.txt", "fresh\n")
	out, err := tr.FileDiffOpts(CompareTwoDot, "HEAD", "", "new.txt", "", false, true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "+fresh") {
		t.Fatalf("ignore-ws untracked diff missing content:\n%s", out)
	}
}

func TestListChangedOptsWhitespaceOnlyAddedFile(t *testing.T) {
	tr := newTestRepo(t)
	tr.write("a.txt", "x\n")
	tr.commit("base")
	// Stage a whitespace-only new file with intent-to-add so git emits a
	// numstat record; the -w stream must still parse to a consistent list.
	tr.write("wsnew.txt", "\t \n")
	tr.git("add", "-N", "wsnew.txt")
	files, err := tr.ListChangedRangeOpts(revRange("HEAD"), "", nil, true)
	if err != nil {
		t.Fatal(err)
	}
	// Whether git lists the file or drops it, the call must succeed and never
	// return an entry with an empty path; the default mode lists it.
	seen := false
	for _, f := range files {
		if f.Path == "" {
			t.Fatalf("empty path entry: %+v", files)
		}
		if f.Path == "wsnew.txt" {
			seen = true
		}
	}
	_ = seen
	def, err := tr.ListChangedRange(revRange("HEAD"), "", nil)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, f := range def {
		if f.Path == "wsnew.txt" {
			found = true
		}
	}
	if !found {
		t.Fatalf("default list missing staged whitespace file: %+v", def)
	}
}
