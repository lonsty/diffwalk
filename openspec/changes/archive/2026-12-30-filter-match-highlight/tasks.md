# Tasks

## 1. 实现

- [x] 1.1 `internal/ui/filter_highlight.go`：`substringMatchSpans`、`fuzzyMatchSpans`、`lineBuilder.writeMatchText`（含保留原有粗体的变体）。
- [x] 1.2 接入 `tree.go buildRow`、`repo_picker.go renderRepoRow`、`claude_sessions.go renderClaudeRow`、`picker.go pickerBranchRow`/`writeBranchLabel` 模糊高亮。
- [x] 1.3 README 过滤/搜索说明提及命中字符高亮。

## 2. 测试与校验

- [x] 2.1 `internal/ui/filter_match_highlight_test.go` 覆盖 span 计算、各页面高亮与文本/宽度不变、清空无残留。
- [x] 2.2 参考字节测试在过滤态比较剥离 ANSI 文本；空过滤保持字节一致。
- [x] 2.3 CI 等价检查 + `openspec validate filter-match-highlight --strict` + `/code-review medium` 修正。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
