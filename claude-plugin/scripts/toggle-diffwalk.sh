#!/usr/bin/env bash
# Toggle diffwalk in a side pane beside the current Claude Code session.
#
# Called by the /diffwalk:toggle plugin command through Claude Code's dynamic
# shell execution. It locates the project directory (explicit argument, git
# work tree of the current directory, $CLAUDE_PROJECT_DIR, then $PWD) and
# toggles a split pane on the terminal backend that is actually running the
# session: tmux, zellij, wezterm or kitty. When a plugin-opened diffwalk pane
# already exists for that directory it is closed; otherwise a new pane is
# opened. Only panes tagged by this plugin are handed to a close command: tmux
# uses the @diffwalk_dir pane option, zellij and wezterm match the diffwalk
# command/title in the directory, kitty matches the window title and cwd.
#
# No backend is ever auto-started (tmux server, zellij, wezterm mux, kitty
# remote control): only the backend already hosting the session is used.
# Without a usable backend the script prints a copyable command and a short
# hint and exits 0. An explicit directory argument that is not a directory is
# a user error and exits 1.

set -uo pipefail

die() {
	printf 'diffwalk plugin: %s\n' "$1" >&2
	exit 1
}

info() {
	printf 'diffwalk plugin: %s\n' "$1"
}

# shellQuote single-quotes a string for /bin/sh and prints the result.
shellQuote() {
	printf "'%s'" "$(printf '%s' "$1" | sed "s/'/'\\\\''/g")"
}

# manualHint prints the fallback for environments without a split backend.
manualHint() {
	local dir="$1"
	info "no split-pane backend detected (tmux, zellij, wezterm, kitty); run diffwalk directly in $dir:"
	info "  cd $(shellQuote "$dir") && diffwalk"
	info "to get a side pane, run Claude Code inside tmux, zellij, wezterm or kitty with remote control"
}

# Resolve the project directory: explicit argument, git work tree of the
# current directory, $CLAUDE_PROJECT_DIR, then the current directory.
dir=""
if [ -n "${1:-}" ]; then
	if [ -d "$1" ]; then
		dir="$1"
	else
		die "not a directory: $1"
	fi
fi
if [ -z "$dir" ]; then
	if top=$(git -C "$PWD" rev-parse --show-toplevel 2>/dev/null) && [ -n "$top" ]; then
		dir="$top"
	fi
fi
if [ -z "$dir" ] && [ -n "${CLAUDE_PROJECT_DIR:-}" ] && [ -d "$CLAUDE_PROJECT_DIR" ]; then
	dir="$CLAUDE_PROJECT_DIR"
fi
if [ -z "$dir" ]; then
	dir="$PWD"
fi
if ! dir=$(cd "$dir" 2>/dev/null && pwd); then
	die "cannot enter directory: ${1:-$PWD}"
fi

# Locate the diffwalk binary: PATH first, then the default go install path.
# Closing an existing pane does not need the binary, so this runs only when a
# new pane is about to be opened.
bin=""
resolveDiffwalk() {
	if [ -n "$bin" ]; then
		return 0
	fi
	if command -v diffwalk >/dev/null 2>&1; then
		bin=$(command -v diffwalk)
	elif [ -x "${HOME:-}/go/bin/diffwalk" ]; then
		bin="${HOME}/go/bin/diffwalk"
	fi
	if [ -z "$bin" ]; then
		info "diffwalk is not on PATH; install it with: go install github.com/lonsty/diffwalk/cmd/diffwalk@latest"
		info "then run diffwalk in $dir"
		exit 0
	fi
}

