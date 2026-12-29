package diff

import (
	"path"
	"strings"
	"testing"
)

// legacyMatch is the pre-compile reference matcher using raw path.Match on
// string segments.
type legacyRule struct {
	segs     []string
	negate   bool
	dirOnly  bool
	anchored bool
}

func legacyParse(text string) []legacyRule {
	var rules []legacyRule
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		rule := legacyRule{}
		if strings.HasPrefix(line, "!") {
			rule.negate = true
			line = line[1:]
		}
		if strings.HasSuffix(line, "/") {
			rule.dirOnly = true
			line = strings.TrimRight(line, "/")
		}
		if strings.Contains(line, "/") {
			rule.anchored = true
			line = strings.TrimPrefix(line, "/")
		}
		if line == "" {
			continue
		}
		for _, seg := range strings.Split(line, "/") {
			if seg == "" {
				continue
			}
			rule.segs = append(rule.segs, seg)
		}
		if len(rule.segs) > 0 {
			rules = append(rules, rule)
		}
	}
	return rules
}

func legacyMatchSegs(pat, p []string) (ok, exact bool) {
	if len(pat) == 0 {
		return true, len(p) == 0
	}
	if pat[0] == "**" {
		if ok, exact := legacyMatchSegs(pat[1:], p); ok {
			return true, exact
		}
		if len(p) > 0 {
			if ok, exact := legacyMatchSegs(pat, p[1:]); ok {
				return true, exact
			}
		}
		return false, false
	}
	if len(p) == 0 {
		return false, false
	}
	m, err := path.Match(pat[0], p[0])
	if err != nil || !m {
		return false, false
	}
	return legacyMatchSegs(pat[1:], p[1:])
}

func legacyMatch(rules []legacyRule, p string) bool {
	if len(rules) == 0 || p == "" {
		return false
	}
	segs := strings.Split(strings.TrimPrefix(p, "/"), "/")
	for i := len(rules) - 1; i >= 0; i-- {
		rule := rules[i]
		matchFrom := func(pat, pp []string) bool {
			ok, exact := legacyMatchSegs(pat, pp)
			if !ok {
				return false
			}
			if rule.dirOnly {
				return !exact
			}
			return true
		}
		matched := false
		if rule.anchored {
			matched = matchFrom(rule.segs, segs)
		} else {
			for j := range segs {
				if matchFrom(rule.segs, segs[j:]) {
					matched = true
					break
				}
			}
		}
		if matched {
			return !rule.negate
		}
	}
	return false
}

func TestIgnoreCompiledMatchParity(t *testing.T) {
	patternSets := []string{
		"*.sum\n*_test.go\ngo.sum\n",
		"build/\n!build/keep.txt\n**/gen/**\ndocs/*.md\n",
		"a?c\n[ab]x\n\\*literal\n*.min.*\n!important.sum\n",
		"deep/**/file.txt\n*.lock\nvendor/\n",
	}
	paths := []string{
		"go.sum", "x.sum", "a.sum", "pkg/a_test.go", "a_test.go", "_test.go",
		"build/out.o", "build/keep.txt", "src/gen/x.go", "gen/y.go",
		"docs/readme.md", "docs/sub/a.md", "abc", "axc", "[ab]x", "ax", "bx",
		"*literal", "app.min.js", "app.min.css", "deep/file.txt",
		"deep/a/b/file.txt", "vendor/pkg/x.go", "vendor", "README.md", "", ".gitignore",
	}
	for _, ps := range patternSets {
		got := ParseIgnoreRules(ps)
		want := legacyParse(ps)
		for _, p := range paths {
			// Match takes a slash-separated relative path.
			if g, w := got.Match(p), legacyMatch(want, p); g != w {
				t.Fatalf("patterns %q path %q: compiled=%v legacy=%v", ps, p, g, w)
			}
		}
	}
}

func TestIgnoreDefaultRulesCompiledMatchParity(t *testing.T) {
	ps := DefaultIgnoreFile()
	got := DefaultIgnoreRules()
	want := legacyParse(ps)
	paths := []string{
		"go.sum", "package-lock.json", "sub/foo.pb.go", "pkg/a_test.go",
		"main.go", "README.md", "sub/uv.lock", "yarn.lock",
	}
	for _, p := range paths {
		if g, w := got.Match(p), legacyMatch(want, p); g != w {
			t.Fatalf("default rule path %q: compiled=%v legacy=%v", p, g, w)
		}
	}
}

func TestCompileSegClassifiesSimpleForms(t *testing.T) {
	cases := []struct {
		seg  string
		kind segKind
	}{
		{"go.sum", segLiteral}, {"*.sum", segSuffixStar}, {"x*", segPrefixStar},
		{"*x*", segContainsStar}, {"**", segDoubleStar}, {"a?b", segGlob},
		{"[ab]", segGlob}, {"a*b*c", segGlob}, {"a*b", segGlob}, {`a\b`, segGlob},
	}
	for _, tc := range cases {
		if c := compileSeg(tc.seg); c.kind != tc.kind {
			t.Fatalf("compileSeg(%q) kind=%d want %d", tc.seg, c.kind, tc.kind)
		}
	}
}
