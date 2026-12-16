package claude

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"time"
)

// DefaultTimeout bounds connecting to and writing to a session's messaging
// socket so a stuck endpoint never blocks the UI.
const DefaultTimeout = 2 * time.Second

type authFrame struct {
	Type  string `json:"type"`
	Token string `json:"token"`
}

type userMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type userFrame struct {
	Type    string      `json:"type"`
	Message userMessage `json:"message"`
}

// Send delivers text as a user message to an already running Claude Code
// session over its local cross-session messaging socket. It writes two
// newline-delimited JSON frames: an auth frame carrying the session's peer
// token, then a user frame with the message content. Send never launches or
// resumes a Claude process.
func Send(s Session, text string) error {
	return sendWithTimeout(s, text, DefaultTimeout)
}

func sendWithTimeout(s Session, text string, timeout time.Duration) error {
	if s.SessionID == "" {
		return errors.New("session has no session id")
	}
	if s.Socket == "" {
		return errors.New("session has no messaging socket")
	}
	if s.Token == "" {
		return errors.New("session has no messaging token (protocol incompatible or key missing)")
	}
	auth, err := json.Marshal(authFrame{Type: "auth", Token: s.Token})
	if err != nil {
		return fmt.Errorf("build auth frame: %w", err)
	}
	user, err := json.Marshal(userFrame{
		Type:    "user",
		Message: userMessage{Role: "user", Content: text},
	})
	if err != nil {
		return fmt.Errorf("build message frame: %w", err)
	}
	conn, err := net.DialTimeout("unix", s.Socket, timeout)
	if err != nil {
		if isTimeout(err) {
			return fmt.Errorf("timed out connecting to session socket: %w", err)
		}
		return fmt.Errorf("connect to session socket: %w", err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
		return fmt.Errorf("set socket deadline: %w", err)
	}
	frame := append(append(auth, '\n'), user...)
	frame = append(frame, '\n')
	if _, err := conn.Write(frame); err != nil {
		if isTimeout(err) {
			return fmt.Errorf("timed out sending to session: %w", err)
		}
		return fmt.Errorf("send to session: %w", err)
	}
	return nil
}

func isTimeout(err error) bool {
	var ne net.Error
	return errors.As(err, &ne) && ne.Timeout()
}
