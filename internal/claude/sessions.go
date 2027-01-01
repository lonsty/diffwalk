// Package claude discovers Claude Code sessions that are currently running on
// this machine and sends review comments to them over their local
// cross-session messaging socket. It never starts, resumes or otherwise
// spawns a Claude Code process: only sessions that already registered a
// messaging socket in Claude Code's session registry directory are used.
package claude

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
)

// Session is one running Claude Code session that can receive messages.
type Session struct {
	PID       int
	SessionID string
	Name      string
	CWD       string
	Status    string
	Socket    string
	Token     string
	UpdatedAt int64
	ProcStart string
}

// Alive rechecks that the session's process is still the one that registered
// it and its messaging socket still exists. The picker calls it immediately
// before sending so a session closed after discovery reports a clear error
// instead of a bare connect failure.
func Alive(s Session) bool {
	if s.PID <= 0 || !processAlive(s.PID, s.ProcStart) {
		return false
	}
	if s.Socket == "" || !socketExists(s.Socket) {
		return false
	}
	return true
}

// DisplayName is the name shown in the picker: the session's own name when
// set, otherwise the first 8 characters of its session ID.
func (s Session) DisplayName() string {
	if strings.TrimSpace(s.Name) != "" {
		return s.Name
	}
	if len(s.SessionID) >= 8 {
		return s.SessionID[:8]
	}
	return s.SessionID
}

// Sendable reports whether the session has everything needed to send: a
// socket, a session ID and the peer token published for that socket.
func (s Session) Sendable() bool {
	return s.Socket != "" && s.SessionID != "" && s.Token != ""
}

// MatchQuery reports whether the session matches a picker filter query: the
// query is split into whitespace terms; each term must be a case-insensitive
// substring of the CWD (raw or shortened ~ form), display name or session id,
// and a term written "!word" excludes the session when any field carries it.
// (the original AND substring rule follows:)
// query is split on whitespace into terms (AND) and every term must be a
// case-insensitive substring of the display name (its own name, or the
// session id prefix when unnamed), the working directory or the full session
// id. An empty query matches every session.
func (s Session) MatchQuery(query string) bool {
	terms := strings.Fields(strings.ToLower(strings.TrimSpace(query)))
	if len(terms) == 0 {
		return true
	}
	// The picker shows the CWD shortened with "~" under the home directory;
	// match that displayed form too so typing or pasting the shown path works.
	cwd := strings.ToLower(s.CWD)
	short := strings.ToLower(ShortHome(s.CWD))
	name := strings.ToLower(s.DisplayName())
	id := strings.ToLower(s.SessionID)
	for _, t := range terms {
		// A "!word" term is an exclusion: none of the fields may contain it
		// (the same syntax the TUI pickers use; a term made only of "!"
		// characters stays a plain substring term).
		exclude := len(t) > 1 && t[0] == '!' && strings.Trim(t[1:], "!") != ""
		needle := t
		if exclude {
			needle = t[1:]
		}
		hit := false
		for _, f := range []string{cwd, short, name, id} {
			if f != "" && strings.Contains(f, needle) {
				hit = true
				break
			}
		}
		if exclude {
			if hit {
				return false
			}
			continue
		}
		if !hit {
			return false
		}
	}
	return true
}

// ShortHome replaces a leading home directory with "~" (slashes normalized
// to forward slashes), matching what the picker row shows. It returns p
// unchanged when the home directory is unknown or p is outside it.
func ShortHome(p string) string {
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		if p == home {
			return "~"
		}
		if strings.HasPrefix(p, home+string(filepath.Separator)) {
			return "~/" + filepath.ToSlash(p[len(home)+1:])
		}
	}
	return filepath.ToSlash(p)
}

