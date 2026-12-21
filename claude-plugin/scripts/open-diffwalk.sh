#!/usr/bin/env bash
# Open diffwalk in a tmux side pane at the current project's directory.
#
# Called by the /diffwalk:open plugin command through Claude Code's dynamic
# shell execution. It locates the repository (explicit argument, then git
# work tree of the current directory, then $CLAUDE_PROJECT_DIR, then $PWD),
# finds the diffwalk binary, and splits the current tmux window horizontally.
# The new pane is created detached (-d) so the Claude Code pane keeps focus.
#
# Missing tmux or diffwalk prints an actionable hint and exits 0: dynamic
# command output must not turn the slash command into a failure. An explicit
# directory argument that is not a directory is a user error and exits 1.

set -uo pipefail

die() {
	printf 'diffwalk plugin: %s\n' "$1" >&2
	exit 1
}

info() {
	printf 'diffwalk plugin: %s\n' "$1"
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
bin=""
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

# tmux must be reachable from the command's PATH.
tmux_bin=$(command -v tmux 2>/dev/null || true)
if [ -z "$tmux_bin" ]; then
	info "tmux is needed to open a split pane; run diffwalk in $dir instead"
	exit 0
fi

# Background/daemon Claude Code sessions do not inherit the user's terminal
# environment, so TMUX can be empty even though tmux has an attached client.
# In that case target the focused attached client's session (or the first
# attached one) so the pane still opens in the user's session.
target=()
if [ -z "${TMUX:-}" ]; then
	clients=$("$tmux_bin" list-clients -F '#{client_session} #{client_flags}' 2>/dev/null || true)
	# Match only the flags column (the last field), so a session named
	# "focused-dev" does not masquerade as the focused client.
	session=$(printf '%s\n' "$clients" | awk '$1 != "" && $NF ~ /focused/ {print $1; exit}')
	if [ -z "$session" ]; then
		session=$(printf '%s\n' "$clients" | awk '$1 != "" && $NF ~ /attached/ {print $1; exit}')
	fi
	if [ -z "$session" ]; then
		info "tmux is needed to open a split pane; run diffwalk in $dir instead"
		exit 0
	fi
	target=(-t "$session")
fi

# -d keeps focus on the Claude Code pane, -h puts diffwalk on the right and
# -l 50% gives it half the window. tmux runs the command through /bin/sh, so
# single-quote the binary path to survive spaces or shell metacharacters in
# it. Pane output is captured so the command can report the new pane.
quoted_bin="'$(printf '%s' "$bin" | sed "s/'/'\\\\''/g")'"
split_args=(-h -d -l "${DIFFWALK_PANE_SIZE:-50%}")
if [ "${#target[@]}" -gt 0 ]; then
	split_args+=("${target[@]}")
fi
split_args+=(-c "$dir" -P -F '#{pane_id}' "$quoted_bin")
pane=$("$tmux_bin" split-window "${split_args[@]}" 2>/dev/null) || {
	info "tmux split failed; run diffwalk in $dir instead"
	exit 0
}
info "opened diffwalk in pane ${pane:-new pane} at $dir"
