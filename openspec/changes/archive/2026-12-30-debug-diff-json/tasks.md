# Tasks

## 1. 实现

- [x] 1.1 `cmd/diffwalk/main.go`：`--json` 解析、`debugInfo` 结构与 JSON 渲染、文本与 JSON 共用采集逻辑。
- [x] 1.2 `usageTail` 与 README 提及 `--json`。

## 2. 测试与校验

- [x] 2.1 `cmd/diffwalk/main_test.go` 新增 JSON 测试。
- [x] 2.2 CI 等价检查 + `openspec validate debug-diff-json --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
