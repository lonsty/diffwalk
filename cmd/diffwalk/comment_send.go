package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"github.com/lonsty/diffwalk/internal/claude"
	"github.com/lonsty/diffwalk/internal/comment"
)

// cliSession is the --json shape of `comment sessions`.
type cliSession struct {
	PID       int    `json:"pid"`
	SessionID string `json:"sessionId"`
	Name      string `json:"name"`
	CWD       string `json:"cwd"`
	Status    string `json:"status"`
	Sendable  bool   `json:"sendable"`
}

// cliSendResult is the --json shape of `comment send`.
type cliSendResult struct {
	Action    string `json:"action"`
	Session   string `json:"session"`
	SessionID string `json:"sessionId"`
	PID       int    `json:"pid"`
	Copy      string `json:"copy"`
	Count     int    `json:"count"`
	DryRun    bool   `json:"dryRun,omitempty"`
}

// currentCWD returns the directory the current repository lives in, or the
// CLI working directory when not inside a git work tree.
func (c *commentCLI) currentCWD() string {
	if repo, err := discoverIn(c.dir); err == nil && repo != nil {
		return repo.Dir
	}
	dir := c.dir
	if dir == "" {
		var err error
		dir, err = os.Getwd()
		if err != nil {
			return ""
		}
	}
	if abs, err := filepath.Abs(dir); err == nil {
		return abs
	}
	return dir
}

// cmdSessions lists the running Claude Code sessions that could receive the
// current comments, using the same discovery as the TUI session picker.
func (c *commentCLI) cmdSessions(args []string) int {
	pf, err := parseFlags(args, []string{"match"}, []string{"json", "jsonl"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment sessions: %v\n", err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, commentSubTextFor(c.stdout, "sessions"))
		return 0
	}
	if pf.bools["jsonl"] && pf.bools["json"] {
		fmt.Fprintln(c.stderr, "diffwalk comment sessions: --jsonl cannot be combined with --json")
		return 2
	}
	if len(pf.pos) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk comment sessions: unexpected argument %q\n", pf.pos[0])
		return 2
	}
	sessions := claude.DefaultSessions(c.currentCWD())
	if q := pf.values["match"]; q != "" {
		kept := sessions[:0]
		for _, s := range sessions {
			if s.MatchQuery(q) {
				kept = append(kept, s)
			}
		}
		sessions = kept
	}
	if pf.bools["json"] {
		out := make([]cliSession, 0, len(sessions))
		for _, s := range sessions {
			out = append(out, cliSession{
				PID: s.PID, SessionID: s.SessionID, Name: s.DisplayName(),
				CWD: s.CWD, Status: s.Status, Sendable: s.Sendable(),
			})
		}
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(out); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment sessions: %v\n", err)
			return 1
		}
		return 0
	}
	if pf.bools["jsonl"] {
		enc := json.NewEncoder(c.stdout)
		for _, s := range sessions {
			if err := enc.Encode(cliSession{
				PID: s.PID, SessionID: s.SessionID, Name: s.DisplayName(),
				CWD: s.CWD, Status: s.Status, Sendable: s.Sendable(),
			}); err != nil {
				fmt.Fprintf(c.stderr, "diffwalk comment sessions: %v\n", err)
				return 1
			}
		}
		return 0
	}
	if len(sessions) == 0 {
		fmt.Fprintln(c.stdout, "no running Claude sessions")
		return 0
	}
	for _, s := range sessions {
		cwd := shortHome(s.CWD)
		if cwd == "" {
			cwd = "-"
		} else if hasWhitespace(cwd) {
			cwd = strconv.Quote(cwd)
		}
		name := s.DisplayName()
		if hasWhitespace(name) {
			name = strconv.Quote(name)
		}
		status := nonEmpty(s.Status, "-")
		line := fmt.Sprintf("%s  %s  %s  %s", name, s.SessionID, status, cwd)
		if !s.Sendable() {
			line += "  (not sendable)"
		}
		fmt.Fprintln(c.stdout, line)
	}
	return 0
}

