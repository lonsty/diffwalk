# Proposal

## Why

插件 `0.2.0` 超过未发布阶段应有的版本号；同时 `/diffwalk:open` 只有打开没有关闭，且再次调用复用 pane 的语义无法关闭已存在的分屏，多次调用还会把 pane id 等信息注入会话上下文。

## What Changes

- 插件清单与根 marketplace 版本从 `0.2.0` 降为 `0.0.1`（尚未正式发布，不进到 `0.1.0`）。
- 用单一命令 `/diffwalk:toggle` 替代 `/diffwalk:open`：同目录存在插件打开的 diffwalk pane 时关闭它，否则打开新分屏。
- 关闭只作用于插件标记/标题匹配的 pane（tmux `@diffwalk_dir`；zellij/wezterm/kitty 按目录与 diffwalk 命令/标题），不误杀其他 pane。
- 移除 `DIFFWALK_PLUGIN_NEW` 强制新建与复用语义；脚本输出压缩为一行短句，减少注入会话上下文。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `claude-code-plugin`: 命令改为单命令开关、版本 `0.0.1`、移除强制新建环境变量。

## Impact

- `claude-plugin/commands/toggle.md`（替换 `open.md`）、`claude-plugin/scripts/toggle-diffwalk.sh`（替换 `open-diffwalk.sh`）。
- `claude-plugin/.claude-plugin/plugin.json`、`.claude-plugin/marketplace.json`：版本 `0.0.1` 与描述。
- `internal/plugin/plugin_test.go`、`README.md`、`claude-plugin/README.md`。
- 规格 `claude-code-plugin` 更新。
