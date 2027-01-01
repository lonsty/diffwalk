# Design

## 决策

- `cmd/diffwalk/mark.go` `cmdList`：
  - 入口先 `hasHelpFlag(args)` → 输出 `markUsage` exit 0（help 优先于 --path 缺失值）。
  - `extractMarkPaths(args)` 取 `--path PATTERN` 列表与 `rest`；`validateMarkGlob` 校验，
    失败报 `diffwalk mark list: --path <pat>: invalid pattern: ...` exit 2。
  - `rest` 走原 `parseFlags`；其余校验不变；`--path` 与 `--stale`/`--scope` 同时给出
    exit 2（`--path cannot be combined with --stale` / `--scope`）。
  - 过滤：在遍历 `st.files` 构造 `res.Files` 时（`resolveMarkState` 后）用
    `filterFilesByPatterns`（stats 新增的 helper 可复用，或 mark.go 内调用
    `filterFilesByPatterns(st.files, pathPatterns)`）替换 files 列表；后续计数/排序/
    分页/`--count` 全部自然生效（计数循环在过滤后集合上跑）。
  - `--count` 与 `--path` 兼容（不再互相排斥）；`--json`/`--jsonl` 输出过滤后的行。
- usage 增加 `[--path PATTERN]...`；README Mark CLI synopsis + 段落；completion
  `"list"` 选项加 `--path`（zsh 值选项列表加 `--path`；fish `__fish_prev_arg_in` 条件
  已覆盖 `--path`? 检查 mark list 的 fish 条件并补）。
- 测试：`cmd/diffwalk/mark_list_path_filter_test.go`：过滤后 reviewed/unreviewed 计数、
  `--count`+`--path`、`--json`/`--jsonl`、排序分页、与 reviewed/low-attention 交集、
  无匹配、非法 glob/缺失值、互斥、help 优先、completion/README。
