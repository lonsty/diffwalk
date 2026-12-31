# Tasks

## 1. 实现

- [x] 1.1 `cmd/diffwalk/ignore.go` `cmdCheck`：`--stdin`/`--quiet`/`--jsonl`/`--null` 解析、互斥校验与输出。
- [x] 1.2 `ignoreUsage` 与 README 更新。

## 2. 测试与校验

- [x] 2.1 `cmd/diffwalk/ignore_test.go`：stdin 换行/NUL、quiet、jsonl、互斥、缺路径用例。
- [x] 2.2 CI 等价检查 + `openspec validate ignore-rule-cli --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
