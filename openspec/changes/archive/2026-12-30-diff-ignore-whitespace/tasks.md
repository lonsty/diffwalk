# Tasks

## 1. 实现

- [x] 1.1 `internal/git/git.go`：`FileDiffIgnoreWhitespace`（`-w`，含 untracked `--no-index`）、`ListChangedRangeOpts`/`listChangedRange`/`diffRawNumstat` 的 `ignoreWS` 参数与回退路径；原 API 保持默认 false。
- [x] 1.2 `internal/ui/style.go`/`model.go`：`Options.IgnoreWhitespace`、`OptionsFromEnv` 读 `DIFFWALK_WHITESPACE`、`diffState.diffIgnoreWS` 与 `New` 初始化、`reloadInput` 传递。
- [x] 1.3 `internal/ui/diff.go`：`diffWhitespaceKey`、loadCmdModeOpt 用 ignore 变体、`rerenderCmd` 捕获；`pagespec.go` 标题 badge 与 idle hint；`keymap.go` `diff-whitespace` 条目。
- [x] 1.4 文档：README 配置表与说明、`cmd/diffwalk/main.go` usageTail；`UPDATE_README=1` 重新生成 keys 块。

## 2. 测试与校验

- [x] 2.1 `internal/git/git_whitespace_test.go`：忽略空白的列表与 diff、默认行为不变、untracked。
- [x] 2.2 `internal/ui/diff_whitespace_test.go`：环境解析、按键切换与重加载、badge/hint、模态隔离、文档一致性；更新 `hint_builder_test.go` `diffDefault`。
- [x] 2.3 CI 等价检查 + `openspec validate diff-ignore-whitespace --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
