# Proposal

## Why

`diffwalk comment show <id> --json` 与 `list --json` 使用同一 `cliComment` 结构，但 `show` 硬编码 `outdated=false`、`outdatedUnknown=true` 且 `scope` 为空，即使评论所属范围正是当前范围或可由 `list` 推导；而 `list` 能给出真实的 `scope`、`outdated` 状态。这让依赖 `show --json` 的 agent 无法判断评论是否 outdated 或属于哪个范围，只能再调用 `list` 交叉查找。同时 `show` 没有复用 `list` 的范围参数，用户无法像 `list` 那样指定 `--scope`/`--base`/`--target`/`--compare` 判断 outdated。

## What Changes

- 存储层提供按评论 ID 查询其所属范围键的方法（限定当前仓库）；`show <id>` 按该范围读取范围元数据（模式、基线 commit）。
- `diffwalk comment show <id> [--json]` 接受与 `list` 相同的范围标志（`--scope`、`--base`、`--target`、`--compare`）：默认使用从当前工作树推导出的范围判断该评论是否 outdated；若评论属于该范围则输出真实 `scope` 与 `outdated`（以及 `outdatedUnknown`），否则 `outdated` 未知（`outdatedUnknown=true`），仍返回该评论（`show` 按 ID 跨范围可见，仅限当前仓库）。
- 文本输出 `show` 增加 `scope:` 行并标注 `(outdated)`（当已知）。
- 清理存储层残留未使用字段（`Reattach`、`readOnly`、`homeDir`）。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `comment-cli`: `show` 的范围参数、输出字段（`scope`/`outdated`）与文本展示。
- `comment-storage`: 按评论 ID 查询所属范围键。

## Impact

- `internal/store/store.go`：新增 `CommentScope(id)` 查询并清理死字段。
- `cmd/diffwalk/comment.go`：`cmdShow` 解析范围标志、计算 outdated、输出 scope。
- `cmd/diffwalk/comment_test.go`：新增／调整 `show` 测试。
