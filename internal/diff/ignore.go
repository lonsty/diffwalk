package diff

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// IgnoreRules decides whether a repository-relative path is a low-attention
// file (lock files, generated code, tests and anything else the user does not
// want to review). The syntax follows .gitignore: one pattern per line, "#"
// starts a comment, "!" negates, a trailing "/" matches directories, a pattern
// containing "/" is anchored to the repository root, and a pattern without
// "/" matches at any depth. Later rules override earlier ones.
type IgnoreRules struct {
	rules []ignoreRule
}

type ignoreRule struct {
	segs     []compiledSeg
	negate   bool
	dirOnly  bool
	anchored bool
	line     int    // 1-based line number in the source text
	text     string // trimmed source line as written
	source   string // "default", "file" (global config) or "repo"
}

// IgnoreRuleInfo describes one parsed rule for listings such as
// `diffwalk ignore rules`.
type IgnoreRuleInfo struct {
	Line     int    `json:"line"`
	Pattern  string `json:"pattern"`
	Negate   bool   `json:"negate"`
	DirOnly  bool   `json:"dirOnly"`
	Anchored bool   `json:"anchored"`
	Source   string `json:"source,omitempty"`
}

// IgnoreMatch is the rule that decided a path's low-attention state: the last
// matching rule. Negate reports that the rule is a ! exclusion (so the path is
// not low-attention).
type IgnoreMatch struct {
	Line    int    `json:"line"`
	Pattern string `json:"pattern"`
	Negate  bool   `json:"negate"`
	Source  string `json:"source,omitempty"`
}

// segKind is the precompiled match strategy for one pattern segment. Literal
// and simple star patterns skip path.Match's glob parsing per path segment.
type segKind uint8

const (
	segLiteral segKind = iota
	segPrefixStar
	segSuffixStar
	segContainsStar
	segDoubleStar
	segGlob
)

type compiledSeg struct {
	kind segKind
	text string // literal text, or the literal part for star patterns
	raw  string // original segment for segGlob
}

// compileSeg classifies a pattern segment. Simple forms (literal, a single
// leading/trailing/both-star wildcard without other metacharacters) get a fast
// string match equivalent to path.Match; everything else stays segGlob.
func compileSeg(seg string) compiledSeg {
	if seg == "**" {
		return compiledSeg{kind: segDoubleStar, raw: seg}
	}
	if strings.ContainsAny(seg, "?[\\") {
		return compiledSeg{kind: segGlob, raw: seg}
	}
	n := strings.Count(seg, "*")
	switch n {
	case 0:
		return compiledSeg{kind: segLiteral, text: seg, raw: seg}
	case 1:
		if strings.HasPrefix(seg, "*") {
			return compiledSeg{kind: segSuffixStar, text: seg[1:], raw: seg}
		}
		if strings.HasSuffix(seg, "*") {
			return compiledSeg{kind: segPrefixStar, text: seg[:len(seg)-1], raw: seg}
		}
		return compiledSeg{kind: segGlob, raw: seg}
	case 2:
		if strings.HasPrefix(seg, "*") && strings.HasSuffix(seg, "*") {
			return compiledSeg{kind: segContainsStar, text: seg[1 : len(seg)-1], raw: seg}
		}
		return compiledSeg{kind: segGlob, raw: seg}
	default:
		return compiledSeg{kind: segGlob, raw: seg}
	}
}

func matchSeg(c compiledSeg, s string) bool {
	switch c.kind {
	case segLiteral:
		return s == c.text
	case segPrefixStar:
		return strings.HasPrefix(s, c.text)
	case segSuffixStar:
		return strings.HasSuffix(s, c.text)
	case segContainsStar:
		return strings.Contains(s, c.text)
	default:
		m, err := path.Match(c.raw, s)
		return err == nil && m
	}
}

