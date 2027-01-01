# Design: summary --stale

## 决策

- `cmdSummary` flag 解析增加 `stale` bool；与 `--by-author` 互斥（exit 2），
  允许与 `--by-dir`/`--depth N` 组合（按目录聚合 outdated）。
- 过滤逻辑：`stale` 模式下对每条 comment 仅当 `known && outdated[path][id]` 时计入
  counts（对应 `commentStatusType` 的 "outdated" 分支，其它类型跳过）；若
  `outdatedKnown` 为 false（显式 `--scope` 且非派生），报错退出 1，与现有
  `--status outdated` 使用 `c.statusKnownError` 保持一致。
- JSON：`cliSummary` 增 `Stale bool json:"stale,omitempty"`；`cliDirCounts`/`cliAuthorCounts`
  不变（stale 模式下 counts 即 outdated 计数，Total 为 outdated 总数）。
- JSONL：每行对象保持 shape，stale 字段加在 `cliPathCounts`/`cliDirCounts` 上？
  —— 不改单行 shape；`--jsonl` 文档说明 stale 模式下数值即 outdated 汇总。
- 文本：默认的行格式不变；`--stale` 在 `total:` 行后输出 `stale: <N> outdated`（N 为 outdated 总数），无匹配时计数为 0 且行列表为空。

测试：`summary_stale_test.go`（stale 计数与 `--status outdated` 一致、`--stale --depth 2` 目录聚合、
`--stale --by-author` 互斥 exit 2、无 DB/无 outdated 场景、jsonl 输出）。
