package main

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
)

// TestCommentSessionsCwdQuoting checks a working directory containing a
// space is quoted in text output while JSON keeps the raw path.
func TestCommentSessionsCwdQuoting(t *testing.T) {
	r := newCLIRepo(t)
	cwd := r.dir + "/my repo"
	fix := newSendConfigDir(t, "dddddddd-5555-6666-7777-888888888888", "spaced", cwd, "idle", "tok")
	t.Setenv("CLAUDE_CONFIG_DIR", fix.dir)

	code, out, errs := r.run(t, "", "sessions")
	if code != 0 || errs != "" {
		t.Fatalf("sessions: code=%d errs=%q", code, errs)
	}
	if !strings.Contains(out, `"`+cwd+`"`) {
		t.Fatalf("text cwd not quoted: %q", out)
	}
	code, out, errs = r.run(t, "", "sessions", "--json")
	if code != 0 {
		t.Fatalf("sessions json: code=%d errs=%q", code, errs)
	}
	var items []cliSession
	if err := json.Unmarshal([]byte(out), &items); err != nil || len(items) != 1 {
		t.Fatalf("json: %v %+v", err, items)
	}
	if items[0].CWD != cwd {
		t.Fatalf("json cwd = %q, want %q", items[0].CWD, cwd)
	}
}

// TestCommentSessionsNameQuoting checks a multi-word session display name is
// quoted in text output so the columns stay unambiguous.
func TestCommentSessionsNameQuoting(t *testing.T) {
	r := newCLIRepo(t)
	fix := newSendConfigDir(t, "eeeeeeee-6666-7777-8888-999999999999", "my session", r.dir, "idle", "tok")
	t.Setenv("CLAUDE_CONFIG_DIR", fix.dir)
	code, out, errs := r.run(t, "", "sessions")
	if code != 0 || errs != "" {
		t.Fatalf("sessions: code=%d errs=%q", code, errs)
	}
	if !strings.Contains(out, `"my session"`) {
		t.Fatalf("text name not quoted: %q", out)
	}
}

// TestCommentSessionsNewlineCwdQuoting checks a cwd containing a newline is
// quoted as one line (JSON escape) instead of splitting the row.
func TestCommentSessionsNewlineCwdQuoting(t *testing.T) {
	r := newCLIRepo(t)
	cwd := r.dir + "/a\nb"
	fix := newSendConfigDir(t, "ffffffff-7777-8888-9999-000000000000", "nl", cwd, "idle", "tok")
	t.Setenv("CLAUDE_CONFIG_DIR", fix.dir)
	code, out, errs := r.run(t, "", "sessions")
	if code != 0 || errs != "" {
		t.Fatalf("sessions: code=%d errs=%q", code, errs)
	}
	if strings.Count(out, "\n") != 1 {
		t.Fatalf("newline cwd split the row: %q", out)
	}
	if !strings.Contains(out, strconv.Quote(cwd)) {
		t.Fatalf("newline cwd not quoted: %q", out)
	}
}