// hasWhitespace reports whether s contains any whitespace character; such
// fields are quoted in the sessions text rows so columns stay unambiguous.
func hasWhitespace(s string) bool {
	return strings.IndexFunc(s, unicode.IsSpace) >= 0
}

// shortHome mirrors the picker's "~" shortening of a working directory.
func shortHome(p string) string {
	if p == "" {
		return ""
	}
	return claude.ShortHome(p)
}

// resolveSendTarget picks the one running session named by to: an exact
// session id wins; otherwise the display name, session id prefix or PID
// string must match exactly one session.
func resolveSendTarget(sessions []claude.Session, to string) (claude.Session, error) {
	to = strings.TrimSpace(to)
	for _, s := range sessions {
		if s.SessionID == to {
			return s, nil
		}
	}
	var matches []claude.Session
	for _, s := range sessions {
		if strings.EqualFold(s.DisplayName(), to) || strings.HasPrefix(s.SessionID, to) || strconv.Itoa(s.PID) == to {
			matches = append(matches, s)
		}
	}
	if len(matches) == 1 {
		return matches[0], nil
	}
	if len(matches) == 0 {
		names := make([]string, 0, len(sessions))
		for _, s := range sessions {
			names = append(names, fmt.Sprintf("%s (%s)", s.DisplayName(), s.SessionID))
		}
		if len(names) == 0 {
			return claude.Session{}, fmt.Errorf("no running Claude session matches %q (no running sessions)", to)
		}
		return claude.Session{}, fmt.Errorf("no running Claude session matches %q (running: %s)", to, strings.Join(names, ", "))
	}
	names := make([]string, 0, len(matches))
	for _, s := range matches {
		names = append(names, fmt.Sprintf("%s (%s)", s.DisplayName(), s.SessionID))
	}
	return claude.Session{}, fmt.Errorf("%q matches more than one session: %s; pass a full session id", to, strings.Join(names, ", "))
}

