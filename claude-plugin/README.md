# diffwalk Claude Code plugin

Open or close [diffwalk](https://github.com/lonsty/diffwalk) in a split pane
beside the current Claude Code session, automatically rooted at the repository
of the project you are working in. Review a change set and leave review
comments on the left while the agent keeps working on the right.

## What it provides

- `/diffwalk:toggle` — a slash command that opens a right-hand split pane in
  the terminal hosting the session (tmux, zellij, wezterm or kitty), keeping
  focus in the Claude Code pane, and runs `diffwalk` at the repository root.
  Running it again for the same directory closes the plugin-opened diffwalk
  pane instead of opening another. Only panes tagged by the plugin are closed.
  When the directory is not a git repository, diffwalk opens its repository
  picker there. The command takes no user arguments; it uses the session's
  working directory, git root or `$CLAUDE_PROJECT_DIR`.

The command runs a bundled script through dynamic shell execution
(`allowed-tools: Bash(bash *)`), so Claude does not need to make a tool call
or spend a turn launching the pane.

## Requirements

- `diffwalk` on `PATH` (or at `~/go/bin/diffwalk`):
  `go install github.com/lonsty/diffwalk/cmd/diffwalk@latest`
- A detected split-pane backend: tmux (`$TMUX`, or an attached tmux client
  for background/daemon sessions), zellij (`$ZELLIJ`), wezterm
  (`$WEZTERM_PANE`), or kitty (`$KITTY_LISTEN_ON` with
  `allow_remote_control`). No server or terminal is started automatically.
  Without a backend the command prints a copyable `cd '<dir>' && diffwalk`
  hint and exits successfully.

## Try it locally

Load the plugin for one session without installing it:

```bash
claude --plugin-dir /path/to/diffwalk/claude-plugin
```

Or install from GitHub through the marketplace at the repository root, or
point Claude Code at the directory via `CLAUDE_CODE_PLUGIN_DIRS`:

```bash
claude plugin marketplace add lonsty/diffwalk
claude plugin install diffwalk@diffwalk
```

For a local clone use `claude plugin marketplace add /path/to/diffwalk` (the
repository root, not this folder). The marketplace manifest lives at
`.claude-plugin/marketplace.json` in the repository root.

After a new plugin version is published, update an installed copy with:

```bash
claude plugin marketplace update diffwalk
claude plugin update diffwalk@diffwalk
```

and reload plugins in the session (`/reload-plugins`). The plugin cache is
keyed by `plugin.json`'s version, so the version is bumped whenever the
command behavior changes. The plugin is still pre-release (`0.0.1`, below
`0.1.0` until a release is cut); `claude plugin update` does not downgrade,
so an install that already cached a higher version must remove that cache
directory and update again.

## How Claude Code handles split panes

Claude Code has no first-party API for embedding an arbitrary TUI inside the
session sidebar. Desktop panes, mods and agent-team split views only render
Claude Code's own components or teammates. The practical path for a companion
TUI is a plugin command that shells out to a terminal multiplexer
(`tmux split-window`), which is what this plugin does.

## Files

```
claude-plugin/
├── .claude-plugin/plugin.json
├── .claude-plugin/icon.png
├── commands/toggle.md
└── scripts/toggle-diffwalk.sh
```

The repository-root `.claude-plugin/marketplace.json` lists this plugin with
`source: "./claude-plugin"`.

## Limits

- One split pane is toggled per directory; `/diffwalk:toggle` closes it when
  open.
- `DIFFWALK_PANE_SIZE` overrides the default `50%` split size.
- Without a supported backend the split is not attempted; the command prints a
  manual hint.
- Multiple tmux servers: only the default tmux server is queried for attached
  clients.
- kitty requires `allow_remote_control`; without it the command falls back to
  the manual hint.
