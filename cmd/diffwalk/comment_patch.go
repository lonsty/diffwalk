package main

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/lonsty/diffwalk/internal/comment"
	"github.com/lonsty/diffwalk/internal/git"
)

// Patch excerpt limits shared by Markdown and JSON exports.
const (
	patchMaxHunks = 3
	patchMaxLines = 60
)

// filePatchProvider loads a file's unified diff once and extracts the hunk
// covering a comment's anchor line. It is safe for repeated calls (cached per
// path) and returns "" when the file has no diff in the current range.
type filePatchProvider struct {
	repo    *git.Repository
	spec    scopeSpec
	oldPath map[string]string
	diffs   map[string]string
	loaded  bool
	// unavailable is true when the scope is not derived from the work tree,
	// so no diff can be produced for it.
	unavailable bool
}

// newFilePatchProvider builds a provider for the export's scope. A scope
// without a derivable comparison (explicit --scope) returns a provider that
// answers "" and reports unavailable (the caller warns once).
func newFilePatchProvider(repo *git.Repository, spec scopeSpec) *filePatchProvider {
	p := &filePatchProvider{repo: repo, spec: spec, oldPath: map[string]string{}, diffs: map[string]string{}}
	if repo == nil || !spec.derived {
		p.unavailable = true
		return p
	}
	return p
}

// loadOldPaths records rename sources for the files of the derived range so
// FileDiffOpts is called with the old path of renames.
func (p *filePatchProvider) loadOldPaths() {
	if p.loaded {
		return
	}
	p.loaded = true
	files, err := p.repo.ListChanged(p.spec.mode, p.spec.baseRef.Rev(), p.spec.head.Rev(), nil)
	if err != nil {
		return
	}
	for i := range files {
		if files[i].OldPath != "" {
			p.oldPath[files[i].Path] = files[i].OldPath
		}
	}
}

// fileDiff returns the raw unified diff of path (cached). ok is false when
// the file has no diff or diffing failed.
func (p *filePatchProvider) fileDiff(path string) (string, bool) {
	if !p.derived() {
		return "", false
	}
	if d, ok := p.diffs[path]; ok {
		return d, d != ""
	}
	p.loadOldPaths()
	d, err := p.repo.FileDiffOpts(p.spec.mode, p.spec.baseRef.Rev(), p.spec.head.Rev(), path, p.oldPath[path], false, false)
	if err != nil || d == "" {
		p.diffs[path] = ""
		return "", false
	}
	p.diffs[path] = d
	return d, true
}

func (p *filePatchProvider) derived() bool { return p != nil && !p.unavailable && p.repo != nil }

// hunk is one parsed diff hunk.
type hunk struct {
	oldStart, oldCount int
	newStart, newCount int
	lines              []string // includes the @@ header first
}

// parseHunks splits a unified diff into hunks, keeping the "@@ ... @@" header
// as the first line of each hunk and dropping the file headers.
func parseHunks(diff string) []hunk {
	var hunks []hunk
	var cur *hunk
	for _, line := range strings.Split(strings.TrimRight(diff, "\n"), "\n") {
		if strings.HasPrefix(line, "@@ ") {
			if cur != nil {
				hunks = append(hunks, *cur)
			}
			h := hunk{lines: []string{line}}
			fields := strings.Fields(strings.TrimPrefix(line, "@@ "))
			if len(fields) >= 2 {
				h.oldStart, h.oldCount = parseHunkRange(fields[0])
				h.newStart, h.newCount = parseHunkRange(fields[1])
			}
			cur = &h
			continue
		}
		if cur != nil {
			cur.lines = append(cur.lines, line)
		}
	}
	if cur != nil {
		hunks = append(hunks, *cur)
	}
	return hunks
}

// parseHunkRange parses "start,count" (count defaults to 1) into its parts.
func parseHunkRange(f string) (int, int) {
	f = strings.TrimPrefix(f, "-")
	f = strings.TrimPrefix(f, "+")
	parts := strings.SplitN(f, ",", 2)
	start, _ := strconv.Atoi(parts[0])
	count := 1
	if len(parts) == 2 && parts[1] != "" {
		count, _ = strconv.Atoi(parts[1])
	}
	return start, count
}

// hunkCovers reports whether h covers the given line on the new side (or the
// old side when lineNew is 0).
func (h hunk) covers(lineNew, lineOld int) bool {
	if lineNew > 0 {
		return lineNew >= h.newStart && lineNew < h.newStart+h.newCount
	}
	if lineOld > 0 {
		return lineOld >= h.oldStart && lineOld < h.oldStart+h.oldCount
	}
	return false
}

// patchFor returns the hunk of path covering c's anchor (new line first, then
// old); when the anchor is not covered (for example an outdated comment on a
// rewritten file) it falls back to the first up-to-patchMaxHunks hunks. The
// excerpt is truncated to patchMaxLines lines.
func (p *filePatchProvider) patchFor(path string, c comment.Comment) string {
	diff, ok := p.fileDiff(path)
	if !ok {
		return ""
	}
	return patchFromDiff(diff, c)
}

// patchFromDiff picks the hunk covering c's anchor line from a unified diff
// (falling back to the first up-to-patchMaxHunks hunks) and truncates it.
func patchFromDiff(diff string, c comment.Comment) string {
	hunks := parseHunks(diff)
	if len(hunks) == 0 {
		return ""
	}
	if c.New > 0 {
		for _, h := range hunks {
			if h.covers(c.New, 0) {
				return truncatePatch(h.lines, patchMaxLines)
			}
		}
	}
	if c.Old > 0 {
		for _, h := range hunks {
			if h.covers(0, c.Old) {
				return truncatePatch(h.lines, patchMaxLines)
			}
		}
	}
	var lines []string
	for i, h := range hunks {
		if i >= patchMaxHunks {
			break
		}
		lines = append(lines, h.lines...)
	}
	out := truncatePatch(lines, patchMaxLines)
	if len(hunks) > patchMaxHunks {
		out += fmt.Sprintf("\n... (%d more hunks)", len(hunks)-patchMaxHunks)
	}
	return out
}

// truncatePatch joins at most maxLines lines, appending "... (truncated)" when
// more lines were dropped.
func truncatePatch(lines []string, maxLines int) string {
	if maxLines > 0 && len(lines) > maxLines {
		return strings.Join(lines[:maxLines], "\n") + "\n... (truncated)"
	}
	return strings.Join(lines, "\n")
}

// warnPatchUnavailable prints the one-time warning for explicit scopes.
func warnPatchUnavailable(stderr io.Writer) {
	fmt.Fprintln(stderr, "diffwalk comment export: diff context is unavailable for this scope (--include-patch skipped); drop --scope or pass --base/--head to derive the range")
}
