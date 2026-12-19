# Proposal

## Why

注释、CLI 语法与帮助输出有几处小不一致：`diffwalk comment list` 对单条消息输出 `(1 messages)`；`diffwalk --help` 的环境变量段缺少 `DIFFWALK_HOME`（README 已记录该变量）；README 键位表由键位表生成的评论编辑器标题仍写「open from the diff page with `i` or double-click」，未提及回复编辑器（`a`）；`internal/ui/ReviewStore` 与 `internal/store` 残留无调用方的 `LastError`、`modeOf` 包装。这些都是文案/死代码整理，不改主体行为。

## What Changes

- CLI `comment list` 的单复数文案修正：1 条消息输出 `(1 message)`，多条输出 `(N messages)`，同步测试与规格文本。
- `diffwalk --help` 环境变量段加入 `DIFFWALK_HOME`（覆盖全局 SQLite 数据目录，缺省 `~/.diffwalk`），与 README Configuration 表一致。
- 键位表生成的 README 评论编辑器标题改为说明新建/编辑（`i` 或双击）与回复（`a`）共用同一编辑器；同步帮助页/README 相关文案。
- 删除无调用方的死代码：`store.DB.LastError`、`ReviewStore.LastError`、`ReviewStore.modeOf` 及其未使用字段；`ReviewStore.Save` 仅测试使用，改为测试直接调用 `SaveMarks` 后删除该包装，保持单一入口。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `comment-cli`: `list` 文本摘要的 `message`/`messages` 单复数文案。
- `terminal-ui`: `--help` 环境变量说明补全 `DIFFWALK_HOME`；README/帮助的评论编辑器标题说明回复入口。

## Impact

- `cmd/diffwalk/comment.go`、`cmd/diffwalk/comment_test.go`、`cmd/diffwalk/main.go`、`README.md`。
- `internal/ui/store.go`、`internal/store/store.go`、`internal/ui/store_test.go`。
- `internal/ui/keymap.go`（README 标题在 `readmeKeymapMarkdown`）。
