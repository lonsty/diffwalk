package claude

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func writeKey(t *testing.T, dir string, pid int, socket, token string) {
	t.Helper()
	sum := sha256.Sum256([]byte(socket))
	name := strconv.Itoa(pid) + "." + hex.EncodeToString(sum[:]) + ".key"
	raw, _ := json.Marshal(map[string]string{"peerToken": token})
	if err := os.WriteFile(filepath.Join(dir, name), raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

func makeSocket(t *testing.T, path string) {
	t.Helper()
	// net.Listen creates a real unix socket so Lstat sees a socket inode.
	ln, err := listenUnix(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
}

func writeRecord(t *testing.T, sessionsDir string, rec map[string]any) {
	t.Helper()
	raw, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}
	pid, _ := rec["pid"].(int)
	if err := os.MkdirAll(sessionsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sessionsDir, strconv.Itoa(pid)+".json"), raw, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestSessionsFiltersAndSorts(t *testing.T) {
	base := t.TempDir()
	sessionsDir := filepath.Join(base, "sessions")
	if err := os.MkdirAll(sessionsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	cwd := t.TempDir()
	otherCwd := t.TempDir()

	// Two live sessions (current process pid with real procStart) + one spare
	// + one dead pid + one missing socket.
	self := os.Getpid()
	start, ok := procStartTime(self)
	if !ok {
		t.Skip("no /proc start time on this platform")
	}
	selfStr := strconv.Itoa(self)

	sockA := filepath.Join(base, "a.sock")
	makeSocket(t, sockA)
	sockB := filepath.Join(base, "b.sock")
	makeSocket(t, sockB)
	writeRecord(t, sessionsDir, map[string]any{
		"pid": self, "sessionId": "aaaaaaaa-1111-2222-3333-444444444444",
		"name": "repo-session", "cwd": cwd, "status": "idle",
		"messagingSocketPath": sockA, "procStart": start, "updatedAt": 100,
	})
	writeKey(t, sessionsDir, self, sockA, "tok-a")
	// Same pid cannot have two records in <pid>.json; use a second live pid.
	// Start a helper sleep process for the other session.
	pidB := startSleep(t)
	startB, _ := procStartTime(pidB)
	writeRecord(t, sessionsDir, map[string]any{
		"pid": pidB, "sessionId": "bbbbbbbb-1111-2222-3333-444444444444",
		"name": "", "cwd": otherCwd, "status": "busy",
		"messagingSocketPath": sockB, "procStart": startB, "updatedAt": 200,
	})
	writeKey(t, sessionsDir, pidB, sockB, "tok-b")
	// Spare session with a dead pid is filtered.
	writeRecord(t, sessionsDir, map[string]any{
		"pid": 999991, "sessionId": "spare", "messagingSocketPath": sockA, "spare": true,
	})
	// Stale pid record.
	writeRecord(t, sessionsDir, map[string]any{
		"pid": 999992, "sessionId": "dead", "messagingSocketPath": sockA, "procStart": "1",
		"cwd": cwd, "updatedAt": 999,
	})
	// Missing socket.
	pidD := startSleep(t)
	startD, _ := procStartTime(pidD)
	writeRecord(t, sessionsDir, map[string]any{
		"pid": pidD, "sessionId": "nosock", "messagingSocketPath": filepath.Join(base, "missing.sock"), "procStart": startD,
	})
	// Existing socket but no key file: listed, not sendable.
	sockC := filepath.Join(base, "c.sock")
	makeSocket(t, sockC)
	pidC := startSleep(t)
	startC, _ := procStartTime(pidC)
	writeRecord(t, sessionsDir, map[string]any{
		"pid": pidC, "sessionId": "cccccccc-1111-2222-3333-444444444444",
		"name": "no-key", "cwd": otherCwd, "messagingSocketPath": sockC, "procStart": startC, "updatedAt": 300,
	})

	got := Sessions(base, cwd)
	// The unused selfStr guard documents intent; record uses os.Getpid.
	_ = selfStr
	if len(got) != 3 {
		t.Fatalf("sessions = %d, want 3: %+v", len(got), got)
	}
	if got[0].PID != self || got[0].Name != "repo-session" {
		t.Fatalf("current repo session should sort first, got %+v", got[0])
	}
	if !got[0].Sendable() || got[0].Token != "tok-a" {
		t.Fatalf("current session not sendable: %+v", got[0])
	}
	// Remaining sorted by updatedAt descending: pidC (300), pidB (200).
	if got[1].PID != pidC || got[2].PID != pidB {
		t.Fatalf("order = %d,%d, want %d,%d", got[1].PID, got[2].PID, pidC, pidB)
	}
	if got[1].Sendable() {
		t.Fatalf("session without key should not be sendable")
	}
	if got[2].DisplayName() != "bbbbbbbb" {
		t.Fatalf("fallback name = %q, want bbbbbbbb", got[2].DisplayName())
	}
}

func TestSessionsMissingDirReturnsEmpty(t *testing.T) {
	base := filepath.Join(t.TempDir(), "nope")
	if got := Sessions(base, "/x"); len(got) != 0 {
		t.Fatalf("sessions = %v, want empty", got)
	}
}

func TestSessionsUnreadableDirReturnsEmpty(t *testing.T) {
	base := t.TempDir()
	sessionsDir := filepath.Join(base, "sessions")
	if err := os.MkdirAll(sessionsDir, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(sessionsDir, 0o700) })
	if got := Sessions(base, "/x"); len(got) != 0 {
		t.Fatalf("sessions = %v, want empty", got)
	}
}

func TestSessionsHonoursConfigDirEnv(t *testing.T) {
	base := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", base)
	sessionsDir := filepath.Join(base, "sessions")
	if err := os.MkdirAll(sessionsDir, 0o700); err != nil {
		t.Fatal(err)
	}
	sock := filepath.Join(base, "s.sock")
	makeSocket(t, sock)
	self := os.Getpid()
	start, ok := procStartTime(self)
	if !ok {
		t.Skip("no /proc start time")
	}
	writeRecord(t, sessionsDir, map[string]any{
		"pid": self, "sessionId": "dddddddd-1111-2222-3333-444444444444",
		"cwd": "/x", "messagingSocketPath": sock, "procStart": start,
	})
	writeKey(t, sessionsDir, self, sock, "tok")
	got := DefaultSessions("/x")
	if len(got) != 1 || got[0].Token != "tok" {
		t.Fatalf("DefaultSessions = %+v", got)
	}
}
