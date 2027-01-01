# Spec Delta

## ADDED Requirements

### Requirement: 评论概览过滤键位文档与回复过滤一致

keymap 表 MUST 存在 `comments-reload`（`r`，评论概览上下文，提示 `r`/`reload`），`comments-filter` 的说明 MUST 指出过滤覆盖路径、正文（含回复）与作者；README 的 Comments overview 段落与生成过的 keymap 块 MUST 同步（`UPDATE_README=1` 刷新）。

#### Scenario: 键位表与 README 一致
- **WHEN** 运行 `go test ./internal/ui -run TestReadmeKeymapUpToDate` 并查看帮助页评论概览小节
- **THEN** README keymap 块最新且包含 `r` 重载行，`comments-filter` 说明提到回复

#### Scenario: 概览过滤与 CLI 文本过滤语义一致
- **WHEN** 同一范围内线程的回复含关键词，用户分别在概览输入 `/ 关键词` 与运行 `diffwalk comment list --text 关键词`
- **THEN** 两者都把该线程视为命中