// cmdSend exports the current scope's open comments and sends them to a
// running Claude Code session, writing the .git/diffwalk/comments.md copy
// first (kept even when the send fails).
func (c *commentCLI) cmdSend(args []string) int {
	pf, err := parseFlagsMulti(args, []string{"to", "scope", "base", "head", "compare"}, []string{"json", "dry-run"}, []string{"status", "path", "author", "text"})
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment send: %v\n", err)
		return 2
	}
	if pf.bools["help"] {
		fmt.Fprint(c.stdout, commentSubTextFor(c.stdout, "send"))
		return 0
	}
	if len(pf.pos) > 0 {
		fmt.Fprintf(c.stderr, "diffwalk comment send: unexpected argument %q\n", pf.pos[0])
		return 2
	}
	to := strings.TrimSpace(pf.values["to"])
	if to == "" {
		fmt.Fprintln(c.stderr, "diffwalk comment send: --to SESSION is required (see diffwalk comment sessions)")
		return 2
	}
	if pf.bools["__seen_status"] && len(pf.multi["status"]) == 0 {
		fmt.Fprintln(c.stderr, `diffwalk comment send: --status needs a value (use open, resolved, outdated or unresolved)`)
		return 2
	}
	if pf.bools["__seen_path"] && len(pf.multi["path"]) == 0 {
		fmt.Fprintln(c.stderr, "diffwalk comment send: --path needs a value")
		return 2
	}
	if !c.validateAuthorFilters("send", pf) {
		return 2
	}
	if !c.validatePathFilters("send", pf) {
		return 2
	}
	if !c.validateTextFilters("send", pf) {
		return 2
	}
	// Validate the --status vocabulary first (unknown values list the
	// accepted set), then reject anything but open under its own name; the
	// raw words are checked so "unresolved" is named rather than the
	// expanded "open"/"outdated" pair.
	statusFilter, err := cliStatusTypes(pf.multi["status"])
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment send: %v\n", err)
		return 2
	}
	for _, raw := range pf.multi["status"] {
		st := strings.ToLower(strings.TrimSpace(raw))
		if st != "open" {
			fmt.Fprintf(c.stderr, "diffwalk comment send: --status %s is not supported: only open comments can be sent\n", st)
			return 2
		}
	}
	for _, st := range statusFilter {
		if st != "open" {
			fmt.Fprintf(c.stderr, "diffwalk comment send: --status %s is not supported: only open comments can be sent\n", st)
			return 2
		}
	}

	repo, db, spec, comments, outdated, known, ok := c.resolveCommentScopeReadOnly("send", pf)
	if !ok {
		return 1
	}
	defer db.Close()
	if len(statusFilter) > 0 && !known {
		c.statusKnownError("send", pf)
		return 1
	}
	filterSet := map[string]bool{}
	for _, st := range statusFilter {
		filterSet[st] = true
	}
	filtered := filterCommentsByText(filterCommentsByPath(filterCommentsByAuthor(comments, pf.multi["author"]), pf.multi["path"]), pf.multi["text"])
	if len(statusFilter) == 0 && !known {
		fmt.Fprintln(c.stderr, "diffwalk comment send: outdated state is unknown for this scope; sending unresolved comments without outdated filtering")
	}
	selected := exportSelection(filtered, outdated, known, filterSet, false, false)
	text, count := comment.FormatWithOptionsCount(repo.ProjectName(), spec.key, spec.baseRef, spec.head, spec.mode, selected, comment.FormatOptions{})
	if count == 0 {
		fmt.Fprintln(c.stderr, "diffwalk comment send: no open comments")
		return 1
	}

	sessions := claude.DefaultSessions(repo.Dir)
	sess, err := resolveSendTarget(sessions, to)
	if err != nil {
		fmt.Fprintf(c.stderr, "diffwalk comment send: %v\n", err)
		return 1
	}
	dryRun := pf.bools["dry-run"]
	copyPath := filepath.Join(repo.GitDir(), "diffwalk", "comments.md")
	if !dryRun {
		if !sess.Sendable() {
			// Still save the copy, matching the TUI send path.
			copyErr := writeCommentsCopyFile(copyPath, text)
			if copyErr != nil {
				fmt.Fprintf(c.stderr, "diffwalk comment send: session %q is not sendable (missing protocol fields or key); saving copy failed: %v\n", sess.DisplayName(), copyErr)
			} else {
				fmt.Fprintf(c.stderr, "diffwalk comment send: session %q is not sendable (missing protocol fields or key) (copy saved to %s)\n", sess.DisplayName(), copyPath)
			}
			return 1
		}
		if err := writeCommentsCopyFile(copyPath, text); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment send: save copy %s: %v\n", copyPath, err)
			return 1
		}
		if !claude.Alive(sess) {
			fmt.Fprintf(c.stderr, "diffwalk comment send: session %q is no longer running (copy saved to %s)\n", sess.DisplayName(), copyPath)
			return 1
		}
		if err := claude.Send(sess, text); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment send: %v (copy saved to %s)\n", err, copyPath)
			return 1
		}
	}
	if pf.bools["json"] {
		outCopy := copyPath
		if dryRun {
			outCopy = ""
		}
		enc := json.NewEncoder(c.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(cliSendResult{
			Action: "sent", Session: sess.DisplayName(), SessionID: sess.SessionID,
			PID: sess.PID, Copy: outCopy, Count: count, DryRun: dryRun,
		}); err != nil {
			fmt.Fprintf(c.stderr, "diffwalk comment send: %v\n", err)
			return 1
		}
		return 0
	}
	shortID := sess.SessionID
	if runes := []rune(shortID); len(runes) > 8 {
		shortID = string(runes[:8])
	}
	if dryRun {
		fmt.Fprintf(c.stdout, "would send %d %s to %s (%s)\n", count, pluralize(count, "comment"), sess.DisplayName(), shortID)
		return 0
	}
	fmt.Fprintf(c.stdout, "sent %d %s to %s (%s) · copy %s\n", count, pluralize(count, "comment"), sess.DisplayName(), shortID, shortHome(copyPath))
	return 0
}

func writeCommentsCopyFile(path, text string) error {
	return writeExportFile(path, text)
}
