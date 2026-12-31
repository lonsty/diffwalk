# Tasks

## 1. 实现

- [x] 1.1 `internal/diff/ignore.go`：规则来源行号/文本、`Rules()`、`MatchInfo`、`Match` 复用。
- [x] 1.2 `cmd/diffwalk/ignore.go`：`runIgnoreCLI`、check/rules/path/init 与路径归一化。
- [x] 1.3 `cmd/diffwalk/main.go` 分派与 usage；README `## Ignore CLI` 文档。

## 2. 测试与校验

- [x] 2.1 `internal/diff/ignore_test.go` 新增来源/MatchInfo 用例。
- [x] 2.2 `cmd/diffwalk/ignore_test.go` 覆盖四个子命令与错误路径。
- [x] 2.3 CI 等价检查 + `openspec validate ignore-cli --strict`。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
