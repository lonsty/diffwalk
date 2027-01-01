# Design

## 决策

- `cmd/diffwalk/stats.go` `run`：解析入口先调用现有 `extractMarkPaths(args)`
  取出 `--path PATTERN` 列表与剩余参数，剩余参数再走 `parseFlags`（因此 `--path`
  不进 `pf.values`/`pf.multi`，`--path=...`、`--path PATTERN` 两种写法都支持，
  且 glob 中的逗号/空格不被拆分；`--help` 由 `parseFlags` 的 help 预扫描处理，
  注意 `--path --help`：`extractMarkPaths` 会报 `flag --path needs a value`，
  但帮助优先——与 mark 一致：先 `if hasHelpFlag(args)` 直接输出 usage）。
- 每个 PATTERN 用 `validateMarkGlob` 校验，失败报
  `diffwalk stats: --path <pat>: invalid pattern: ...` exit 2。
- 过滤：`files = filterFilesByPatterns(files, patterns)`（新 helper，基于
  `matchMarkGlob`，保持原顺序；无 pattern 时原样返回）。过滤发生在
  `buildStatsResult` 之前，因此摘要、attention/low 拆分、`--by-dir`/`--by-status`
  聚合、排序、分页和 JSON 全自动基于过滤后集合。
- 文档：usage synopsis `[--path PATTERN]...` + 说明段；README Stats synopsis 与正文；
  completion `stats` 选项加 `--path`（隐藏值提示，不加取值列表）。
- 测试：`cmd/diffwalk/stats_path_filter_test.go`（用现有 stats 测试 helper）：
  单 pattern、`**` 跨段、多 pattern 并集、逗号不切分、`--by-dir`/`--by-status`
  过滤后聚合、`--json`/`--jsonl`、无匹配 `no files`、非法 glob 与缺失值 exit 2、
  帮助优先、completion 含 `--path`、README 同步。
