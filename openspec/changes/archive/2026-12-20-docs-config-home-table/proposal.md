# Proposal

## Why

README 的 Configuration 表列出 `DIFFWALK_BASE`、`DIFFWALK_COMPARE`、`DIFFWALK_THEME`、`DIFFWALK_ICONS` 与 `NO_COLOR`，却漏了 `DIFFWALK_HOME`（已在正文与 `--help` 中描述，用于覆盖全局 SQLite 数据目录），配置入口不完整。

## What Changes

- 在 README Configuration 表中加入 `DIFFWALK_HOME` 一行（默认未设置 → `~/.diffwalk`，含义为评论与审阅标记的 SQLite 数据目录）。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

无（纯文档更正，行为规格不变）。

## Impact

- `README.md`：Configuration 表新增一行。