# ---------- tmux ----------
# tmux is used when TMUX is set, or when a background/daemon Claude Code
# session (which does not inherit TMUX) is running while tmux has an attached
# client. The split targets the focused attached client's session (or the
# first attached one). Panes opened by the plugin carry the @diffwalk_dir
# user option; a matching live pane is closed instead of opening another.
tmux_bin=$(command -v tmux 2>/dev/null || true)
if [ -n "$tmux_bin" ]; then
	tmux_target=()
	tmux_ready=0
	if [ -n "${TMUX:-}" ]; then
		tmux_ready=1
	else
		clients=$("$tmux_bin" list-clients -F '#{client_session} #{client_flags}' 2>/dev/null || true)
		# Match only the flags column (the last field), so a session named
		# "focused-dev" does not masquerade as the focused client.
		session=$(printf '%s\n' "$clients" | awk '$1 != "" && $NF ~ /focused/ {print $1; exit}')
		if [ -z "$session" ]; then
			session=$(printf '%s\n' "$clients" | awk '$1 != "" && $NF ~ /attached/ {print $1; exit}')
		fi
		if [ -n "$session" ]; then
			tmux_ready=1
			tmux_target=(-t "$session")
		fi
	fi
	if [ "$tmux_ready" = 1 ]; then
		existing=$("$tmux_bin" list-panes -a -F '#{pane_id}|#{pane_dead}|#{@diffwalk_dir}' 2>/dev/null |
			awk -F'|' -v want="$dir" '$2 == 0 && $3 == want {print $1; exit}')
		if [ -n "$existing" ]; then
			# Target only the pane id: tmux lets the last -t win, so adding
			# the attached session's -t here would discard the pane target.
			if ! "$tmux_bin" kill-pane -t "$existing" >/dev/null 2>&1; then
				info "tmux close failed; close diffwalk pane $existing manually"
				exit 0
			fi
			info "closed diffwalk pane $existing at $dir"
			exit 0
		fi
		resolveDiffwalk
		quoted_bin=$(shellQuote "$bin")
		split_args=(-h -d -l "${DIFFWALK_PANE_SIZE:-50%}")
		if [ "${#tmux_target[@]}" -gt 0 ]; then
			split_args+=("${tmux_target[@]}")
		fi
		split_args+=(-c "$dir" -P -F '#{pane_id}' "$quoted_bin")
		pane=$("$tmux_bin" split-window "${split_args[@]}" 2>/dev/null) || {
			info "tmux split failed; run diffwalk in $dir instead"
			exit 0
		}
		if [ -n "$pane" ]; then
			"$tmux_bin" set-option -p -t "$pane" @diffwalk_dir "$dir" >/dev/null 2>&1
		fi
		info "opened diffwalk pane ${pane:-new pane} at $dir"
		exit 0
	fi
fi