// ConfigDir returns Claude Code's configuration directory: $CLAUDE_CONFIG_DIR
// when set, otherwise ~/.claude. An explicit dir argument overrides both.
func ConfigDir(dir string) string {
	if dir != "" {
		return dir
	}
	if d := os.Getenv("CLAUDE_CONFIG_DIR"); d != "" {
		return d
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	return filepath.Join(home, ".claude")
}

// Sessions returns the running Claude Code sessions registered under
// configDir/sessions (configDir empty means the default config directory).
// Records that are not running, are spare-pool sessions, or have no
// messaging socket are skipped. Sessions whose working directory matches
// currentCWD sort first; the rest follow by most recently updated.
func Sessions(configDir, currentCWD string) []Session {
	base := ConfigDir(configDir)
	if base == "" {
		return nil
	}
	dir := filepath.Join(base, "sessions")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var out []Session
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		var rec sessionRecord
		if err := json.Unmarshal(raw, &rec); err != nil {
			continue
		}
		if rec.PID <= 0 || rec.SessionID == "" || rec.Spare || rec.MessagingSocketPath == "" {
			continue
		}
		if !processAlive(rec.PID, rec.ProcStart) {
			continue
		}
		if !socketExists(rec.MessagingSocketPath) {
			continue
		}
		token := readKeyToken(dir, rec.PID, rec.MessagingSocketPath)
		if token == "" && !hasKeyFile(dir, rec.PID, rec.MessagingSocketPath) {
			// A live session that published no auth key is still shown, but
			// Sendable() is false so the picker can explain why it cannot be
			// used instead of silently dropping it.
		}
		out = append(out, Session{
			PID:       rec.PID,
			SessionID: rec.SessionID,
			Name:      rec.Name,
			CWD:       rec.CWD,
			Status:    rec.Status,
			Socket:    rec.MessagingSocketPath,
			Token:     token,
			UpdatedAt: rec.UpdatedAt,
			ProcStart: rec.ProcStart,
		})
	}
	sort.SliceStable(out, func(i, j int) bool {
		mi, mj := sameCWD(out[i].CWD, currentCWD), sameCWD(out[j].CWD, currentCWD)
		if mi != mj {
			return mi
		}
		if out[i].UpdatedAt != out[j].UpdatedAt {
			return out[i].UpdatedAt > out[j].UpdatedAt
		}
		return out[i].PID < out[j].PID
	})
	return out
}

// DefaultSessions lists running sessions using the default config directory.
func DefaultSessions(currentCWD string) []Session {
	return Sessions("", currentCWD)
}

// sessionRecord is the subset of <pid>.json written by Claude Code that we
// need to locate and describe a running session.
type sessionRecord struct {
	PID                 int    `json:"pid"`
	SessionID           string `json:"sessionId"`
	Name                string `json:"name"`
	CWD                 string `json:"cwd"`
	Status              string `json:"status"`
	MessagingSocketPath string `json:"messagingSocketPath"`
	Spare               bool   `json:"spare"`
	ProcStart           string `json:"procStart"`
	UpdatedAt           int64  `json:"updatedAt"`
}

func sameCWD(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	return filepath.Clean(a) == filepath.Clean(b)
}

func socketExists(path string) bool {
	info, err := os.Lstat(path)
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeSocket != 0
}

// keyPath is the auth record Claude Code publishes for a session socket:
// <pid>.<sha256(socketPath)>.key inside the sessions registry directory.
func keyPath(sessionsDir string, pid int, socket string) string {
	sum := sha256.Sum256([]byte(socket))
	return filepath.Join(sessionsDir, fmt.Sprintf("%d.%s.key", pid, hex.EncodeToString(sum[:])))
}

func hasKeyFile(sessionsDir string, pid int, socket string) bool {
	_, err := os.Stat(keyPath(sessionsDir, pid, socket))
	return err == nil
}

func readKeyToken(sessionsDir string, pid int, socket string) string {
	raw, err := os.ReadFile(keyPath(sessionsDir, pid, socket))
	if err != nil {
		return ""
	}
	var key struct {
		PeerToken string `json:"peerToken"`
	}
	if json.Unmarshal(raw, &key) != nil {
		return ""
	}
	return key.PeerToken
}

// processAlive reports whether pid is a live process whose kernel start time
// matches procStart (when provided). Consuming a start time guards against
// reused PIDs after a session has exited.
func processAlive(pid int, procStart string) bool {
	if pid <= 0 {
		return false
	}
	if err := syscall.Kill(pid, 0); err != nil && err != syscall.EPERM {
		return false
	}
	if procStart == "" {
		return true
	}
	start, ok := procStartTime(pid)
	if !ok {
		return true // cannot inspect the process; trust the liveness probe
	}
	return start == procStart
}

// procStartTime reads field 22 (starttime) from /proc/<pid>/stat on Linux.
func procStartTime(pid int) (string, bool) {
	raw, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return "", false
	}
	s := string(raw)
	close := strings.LastIndexByte(s, ')')
	if close < 0 || close+2 > len(s) {
		return "", false
	}
	fields := strings.Fields(s[close+1:])
	// field 3 (state) is fields[0]; field 22 (starttime) is fields[19].
	if len(fields) < 20 {
		return "", false
	}
	return fields[19], true
}
