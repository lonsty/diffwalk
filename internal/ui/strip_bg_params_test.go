package ui

import (
	"strconv"
	"strings"
	"testing"
)

// refStripBgParams is the old Split-based implementation kept as the
// behavioural reference for stripBgParams.
func refStripBgParams(params string) (string, bool) {
	if params == "" {
		return "", true
	}
	fields := strings.Split(params, ";")
	kept := make([]string, 0, len(fields))
	reset := false
	for i := 0; i < len(fields); i++ {
		f := fields[i]
		if f == "" {
			reset = true
			continue
		}
		n, err := strconv.Atoi(f)
		if err != nil {
			kept = append(kept, f)
			continue
		}
		switch n {
		case 0:
			reset = true
			kept = append(kept, "0")
		case 48:
			if i+1 < len(fields) {
				switch strings.SplitN(fields[i+1], ":", 2)[0] {
				case "2":
					i += 4
				case "5":
					i += 2
				default:
					i++
				}
			}
		case 49:
		case 38, 58:
			kept = append(kept, f)
			if i+1 < len(fields) {
				switch strings.SplitN(fields[i+1], ":", 2)[0] {
				case "2":
					end := i + 5
					if end > len(fields) {
						end = len(fields)
					}
					kept = append(kept, fields[i+1:end]...)
					i = end - 1
				case "5":
					end := i + 3
					if end > len(fields) {
						end = len(fields)
					}
					kept = append(kept, fields[i+1:end]...)
					i = end - 1
				default:
					kept = append(kept, fields[i+1])
					i++
				}
			}
		default:
			kept = append(kept, f)
		}
	}
	if len(kept) == 0 {
		return "", reset
	}
	return strings.Join(kept, ";"), reset
}

func TestStripBgParams(t *testing.T) {
	cases := []string{
		"", "0", "0;1", "1", "1;48;5;236;22", "48;5;236", "48;2;1;2;3",
		"48;2;1;2;3;1", "48;2;1;2", "48;2", "48", "48;5", "49", "49;1",
		"38;5;75", "38;2;0;0;0;1", "38;2;1", "38;2", "38", "38;x",
		"58;2;1;2;3", "58;5;7;1", "58", "1;48;2;0;0;0;22",
		";;", ";1;", "1;;2", "x;48;5;9;y", "48;next", "1:2", "48:5;1",
		"48;2:1;2;3;4;5", "38;2:1;2;3;4", "38;5:1;2;3", "38;abc;1",
		"48;48;48;48;48;48;48", "38;38;38;38;38;38", "49;49;49",
		"5;0;49", "0;48;5;9", "48;5;9;48;2;1;2;3",
	}
	for _, in := range cases {
		got, gotReset := stripBgParams(in)
		want, wantReset := refStripBgParams(in)
		if got != want || gotReset != wantReset {
			t.Errorf("stripBgParams(%q) = (%q, %v), want (%q, %v)", in, got, gotReset, want, wantReset)
		}
	}
	// Exhaustively compare short field sequences built from interesting tokens.
	tokens := []string{"0", "1", "48", "49", "38", "58", "2", "5", "22", "", "x", "2:1"}
	var walk func(prefix []string, depth int)
	walk = func(prefix []string, depth int) {
		if len(prefix) > 0 {
			in := strings.Join(prefix, ";")
			got, gotReset := stripBgParams(in)
			want, wantReset := refStripBgParams(in)
			if got != want || gotReset != wantReset {
				t.Fatalf("stripBgParams(%q) = (%q, %v), want (%q, %v)", in, got, gotReset, want, wantReset)
			}
		}
		if depth == 0 {
			return
		}
		for _, tok := range tokens {
			walk(append(prefix, tok), depth-1)
		}
	}
	walk(nil, 4)
}

func BenchmarkStripBgParams(b *testing.B) {
	in := "1;38;2;0;0;0;48;5;236;49;22"
	for i := 0; i < b.N; i++ {
		stripBgParams(in)
	}
}

func BenchmarkRefStripBgParams(b *testing.B) {
	in := "1;38;2;0;0;0;48;5;236;49;22"
	for i := 0; i < b.N; i++ {
		refStripBgParams(in)
	}
}