// defaultIgnoreHeader is written at the top of the generated default config so
// the file is self-explanatory when the user edits it.
const defaultIgnoreHeader = `# diffwalk ignore rules — low-attention files hidden from the change tree.
# The syntax follows .gitignore:
#   - one pattern per line; lines starting with # are comments
#   - !pattern negates an earlier match
#   - a trailing / matches directories and everything inside them
#   - a pattern containing / is anchored to the repository root
#   - a pattern without / matches a file or directory at any depth
#   - *, ? and ** are wildcards; the last matching rule wins
# This file replaces the built-in defaults when present.
# Delete it to fall back to the built-in defaults.

# Lock files and dependency manifests
*.sum
*.lock
go.sum
package-lock.json
yarn.lock
pnpm-lock.yaml
uv.lock
Cargo.lock

# Generated code and minified assets
*.pb.go
*.gen.go
*.min.js
*.min.css

# Test files
*_test.go
`

// DefaultIgnoreFile returns the commented default ignore configuration. It is
// what WriteDefaultIgnoreFile writes for the user to edit.
func DefaultIgnoreFile() string { return defaultIgnoreHeader }

// RepoIgnoreName is the per-repository ignore file read from the work tree
// root. Its rules are appended after the global/default rules, so a local
// rule can override a built-in or global one.
const RepoIgnoreName = ".diffwalkignore"

// defaultRepoIgnoreTemplate is the commented template written to a
// repository-local .diffwalkignore by `diffwalk ignore init --repo`. It is
// all comments (no active rules), so creating it never changes which files are
// low-attention until the user uncomments or adds a pattern.
const defaultRepoIgnoreTemplate = `# diffwalk repository ignore rules (.diffwalkignore)
# Low-attention files hidden from the change tree for this repository only.
# These rules are appended after the global config (or the built-in defaults),
# so a rule here wins over an earlier one and !pattern re-enables a file.
# The syntax follows .gitignore:
#   - one pattern per line; lines starting with # are comments
#   - !pattern negates an earlier match
#   - a trailing / matches directories and everything inside them
#   - a pattern containing / is anchored to the repository root
#   - a pattern without / matches a file or directory at any depth
#   - *, ? and ** are wildcards; the last matching rule wins
#
# Examples (uncomment to use):
# !go.sum
# *.min.js
# generated/
# vendor/
`

// RepoIgnoreTemplate returns the commented template written to a repository
// .diffwalkignore file.
func RepoIgnoreTemplate() string { return defaultRepoIgnoreTemplate }

// RepoIgnorePath returns the per-repository ignore file path for repoDir, or
// "" when repoDir is empty.
func RepoIgnorePath(repoDir string) string {
	if repoDir == "" {
		return ""
	}
	return filepath.Join(repoDir, RepoIgnoreName)
}

// DefaultIgnoreRules returns the built-in rules, parsed from the same content
// that DefaultIgnoreFile writes so the two can never drift apart.
func DefaultIgnoreRules() *IgnoreRules {
	return ParseIgnoreRulesWithSource(DefaultIgnoreFile(), "default")
}

// ParseIgnoreRules parses .gitignore-style rules. Invalid patterns are
// ignored rather than failing the whole file.
func ParseIgnoreRules(text string) *IgnoreRules {
	return ParseIgnoreRulesWithSource(text, "")
}

// ParseIgnoreRulesWithSource parses .gitignore-style rules and tags every
// rule with the given source ("default", "file" or "repo").
func ParseIgnoreRulesWithSource(text, source string) *IgnoreRules {
	r := &IgnoreRules{}
	for idx, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		rule := ignoreRule{line: idx + 1, text: line, source: source}
		if strings.HasPrefix(line, "!") {
			rule.negate = true
			line = line[1:]
		}
		if strings.HasSuffix(line, "/") {
			rule.dirOnly = true
			line = strings.TrimRight(line, "/")
		}
		// A pattern containing a slash is anchored to the repository root;
		// a leading slash only anchors and is not part of the path.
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
			rule.segs = append(rule.segs, compileSeg(seg))
		}
		if len(rule.segs) == 0 {
			continue
		}
		r.rules = append(r.rules, rule)
	}
	return r
}

