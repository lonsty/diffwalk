# Tasks

## 1. 实现

- [x] 1.1 `internal/ui/model.go` / `diff.go`：`diffHOff`/`diffMaxW`/`diffWide` 字段与加载计算、渲染偏移与重置路径。
- [x] 1.2 `internal/ui/diff.go`：`diffScrollLeft` / `diffScrollRight` 按键处理与夹紧。
- [x] 1.3 `internal/ui/keymap.go` / `pagespec.go`：两个键位条目、tail `col N`；README 段落与生成表。

## 2. 测试与校验

- [x] 2.1 新增 `internal/ui/diff_hscroll_test.go`；更新 keymap dispatch 测试。
- [x] 2.2 CI 等价检查 + `openspec validate diff-horizontal-scroll --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