# ---------- zellij ----------
zellij_bin=$(command -v zellij 2>/dev/null || true)
if [ -n "${ZELLIJ:-}" ] && [ -n "$zellij_bin" ]; then
	panes=$("$zellij_bin" action list-panes --json 2>/dev/null || true)
	if [ -n "$panes" ]; then
		existing=$(printf '%s' "$panes" | python3 -c '
import json, sys
want = sys.argv[1]
try:
    data = json.load(sys.stdin)
except Exception:
    sys.exit(0)
for p in data if isinstance(data, list) else []:
    if not isinstance(p, dict):
        continue
    if p.get("exited"):
        continue
    cwd = (p.get("pane_cwd") or "/").rstrip("/") or "/"
    cmd = str(p.get("pane_command") or p.get("terminal_command") or "")
    if cwd == (want.rstrip("/") or "/") and "diffwalk" in cmd:
        print(p.get("id", ""))
        break
' "$dir" 2>/dev/null || true)
		if [ -n "$existing" ]; then
			# zellij closes the focused pane, so focus the match first.
			if ! "$zellij_bin" action focus-pane-id "$existing" >/dev/null 2>&1 ||
				! "$zellij_bin" action close-pane >/dev/null 2>&1; then
				info "zellij close failed; close diffwalk pane terminal_$existing manually"
				exit 0
			fi
			info "closed diffwalk pane terminal_$existing at $dir"
			exit 0
		fi
	fi
	resolveDiffwalk
	pane=$("$zellij_bin" action new-pane -d right --cwd "$dir" --name diffwalk --no-focus --close-on-exit -- "$bin" 2>/dev/null || true)
	if [ -n "$pane" ]; then
		info "opened diffwalk pane $pane at $dir"
		exit 0
	fi
	info "zellij split failed; run diffwalk in $dir instead"
	exit 0
fi

# ---------- wezterm ----------
# Only when the session itself is inside a wezterm pane ($WEZTERM_PANE): the
# CLI never starts a mux server on its own. The pane title "diffwalk:<dir>"
# is set through OSC 2 before exec so later calls can find and close it.
wez_bin=$(command -v wezterm 2>/dev/null || true)
if [ -n "${WEZTERM_PANE:-}" ] && [ -n "$wez_bin" ]; then
	title="diffwalk:$dir"
	existing=$("$wez_bin" cli --no-auto-start list --format json 2>/dev/null | python3 -c '
import json, sys
title = sys.argv[1]
try:
    data = json.load(sys.stdin)
except Exception:
    sys.exit(0)
for p in data if isinstance(data, list) else []:
    if not isinstance(p, dict):
        continue
    if p.get("title") == title or (p.get("title", "").startswith("diffwalk:") and p.get("cwd", "").rstrip("/") == sys.argv[2].rstrip("/")):
        print(p.get("pane_id", ""))
        break
' "$title" "$dir" 2>/dev/null || true)
	if [ -n "$existing" ]; then
		if ! "$wez_bin" cli --no-auto-start kill-pane --pane-id "$existing" >/dev/null 2>&1; then
			info "wezterm close failed; close diffwalk pane $existing manually"
			exit 0
		fi
		info "closed diffwalk pane $existing at $dir"
		exit 0
	fi
	resolveDiffwalk
	quoted_bin=$(shellQuote "$bin")
	quoted_title=$(shellQuote "$title")
	# Set the pane title with OSC 2, then exec diffwalk in the new pane.
	wrapped="printf '\\033]2;%s\\007' $quoted_title; exec $quoted_bin"
	# wezterm --percent takes a bare integer, while tmux/zellij style sizes use
	# a trailing %; strip it so DIFFWALK_PANE_SIZE works for every backend.
	percent="${DIFFWALK_PANE_SIZE:-50%}"
	percent="${percent%%%}"
	pane=$("$wez_bin" cli split-pane --right --cwd "$dir" --percent "$percent" -- sh -c "$wrapped" 2>/dev/null || true)
	if [ -n "$pane" ]; then
		info "opened diffwalk pane $pane at $dir"
		exit 0
	fi
	info "wezterm split failed; run diffwalk in $dir instead"
	exit 0
fi

# ---------- kitty ----------
# Remote control must be enabled (allow_remote_control); when it is not, ls
# fails and the manual hint below is printed. --keep-focus keeps the Claude
# Code window focused. close-window matches an existing diffwalk window in
# the same cwd; when none matches, a new window is launched.
kitten_bin=$(command -v kitten 2>/dev/null || command -v kitty 2>/dev/null || true)
if [ -n "${KITTY_LISTEN_ON:-}" ] && [ -n "$kitten_bin" ]; then
	if "$kitten_bin" @ ls >/dev/null 2>&1; then
		title="diffwalk:$dir"
		# close-window exits non-zero when no window matches. The cwd value is
		# double-quoted in the match expression so spaces survive.
		escaped=$(printf '%s' "$dir" | sed -e 's/[][\\.^$*+?(){}|]/\\&/g' -e 's/"/\\"/g')
		if "$kitten_bin" @ close-window --match "cwd:\"^${escaped}\$\" and title:^diffwalk:" >/dev/null 2>&1; then
			info "closed diffwalk pane at $dir"
			exit 0
		fi
		resolveDiffwalk
		pane=$("$kitten_bin" @ launch --location=vsplit --cwd "$dir" --title "$title" --keep-focus -- "$bin" 2>/dev/null || true)
		if [ -n "$pane" ]; then
			info "opened diffwalk pane $pane at $dir"
			exit 0
		fi
		info "kitty split failed; run diffwalk in $dir instead"
		exit 0
	fi
fi

manualHint "$dir"
exit 0
