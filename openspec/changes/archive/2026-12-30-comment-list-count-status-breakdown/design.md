# Design

- `cmd/diffwalk/comment.go` `cmdList`：
  - 取消 `--json` 与 `--count` 的互斥（`--count --json` 允许），但 `--jsonl` 仍与 `--count`（以及 `--json`）互斥。
  - 新增 `cliListCounts` 结构，固定五字段形状 `{"total","open","resolved","outdated","outdatedKnown"}`（无 omitempty）；outdated 未知时 `outdated` 为 0、`outdatedKnown` 为 false。
  - 计数：遍历分页后的 `items`，对每项用 `commentStatusType(cm.Resolved, known && outdated[path][id])` 分到 open/resolved/outdated；unknown 时只有 open/resolved（outdated=0 且 outdatedKnown=false）。
  - 输出：`if pf.bools["count"] { if pf.bools["json"] { encode cliListCounts } else { 原文本 } return 0 }`，放在 `--json` 分支之前（需先检查 `--count` 与 `--json` 组合）。
  - 过滤/分页：沿用现有 `items`（已应用过滤、排序、reverse、分页）。
- usage（`commentUsage` 的 `--count` 说明）与 README（`list --count` 段）同步：`--count --json` 输出对象形态。
- 测试：新增 `cmd/diffwalk/comment_list_count_json_test.go`：fixture 含 open/resolved/outdated 评论，断言 `--count --json` 计数、`--count --json --status open` 过滤、`--count --json --limit 1` 分页、未知 outdated（显式 `--scope` 另一 scope）时 `outdatedKnown:false` 且 `outdated:0`、文本 `--count` 不变、`--jsonl --count` 仍退出 2、completion 断言 list 已有 `--count`/`--json`。
