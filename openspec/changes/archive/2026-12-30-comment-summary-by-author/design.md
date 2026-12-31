# Design

- `cmd/diffwalk/comment.go`：
  - `cliSummary` 增加 `ByAuthor bool json:"byAuthor,omitempty"` 与 `Authors *[]cliAuthorCounts json:"authors,omitempty"`；新增 `type cliAuthorCounts struct { Author string json:"author"; Total, Open, Resolved, Outdated int }`。
  - `cmdSummary` 的 bool flags 加 `by-author`；冲突：`--by-dir` 与 `--by-author` 同用 → `diffwalk comment summary: --by-dir cannot be combined with --by-author`（退出 2）；`--depth` 沿用仅 `--by-dir`；`--sort updated` 在 `byDir || byAuthor` 时拒绝（保留原 by-dir 文案，by-author 用 `--sort updated only applies without --by-author`）。
  - 聚合：在 per-path 循环里同时按 `authorKey := nonEmpty(cm.RootAuthor(), "unknown")` 累加到 `map[string]*cliPathCounts`（以 `Path` 字段暂存作者名），循环后转成 `[]cliPathCounts` 走 `sortSummaryPaths`、`pageRows`、`cliAuthorCounts` 转换（与 by-dir 同构）。
  - JSON：by-author 时 `Paths` 置空数组、`Authors` 非 nil 指针、`ByAuthor: true`、`Dirs` 省略；JSONL 输出每个作者对象；文本为 `<author>  total N · open O · resolved R · outdated X`（头部 `scope:` 与 `total:` 行不变）。
  - 复用分页：`--limit`/`--offset` 在排序后作用于作者行；`--json` 回显 `limit`/`offset`。
- `cmd/diffwalk/completion.go`：summary 的 `subFlags` 与 zsh/fish 硬编码 summary 分支加 `--by-author`。
- usage（`commentUsage`）与 README（summary 段）同步。
- 测试：新增 `cmd/diffwalk/comment_summary_by_author_test.go`，fixture 含三个作者（ann 2 open、bob 1 open 1 resolved、claude 1 outdated）+ 一个空作者评论（归 unknown），覆盖默认文本/计数、`--json`（`byAuthor`/`authors`/`paths: []`/`dirs` 省略）、`--jsonl`、`--sort total`/`open`/`--reverse`、`--limit`/`--offset` 分页与 `limit`/`offset` 回显、过滤（`--status open`、`--author ann`）、`--by-dir` 冲突、`--sort updated` 冲突、`--depth` 冲突、非法 `--limit`，以及 completion 断言。