// Match reports whether path (repository-relative, slash-separated) is a
// low-attention file under these rules. The last matching rule wins.
func (r *IgnoreRules) Match(p string) bool {
	m, ok := r.MatchInfo(p)
	return ok && !m.Negate
}

// MatchInfo reports the last rule that matches p (the one that decides its
// low-attention state) and whether any rule matched at all. p is
// repository-relative and slash-separated.
func (r *IgnoreRules) MatchInfo(p string) (IgnoreMatch, bool) {
	if r == nil || len(r.rules) == 0 || p == "" {
		return IgnoreMatch{}, false
	}
	segs := strings.Split(strings.TrimPrefix(filepath.ToSlash(p), "/"), "/")
	for i := len(r.rules) - 1; i >= 0; i-- {
		rule := r.rules[i]
		if rule.matches(segs) {
			return IgnoreMatch{Line: rule.line, Pattern: rule.text, Negate: rule.negate, Source: rule.source}, true
		}
	}
	return IgnoreMatch{}, false
}

// Rules returns every parsed rule in file order with its source line and
// pattern text.
func (r *IgnoreRules) Rules() []IgnoreRuleInfo {
	if r == nil || len(r.rules) == 0 {
		return nil
	}
	out := make([]IgnoreRuleInfo, 0, len(r.rules))
	for _, rule := range r.rules {
		out = append(out, IgnoreRuleInfo{
			Line: rule.line, Pattern: rule.text, Negate: rule.negate,
			DirOnly: rule.dirOnly, Anchored: rule.anchored, Source: rule.source,
		})
	}
	return out
}

func (r ignoreRule) matches(path []string) bool {
	if r.anchored {
		return r.matchFrom(r.segs, path)
	}
	for i := range path {
		if r.matchFrom(r.segs, path[i:]) {
			return true
		}
	}
	return false
}

func (r ignoreRule) matchFrom(pat []compiledSeg, p []string) bool {
	ok, exact := matchCompiledSegs(pat, p)
	if !ok {
		return false
	}
	if r.dirOnly {
		return !exact // matched a directory prefix, not a file itself
	}
	return true
}

// matchCompiledSegs matches pattern segments against path segments from the
// start. A pattern that ends before the path does still matches: the remaining
// path is treated as the contents of a matched directory. exact reports
// whether the pattern consumed the whole path.
func matchCompiledSegs(pat []compiledSeg, p []string) (ok, exact bool) {
	if len(pat) == 0 {
		return true, len(p) == 0
	}
	if pat[0].kind == segDoubleStar {
		if ok, exact := matchCompiledSegs(pat[1:], p); ok {
			return true, exact
		}
		if len(p) > 0 {
			if ok, exact := matchCompiledSegs(pat, p[1:]); ok {
				return true, exact
			}
		}
		return false, false
	}
	if len(p) == 0 {
		return false, false
	}
	if !matchSeg(pat[0], p[0]) {
		return false, false
	}
	return matchCompiledSegs(pat[1:], p[1:])
}

// IgnoreConfigPath returns the global ignore configuration path:
// $XDG_CONFIG_HOME/diffwalk/ignore, or ~/.config/diffwalk/ignore when
// XDG_CONFIG_HOME is unset or empty.
func IgnoreConfigPath() string {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, "diffwalk", "ignore")
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".config", "diffwalk", "ignore")
}

// LoadIgnoreRules reads the user rules from path. A missing file is not an
// error and falls back to the built-in defaults. An existing file replaces
// the defaults entirely. An unreadable file still returns the defaults along
// with the error so the caller can keep working and report it.
func LoadIgnoreRules(path string) (*IgnoreRules, error) {
	if path == "" {
		return DefaultIgnoreRules(), nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return DefaultIgnoreRules(), nil
		}
		return DefaultIgnoreRules(), err
	}
	return ParseIgnoreRulesWithSource(string(data), "file"), nil
}

