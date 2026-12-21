# Proposal

## Why

插件安装使用 `~/.claude/plugins/cache/diffwalk/diffwalk/<version>`。`claude plugin update diffwalk@diffwalk` 仅在 `plugin.json` 版本号变化时才认为有新版本；0.1.0 下的行为变更（attached tmux 回退、仓库根 marketplace、多后端与去重）已推送 GitHub，但已安装用户的本机 cache 仍停在旧脚本，导致 `/diffwalk:open` 不带 `@diffwalk_dir` 标签、重复打开、且缺少 zellij/wezterm/kitty 支持。

## What Changes

- 将 `claude-plugin/.claude-plugin/plugin.json` 的 `version` 从 `0.1.0` 提升到 `0.2.0`（多后端 + 去重 + 安全参数处理为 minor 功能）。
- 文档说明升级步骤：`claude plugin marketplace update diffwalk` 后 `claude plugin update diffwalk@diffwalk`（或重新安装），再 `/reload-plugins`。
- 测试校验 plugin.json 版本与 marketplace 条目一致，防止以后只改行为不 bump 版本。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `claude-code-plugin`: 插件版本升级与版本一致性校验。

## Impact

- `claude-plugin/.claude-plugin/plugin.json`、测试、README、规格。
