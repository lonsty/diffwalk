package comment

import (
	"encoding/json"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestCountsAndFormat(t *testing.T) {
	byFile := map[string]Comment{
		"c1": {ID: "c1"},
		"c2": {ID: "c2"},
		"c3": {ID: "c3", Resolved: true},
		"c4": {ID: "c4", Resolved: true},
		"c5": {ID: "c5"},
	}
	outdated := map[string]bool{"c4": true, "c5": true}
	got := Count(byFile, outdated)
	if got != (Counts{Open: 2, Resolved: 1, Outdated: 2}) {
		t.Fatalf("Count = %+v", got)
	}
	if got.Total() != 5 || got.Total() != got.Open+got.Resolved+got.Outdated {
		t.Fatalf("Total identity broken: %+v", got)
	}
	if f := FormatCounts(got); f != "5 comments (2 open, 1 resolved, 2 outdated)" {
		t.Fatalf("FormatCounts = %q", f)
	}
	if f := FormatCounts(Counts{Open: 2}); f != "2 comments" {
		t.Fatalf("all-open = %q", f)
	}
	if f := FormatCounts(Counts{Open: 1}); f != "1 comment" {
		t.Fatalf("singular = %q", f)
	}
	if f := FormatCounts(Counts{Outdated: 2}); f != "2 comments (2 outdated)" {
		t.Fatalf("outdated-only = %q", f)
	}
	if f := FormatCounts(Counts{}); f != "" {
		t.Fatalf("empty = %q", f)
	}
}

func TestIDsAndAnchors(t *testing.T) {
	if AnchorKey(2, 0) != "o:2" || AnchorKey(0, 2) != "n:2" || AnchorKey(1, 1) != "n:1" {
		t.Fatal("AnchorKey mismatch")
	}
	for _, id := range []string{"c1", "c42", "c999"} {
		if !ValidID(id) || IDNum(id) == 0 {
			t.Fatalf("%q should be valid", id)
		}
	}
	for _, id := range []string{"", "c", "c0", "n:1", "x1", "c1a"} {
		if ValidID(id) {
			t.Fatalf("%q should be invalid", id)
		}
	}
	if IDNum("c12") != 12 || IDNum("bad") != 0 {
		t.Fatal("IDNum mismatch")
	}
	if NormalizeQuote("x\r") != "x" || NormalizeQuote("x") != "x" {
		t.Fatal("NormalizeQuote mismatch")
	}
	if Line(Comment{New: 5}) != 5 || Line(Comment{Old: 3}) != 3 {
		t.Fatal("Line mismatch")
	}
	if LocationShort(&Comment{New: 42}) != "new 42" || LocationShort(&Comment{Old: 40}) != "old 40" || LocationShort(&Comment{}) != "" {
		t.Fatal("LocationShort mismatch")
	}
	if OutdatedLocationLabel(Comment{New: 12}) != "was new 12" || OutdatedLocationLabel(Comment{Old: 4}) != "was old 4" || OutdatedLocationLabel(Comment{}) != "" {
		t.Fatal("OutdatedLocationLabel mismatch")
	}
	if ids := SortedIDs([]string{"c10", "c2", "c1"}); strings.Join(ids, ",") != "c1,c2,c10" {
		t.Fatalf("SortedIDs = %v", ids)
	}
}

func TestCommentBlobJSON(t *testing.T) {
	c := Comment{ID: "c1", New: 3, Quote: "x", Text: "note", Blob: "abc123"}
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var got Comment
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.Blob != "abc123" {
		t.Fatalf("blob round-trip = %q, want abc123", got.Blob)
	}
	rawNoBlob, err := json.Marshal(Comment{ID: "c2", New: 1, Text: "n"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(rawNoBlob), `"blob"`) {
		t.Fatalf("empty blob should be omitted: %s", rawNoBlob)
	}
}

func TestNoUIMDependencies(t *testing.T) {
	pkg, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("go", "list", "-deps", pkg).CombinedOutput()
	if err != nil {
		t.Fatalf("go list -deps: %v\n%s", err, out)
	}
	for _, dep := range strings.Split(string(out), "\n") {
		for _, bad := range []string{"charmbracelet/bubbletea", "charmbracelet/lipgloss", "charmbracelet/x/ansi"} {
			if strings.HasPrefix(dep, bad) {
				t.Fatalf("internal/comment depends on UI package %s", dep)
			}
		}
	}
}
