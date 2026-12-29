package ui

import (
	"reflect"
	"strings"
	"testing"
)

// oldParseDiffMeta is the pre-change two-pass reference: probe for unified,
// then parse until first match and parse all lines again.
func oldParseDiffMeta(plain []string, width int) []diffLineMeta {
	if len(plain) == 0 {
		return nil
	}
	var out []diffLineMeta
	sideBySide := false
	for _, ln := range plain {
		if strings.HasPrefix(ln, "│") {
			sideBySide = true
			break
		}
	}
	if sideBySide {
		out = parseSideBySideMeta(plain, width)
	} else {
		hasUnified := false
		for _, ln := range plain {
			if _, ok := parseUnifiedMeta(ln); ok {
				hasUnified = true
				break
			}
		}
		if hasUnified {
			out = parseUnifiedMetaLines(plain)
		} else {
			out = parseRawUnifiedMeta(plain)
		}
	}
	markGroupEnds(out)
	return out
}

func TestParseDiffMetaSinglePassMatchesReference(t *testing.T) {
	cases := []struct {
		name  string
		plain []string
		width int
	}{
		{
			name: "unified",
			plain: []string{
				"@@ -1,3 +1,3 @@",
				"  1 ⋮  1 │alpha",
				"  2 ⋮    │removed",
				"    ⋮  2 │added",
				"  3 ⋮  3 │omega",
			},
			width: 100,
		},
		{
			name: "raw unified",
			plain: []string{
				"@@ -1,2 +1,2 @@",
				" line one",
				"-old",
				"+new",
				`\ No newline`,
			},
			width: 80,
		},
		{
			name: "side by side",
			plain: []string{
				"@@ -1,2 +1,2 @@",
				"│  1 │alpha                         │  1 │alpha",
				"│  2 │old                           │  2 │new",
			},
			width: 80,
		},
		{
			name:  "empty",
			plain: nil,
			width: 80,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := parseDiffMeta(tc.plain, tc.width)
			want := oldParseDiffMeta(tc.plain, tc.width)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("parseDiffMeta mismatch:\n got=%+v\nwant=%+v", got, want)
			}
		})
	}
}
