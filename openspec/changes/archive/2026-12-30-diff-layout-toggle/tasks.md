# Tasks

## 1. 实现

- [x] 1.1 `internal/ui/diff.go`：`diffLayout` 三态、`parseDiffLayout`、`deltaArgs`/`renderWithDelta` 布局参数与两个调用点捕获局部变量、`diffLayoutKey` 与 `layoutLabel`、`rerenderCmd` 捕获布局。
- [x] 1.2 `internal/ui/style.go`/`model.go`：`Options.Layout`、`OptionsFromEnv` 读 `DIFFWALK_LAYOUT`、`diffState.layout` 与 `New` 初始化。
- [x] 1.3 `internal/ui/keymap.go`：`diff-layout` 条目；`internal/ui/pagespec.go`：diff 标题布局 badge、idle hint 加 `diff-layout`。
- [x] 1.4 文档：README 配置表与布局说明、`cmd/diffwalk/main.go` usageTail 环境变量说明；`UPDATE_README=1` 重新生成 keys 块。

## 2. 测试与校验

- [x] 2.1 `internal/ui/diff_layout_test.go`：解析/环境、deltaArgs 三态×宽度、按键循环与重渲染命令、状态保持（光标/搜索/折叠）、模态隔离、标题/hint、真实 delta 窄宽 split 解析（有 delta 时）。
- [x] 2.2 README/help 文档一致性测试（DIFFWALK_LAYOUT 行与 `s` 键位行）。
- [x] 2.3 CI 等价检查 + `openspec validate diff-layout-toggle --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
