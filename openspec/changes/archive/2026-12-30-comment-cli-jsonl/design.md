# Design

- `cmdList`：
  - flags: `parseFlagsMulti(args, ..., []string{"json", "count", "reverse", "jsonl"}, ...)`。
  - validation: if `pf.bools["jsonl"] && (pf.bools["json"] || pf.bools["count"])` → error exit 2: `--jsonl cannot be combined with --json or --count`.
  - output branch (before `--json`): 若 `pf.bools["jsonl"]`：`enc := json.NewEncoder(c.stdout)`（默认无缩进，自动换行）；对每个 item 构造 `toCLIComment` 并 `enc.Encode(out)`；返回 0（errors → stderr + 1）。空 items 不输出任何字节。
- `cmdSummary`：
  - flags 加 `"jsonl"`；`--json` 与 `--jsonl` 互斥 exit 2：`--jsonl cannot be combined with --json`。
  - 输出：每条 `paths` 的 `cliPathCounts` 一行 JSON（字段 path/total/open/resolved/outdated；`LatestUpdated` 已 `json:"-"` 不输出），顺序沿用 `sortSummaryPaths`；空 paths 无输出。
- usage 文本：在 `--json` 说明段附近加 `--jsonl prints one compact JSON object per line instead of an indented array (list) or summary object (summary); mutually exclusive with --json/--count.`。
- README：Comment CLI 部分加一句。
- 测试：参考 comment_test.go 中已有 runner helper（`runComment` 风格）写 `TestCommentCLIListJSONL`、`TestCommentCLISummaryJSONL`、`TestCommentCLIJSONLMutualExclusion`。

## 边界

- `list --jsonl --reverse` 顺序与 `--json` 相同；`--status/--path/--author/--text` 过滤相同。
- summary `--jsonl` 输出行不含 `outdatedKnown`/`scope`（它们是总体字段，用 `summary --json`）。
