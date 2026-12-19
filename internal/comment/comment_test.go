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
	for _, id := range []string{"abcdefga", "7k2m6qxa", "22222222"} {
		if !ValidID(id) {
			t.Fatalf("%q should be valid", id)
		}
	}
	for _, id := range []string{"", "c", "c0", "c123456", "n:1", "x1abcdef", "c1a", "ABCDEFGH", "12345678", "c1234567"} {
		if ValidID(id) {
			t.Fatalf("%q should be invalid", id)
		}
	}
	seen := map[string]bool{}
	for i := 0; i < 100; i++ {
		id := NewID()
		if !ValidID(id) {
			t.Fatalf("NewID returned invalid id %q", id)
		}
		if seen[id] {
			t.Fatalf("NewID repeated %q", id)
		}
		seen[id] = true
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
	if ids := SortedIDs([]string{"cbbb", "caaa", "cbbb2"}); strings.Join(ids, ",") != "caaa,cbbb,cbbb2" {
		t.Fatalf("SortedIDs = %v", ids)
	}
}

func TestCommentBlobJSON(t *testing.T) {
	c := Comment{ID: "7k2m6qxa", New: 3, Quote: "x", Blob: "abc123", Messages: []Message{{Seq: 1, Author: "ann", Body: "note"}}}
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
	if got.RootText() != "note" || got.RootAuthor() != "ann" {
		t.Fatalf("thread round-trip = %+v", got)
	}
	rawNoBlob, err := json.Marshal(Comment{ID: "7k2m6qxa", New: 1, Messages: []Message{{Seq: 1, Body: "n"}}})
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

func TestThreadHelpers(t *testing.T) {
	c := Comment{
		Messages: []Message{
			{Seq: 1, Author: "ann", Source: SourceHuman, Body: "root"},
			{Seq: 2, Author: "Claude", Source: SourceClaude, Body: "reply"},
		},
	}
	if c.RootText() != "root" || c.RootAuthor() != "ann" {
		t.Fatalf("root = %q/%q", c.RootText(), c.RootAuthor())
	}
	if (Comment{}).RootText() != "" || (Comment{}).RootAuthor() != "" {
		t.Fatal("empty thread should have empty root")
	}
}
