# Design

- 共享助手：沿用 `cmd/diffwalk/comment.go` 的 `parsePageFlags(stderr, sub, pf)` 与泛型 `pageRows[T]`。
- `comment summary`（`cmd/diffwalk/comment.go`）：
  - `parseFlagsMulti` 的 value flags 增加 `limit`/`offset`；在解析完排序与冲突检查后调用 `parsePageFlags(c.stderr, "comment summary", pf)`，非法值退出 2。
  - 在 `sortSummaryPaths` 之后分页：`--by-dir` 分页 `dirs` 切片，否则分页 `paths` 切片；`total` 计数与 `cliSummary.Counts` 保持全量。
  - `cliSummary` 增加 `Limit *int json:"limit,omitempty"`、`Offset *int json:"offset,omitempty"`，显式给出标志时赋值（含 `--offset 0`）。
  - 文本的 `total:` 头保持全量，只少打印被分页掉的行；JSONL 只输出分页后的行；越界页 `paths`/`dirs` 为 `[]`、JSONL 无输出、文本仅一行 `scope:` 与 `total:`，退出 0。
- `comment scopes`（`cmd/diffwalk/comment.go`）：
  - `parseFlags` 的 value flags 增加 `limit`/`offset`；`--prune` 时拒绝：`diffwalk comment scopes: --limit only applies when listing (not with --prune)` / `--offset ...`。
  - 校验后 `sortScopes` 后对 `scopes` 分页；JSON 为数组（与 `comment list --json` 一致不回显）；文本只打印分页行；空页沿用 `no stored scopes` / `no empty scopes`。
- `stats`（`cmd/diffwalk/stats.go`）：
  - `parseFlags` 的 value flags 增加 `limit`/`offset`；无 `--by-dir` 时拒绝 `diffwalk stats: --limit only applies with --by-dir` / `--offset ...`；校验后排序再分页 `*res.Dirs`。
  - `statsResult` 增加 `Limit *int json:"limit,omitempty"`、`Offset *int json:"offset,omitempty"`，显式给出时赋值（含 `--offset 0`）。
  - 文本表只渲染分页后的行（越界页只剩表头行），`files/added/deleted/attention/low` 汇总保持全量。
- completion（`cmd/diffwalk/completion.go`）：summary/scopes 的 `subFlags` 加 `--limit`/`--offset`；stats 为硬编码 flat 命令列表，bash/zsh/fish 的选项列表与值型选项分支（`--limit`/`--offset` 不提供取值）同步；summary 的 zsh/fish 特例分支同步。
- 文档：`commentUsage`、`statsUsage`、README 用量与说明同步。
- 测试：新增 `cmd/diffwalk/summary_scopes_stats_limit_test.go`，覆盖三处分页（文本/JSON/JSONL/排序后分页/越界/非法值/冲突/回显）与 completion 断言。