// Merge returns a new rule set with r's rules followed by other's rules, so
// the other set's rules (the repository-local ones) win on the same path.
// Both inputs are left untouched; nil or empty inputs are safe.
func (r *IgnoreRules) Merge(other *IgnoreRules) *IgnoreRules {
	out := &IgnoreRules{}
	if r != nil {
		out.rules = append(out.rules, r.rules...)
	}
	if other != nil {
		out.rules = append(out.rules, other.rules...)
	}
	return out
}

// IgnoreLayers is the result of loading the layered ignore configuration:
// the global layer (the user config file, or the built-in defaults when that
// file is missing), the repository-local .diffwalkignore layer when present,
// and the effective rules (Global followed by Repo).
type IgnoreLayers struct {
	Global    *IgnoreRules
	Repo      *IgnoreRules // nil when no repository-local file exists
	Effective *IgnoreRules
}

// LoadIgnoreLayers reads both ignore layers for repoDir: the global rules from
// globalPath (falling back to the built-in defaults when globalPath is missing)
// and, when repoDir is non-empty and .diffwalkignore exists there, the local
// rules tagged with source "repo". Effective is always Global merged with Repo
// so callers can keep working even when an error is reported. Global read
// errors are returned together with the base defaults, matching
// LoadIgnoreRules; an unreadable local file or a directory at its path is
// joined into the returned error and leaves Repo nil.
func LoadIgnoreLayers(globalPath, repoDir string) (IgnoreLayers, error) {
	base, gerr := LoadIgnoreRules(globalPath)
	layers := IgnoreLayers{Global: base, Effective: base}
	repoPath := RepoIgnorePath(repoDir)
	if repoPath == "" {
		return layers, gerr
	}
	info, serr := os.Stat(repoPath)
	if serr != nil {
		if errors.Is(serr, os.ErrNotExist) {
			return layers, gerr
		}
		return layers, errors.Join(gerr, serr)
	}
	if info.IsDir() {
		return layers, errors.Join(gerr, fmt.Errorf("repo ignore config %s is a directory", repoPath))
	}
	data, rerr := os.ReadFile(repoPath)
	if rerr != nil {
		return layers, errors.Join(gerr, rerr)
	}
	local := ParseIgnoreRulesWithSource(string(data), "repo")
	layers.Repo = local
	layers.Effective = base.Merge(local)
	return layers, gerr
}

// LoadEffectiveIgnoreRules returns the rules that apply in repoDir: the
// global config rules (or the built-in defaults when globalPath is missing)
// followed by the repository-local .diffwalkignore rules when that file
// exists. It is LoadIgnoreLayers reduced to the merged effective rules.
func LoadEffectiveIgnoreRules(globalPath, repoDir string) (*IgnoreRules, error) {
	layers, err := LoadIgnoreLayers(globalPath, repoDir)
	return layers.Effective, err
}

// WriteDefaultIgnoreFile writes the commented default rules to path, creating
// parent directories as needed. It never overwrites an existing file: a
// conflict is reported as an error wrapping os.ErrExist.
func WriteDefaultIgnoreFile(path string) error {
	if path == "" {
		return fmt.Errorf("cannot determine the ignore config path")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%w: %s", os.ErrExist, path)
		}
		return err
	}
	if _, err := f.WriteString(DefaultIgnoreFile()); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// WriteRepoIgnoreFile writes the commented repository ignore template to
// repoDir/.diffwalkignore. It never overwrites an existing file: a conflict
// is reported as an error wrapping os.ErrExist. The repository directory must
// already exist; no parent directories are created.
func WriteRepoIgnoreFile(repoDir string) error {
	path := RepoIgnorePath(repoDir)
	if path == "" {
		return fmt.Errorf("cannot determine the repository ignore config path")
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("%w: %s", os.ErrExist, path)
		}
		return err
	}
	if _, err := f.WriteString(RepoIgnoreTemplate()); err != nil {
		f.Close()
		os.Remove(path) // do not leave a partial file that blocks a retry
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(path)
		return err
	}
	return nil
}
