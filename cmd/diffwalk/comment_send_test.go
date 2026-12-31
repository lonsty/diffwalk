package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/lonsty/diffwalk/internal/claude"
)

// sendSessionFixture registers one fake running Claude Code session in a
// temporary CLAUDE_CONFIG_DIR: a live PID (the test process), a real unix
// socket and (when token != "") a key file.
type sendSessionFixture struct {
	sock  string
	ln    net.Listener
	token string
	dir   string // CLAUDE_CONFIG_DIR
}

func newSendConfigDir(t *testing.T, id, name, cwd, status string, withKey string) sendSessionFixture {
	t.Helper()
	base := t.TempDir()
	sessionsDir := filepath.Join(base, "sessions")
	if err := os.MkdirAll(sessionsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	sock := filepath.Join(t.TempDir(), "s.sock")
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	pid := os.Getpid()
	rec := map[string]any{
		"pid": pid, "sessionId": id, "name": name, "cwd": cwd, "status": status,
		"messagingSocketPath": sock, "updatedAt": 10,
	}
	raw, _ := json.Marshal(rec)
	if err := os.WriteFile(filepath.Join(sessionsDir, strconv.Itoa(pid)+".json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
	if withKey != "" {
		sum := sha256.Sum256([]byte(sock))
		keyName := strconv.Itoa(pid) + "." + hex.EncodeToString(sum[:]) + ".key"
		kb, _ := json.Marshal(map[string]string{"peerToken": withKey})
		if err := os.WriteFile(filepath.Join(sessionsDir, keyName), kb, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return sendSessionFixture{sock: sock, ln: ln, token: withKey, dir: base}
}

func TestCommentCLISessionsEmptyAndArgs(t *testing.T) {
	r := newCLIRepo(t)
	t.Setenv("CLAUDE_CONFIG_DIR", t.TempDir())
	code, out, errs := r.run(t, "", "sessions")
	if code != 0 || !strings.Contains(out, "no running Claude sessions") {
		t.Fatalf("empty sessions: code=%d out=%q errs=%q", code, out, errs)
	}
	code, out, errs = r.run(t, "", "sessions", "--json")
	if code != 0 || strings.TrimSpace(out) != "[]" {
		t.Fatalf("empty sessions json: code=%d out=%q errs=%q", code, out, errs)
	}
	code, _, errs = r.run(t, "", "sessions", "--bogus")
	if code != 2 || !strings.Contains(errs, "unknown flag") {
		t.Fatalf("bogus: code=%d errs=%q", code, errs)
	}
	code, _, errs = r.run(t, "", "sessions", "extra")
	if code != 2 || !strings.Contains(errs, "unexpected argument") {
		t.Fatalf("extra: code=%d errs=%q", code, errs)
	}
	code, _, errs = r.run(t, "", "sessions", "--match=")
	if code != 2 || !strings.Contains(errs, "needs a value") {
		t.Fatalf("--match=: code=%d errs=%q", code, errs)
	}
}

func TestCommentCLISessionsListsAndFilters(t *testing.T) {
	r := newCLIRepo(t)
	fix := newSendConfigDir(t, "aaaaaaaa-1111-2222-3333-444444444444", "alpha", r.dir, "idle", "tok-a")
	t.Setenv("CLAUDE_CONFIG_DIR", fix.dir)

	code, out, errs := r.run(t, "", "sessions")
	if code != 0 {
		t.Fatalf("sessions: code=%d errs=%q", code, errs)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 1 || !strings.Contains(lines[0], "alpha") || !strings.Contains(lines[0], "aaaaaaaa-1111") || !strings.Contains(lines[0], "idle") || strings.Contains(lines[0], "(not sendable)") {
		t.Fatalf("sessions text = %q", out)
	}
	code, out, errs = r.run(t, "", "sessions", "--json")
	if code != 0 {
		t.Fatalf("sessions json: code=%d errs=%q", code, errs)
	}
	var items []cliSession
	if err := json.Unmarshal([]byte(out), &items); err != nil {
		t.Fatalf("sessions json invalid: %v\n%s", err, out)
	}
	if len(items) != 1 || items[0].PID != os.Getpid() || items[0].SessionID != "aaaaaaaa-1111-2222-3333-444444444444" || items[0].Name != "alpha" || items[0].CWD != r.dir || items[0].Status != "idle" || !items[0].Sendable {
		t.Fatalf("sessions json = %+v", items)
	}
	// --match filters by name, cwd and session id prefix.
	if code, out, errs := r.run(t, "", "sessions", "--match", "ALP"); code != 0 || !strings.Contains(out, "alpha") {
		t.Fatalf("match name: code=%d out=%q errs=%q", code, out, errs)
	}
	if code, out, errs := r.run(t, "", "sessions", "--match", "zzz"); code != 0 || !strings.Contains(out, "no running Claude sessions") {
		t.Fatalf("match none: code=%d out=%q errs=%q", code, out, errs)
	}
	if code, out, errs := r.run(t, "", "sessions", "--match", "zzz", "--json"); code != 0 || strings.TrimSpace(out) != "[]" {
		t.Fatalf("match none json: code=%d out=%q errs=%q", code, out, errs)
	}
	// A live session without a key file is listed with the marker.
	fix2 := newSendConfigDir(t, "cccccccc-3333-4444-5555-666666666666", "nokey", r.dir, "busy", "")
	t.Setenv("CLAUDE_CONFIG_DIR", fix2.dir)
	code, out, errs = r.run(t, "", "sessions")
	if code != 0 || !strings.Contains(out, "(not sendable)") {
		t.Fatalf("not sendable text: code=%d out=%q errs=%q", code, out, errs)
	}
	code, out, _ = r.run(t, "", "sessions", "--json")
	if err := json.Unmarshal([]byte(out), &items); err != nil || len(items) != 1 || items[0].Sendable {
		t.Fatalf("not sendable json = %+v (%v)", items, err)
	}
}

func TestCommentCLISendSuccessAndCopy(t *testing.T) {
	r := newCLIRepo(t)
	id := r.seedComment(t, "please fix")
	fix := newSendConfigDir(t, "aaaaaaaa-1111-2222-3333-444444444444", "alpha", r.dir, "idle", "tok-a")
	t.Setenv("CLAUDE_CONFIG_DIR", fix.dir)

	type recv struct {
		auth, content string
		frames        int
		err           error
	}
	done := make(chan recv, 1)
	go func() {
		conn, err := fix.ln.Accept()
		if err != nil {
			done <- recv{err: err}
			return
		}
		defer conn.Close()
		sc := bufio.NewScanner(conn)
		var frames [][]byte
		for sc.Scan() {
			frames = append(frames, append([]byte(nil), sc.Bytes()...))
		}
		out := recv{frames: len(frames), err: sc.Err()}
		if len(frames) >= 2 {
			var auth struct {
				Type  string `json:"type"`
				Token string `json:"token"`
			}
			var user struct {
				Type    string `json:"type"`
				Message struct {
					Role    string `json:"role"`
					Content string `json:"content"`
				} `json:"message"`
			}
			_ = json.Unmarshal(frames[0], &auth)
			_ = json.Unmarshal(frames[1], &user)
			if auth.Type != "auth" || auth.Token != "tok-a" || user.Type != "user" || user.Message.Role != "user" {
				out.err = fmt.Errorf("bad frames %s / %s", frames[0], frames[1])
			}
			out.content = user.Message.Content
		}
		done <- out
	}()

	code, out, errs := r.run(t, "", "send", "--to", "alpha")
	if code != 0 {
		t.Fatalf("send: code=%d stderr=%q", code, errs)
	}
	if !strings.Contains(out, "sent 1 comment to alpha (aaaaaaaa)") || !strings.Contains(out, "comments.md") {
		t.Fatalf("send output = %q", out)
	}
	got := <-done
	if got.err != nil {
		t.Fatal(got.err)
	}
	if got.frames != 2 || !strings.Contains(got.content, id) || !strings.Contains(got.content, "please fix") {
		t.Fatalf("frames = %d, content = %q", got.frames, got.content)
	}
	raw, err := os.ReadFile(filepath.Join(r.dir, ".git", "diffwalk", "comments.md"))
	if err != nil {
		t.Fatalf("copy not written: %v", err)
	}
	if string(raw) != got.content {
		t.Fatalf("copy differs from sent content:\ncopy: %q\nsent: %q", raw, got.content)
	}
}

func TestCommentCLISendDryRunJSON(t *testing.T) {
	r := newCLIRepo(t)
	r.seedComment(t, "one")
	fix := newSendConfigDir(t, "aaaaaaaa-1111-2222-3333-444444444444", "alpha", r.dir, "idle", "tok-a")
	t.Setenv("CLAUDE_CONFIG_DIR", fix.dir)
	// Ensure nothing ever connects: a goroutine expecting a connection is
	// not started; the listener stays idle and we check its queue is empty
	// via a short deadline accept afterwards.
	code, out, errs := r.run(t, "", "send", "--to", "alpha", "--dry-run", "--json")
	if code != 0 {
		t.Fatalf("dry-run: code=%d stderr=%q", code, errs)
	}
	var res cliSendResult
	if err := json.Unmarshal([]byte(out), &res); err != nil {
		t.Fatalf("dry-run json invalid: %v\n%s", err, out)
	}
	if res.Action != "sent" || res.Session != "alpha" || res.SessionID != "aaaaaaaa-1111-2222-3333-444444444444" || res.PID != os.Getpid() || res.Copy != "" || res.Count != 1 || !res.DryRun {
		t.Fatalf("dry-run json = %+v", res)
	}
	if _, err := os.Stat(filepath.Join(r.dir, ".git", "diffwalk", "comments.md")); !os.IsNotExist(err) {
		t.Fatalf("dry-run wrote copy: %v", err)
	}
	// No connection was made: set a deadline on the unix listener and accept.
	ul := fix.ln.(*net.UnixListener)
	_ = ul.SetDeadline(time.Now().Add(50 * time.Millisecond))
	if conn, err := ul.Accept(); err == nil {
		conn.Close()
		t.Fatal("dry-run connected to the session socket")
	}
	// Non-dry-run text output keeps the same shape.
	code, out, errs = r.run(t, "", "send", "--to", "aaaaaaaa", "--dry-run")
	if code != 0 || !strings.Contains(out, "would send 1 comment to alpha (aaaaaaaa)") {
		t.Fatalf("dry-run text: code=%d out=%q errs=%q", code, out, errs)
	}
}

func TestCommentCLISendErrors(t *testing.T) {
	r := newCLIRepo(t)
	r.seedComment(t, "one")
	fix := newSendConfigDir(t, "aaaaaaaa-1111-2222-3333-444444444444", "alpha", r.dir, "idle", "tok-a")
	t.Setenv("CLAUDE_CONFIG_DIR", fix.dir)

	// Only --status open is accepted (resolved/outdated/unresolved cannot be sent).
	for _, st := range []string{"resolved", "outdated", "unresolved"} {
		if code, _, errs := r.run(t, "", "send", "--to", "alpha", "--status", st); code != 2 || !strings.Contains(errs, "--status "+st+" is not supported") {
			t.Fatalf("--status %s: code=%d errs=%q", st, code, errs)
		}
	}
	// Unknown --status still reports the accepted vocabulary.
	if code, _, errs := r.run(t, "", "send", "--to", "alpha", "--status", "bogus"); code != 2 || !strings.Contains(errs, "use open, resolved, outdated or unresolved") {
		t.Fatalf("--status bogus: code=%d errs=%q", code, errs)
	}
	// Missing --to and positional arguments are usage errors.
	if code, _, errs := r.run(t, "", "send"); code != 2 || !strings.Contains(errs, "--to") {
		t.Fatalf("missing --to: code=%d errs=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "send", "--to", "alpha", "extra"); code != 2 || !strings.Contains(errs, "unexpected argument") {
		t.Fatalf("extra arg: code=%d errs=%q", code, errs)
	}
	if code, _, errs := r.run(t, "", "send", "--to", "alpha", "--status="); code != 2 || !strings.Contains(errs, "--status needs a value") {
		t.Fatalf("status=: code=%d errs=%q", code, errs)
	}
	// No matching session names the running ones.
	if code, _, errs := r.run(t, "", "send", "--to", "nobody"); code != 1 || !strings.Contains(errs, "alpha") {
		t.Fatalf("missing target: code=%d errs=%q", code, errs)
	}
	// Multiple matches and exact-id precedence, tested on the resolver.
	s1 := claude.Session{PID: 1, SessionID: "aaaaaaaa-1111", Name: "alpha"}
	s2 := claude.Session{PID: 2, SessionID: "aaaaaaaa-2222", Name: "alpha-b"}
	if _, err := resolveSendTarget([]claude.Session{s1, s2}, "aaaaaaaa"); err == nil || !strings.Contains(err.Error(), "more than one") || !strings.Contains(err.Error(), "alpha") {
		t.Fatalf("ambiguous target err = %v", err)
	}
	if s, err := resolveSendTarget([]claude.Session{s1, s2}, "bbbb"); err == nil {
		t.Fatalf("unknown target resolved to %+v", s)
	}
	// Exact session id wins over prefix.
	if s, err := resolveSendTarget([]claude.Session{s1, s2}, "aaaaaaaa-1111"); err != nil || s.PID != 1 {
		t.Fatalf("exact id target = %+v, %v", s, err)
	}
	// Display names match case-insensitively like sessions --match.
	if s, err := resolveSendTarget([]claude.Session{s1, s2}, "ALPHA-B"); err != nil || s.PID != 2 {
		t.Fatalf("case-insensitive name target = %+v, %v", s, err)
	}
	// Not sendable session: copy is still written, exit 1.
	fix3 := newSendConfigDir(t, "cccccccc-3333-4444-5555-666666666666", "nokey", r.dir, "busy", "")
	t.Setenv("CLAUDE_CONFIG_DIR", fix3.dir)
	code, _, errs := r.run(t, "", "send", "--to", "nokey")
	if code != 1 || !strings.Contains(errs, "not sendable") {
		t.Fatalf("not sendable send: code=%d errs=%q", code, errs)
	}
	if _, err := os.Stat(filepath.Join(r.dir, ".git", "diffwalk", "comments.md")); err != nil {
		t.Fatalf("copy not written on not-sendable failure: %v", err)
	}
	// No open comments: exit 1, nothing written.
	r2 := newCLIRepo(t)
	fix4 := newSendConfigDir(t, "dddddddd-4444-5555-6666-777777777777", "delta", r2.dir, "idle", "tok-d")
	t.Setenv("CLAUDE_CONFIG_DIR", fix4.dir)
	if code, _, errs := r2.run(t, "", "send", "--to", "delta"); code != 1 || !strings.Contains(errs, "no open comments") {
		t.Fatalf("no comments send: code=%d errs=%q", code, errs)
	}
	if _, err := os.Stat(filepath.Join(r2.dir, ".git", "diffwalk", "comments.md")); !os.IsNotExist(err) {
		t.Fatalf("no-comment send wrote a copy: %v", err)
	}
}
