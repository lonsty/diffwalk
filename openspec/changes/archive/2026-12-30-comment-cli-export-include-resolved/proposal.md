# Proposal: comment export 增加 --include-resolved 与 resolved 跳过提示

## Why

`diffwalk comment export` 只导出 open（未 resolved 且未 outdated）评论，resolved 线程在文本里始终被跳过；agent 想导出整个范围的完整讨论（含已 resolve 的线程）作为上下文，或者需要看 resolved 线程里被确认的修复说明时，只能改用 `list --json` 再自己拼 Markdown。成熟评审工具（GitHub/GitLab 的评论导出、`gh pr view --comments` 等）通常提供“包含已解决线程”的开关，而默认仍只导出待处理项。另一方面，`export --status resolved` 现在只输出范围头、正文为空，容易被误认为过滤失败——加一行 stderr 说明指向 `--json` / `--include-resolved`。

## What Changes

- `internal/comment`：新增 `FormatOptions{IncludeResolved bool}` 与 `FormatWithOptions(repoName, scope, base, head, mode, comments, opts)`；`Format(...)` 等价于 `FormatWithOptions(..., FormatOptions{})`（输出逐字节不变）。`IncludeResolved` 为真时正文包含 resolved 线程（仍按原有 path/行/时间/id 排序与渲染格式），文件头 `comments: N` 计数包含它们。
- `cmd/diffwalk/comment.go` `export` 新增 `--include-resolved` 布尔标志：
  - 选择：`exportSelection` 增加 `includeResolved` 参数；未给 `--status` 时默认集合变为非 outdated 的全部评论（open + resolved）；给了 `--status` 时按原分类过滤（resolved 已在选中集合中）。
  - 渲染：`--include-resolved` 时用 `FormatWithOptions(..., IncludeResolved: true)`，否则保持原 `Format`。
  - `--json`：`comments`/`ids`/`count` 为同一选中集合，`text` 为对应 Markdown；`--out` 写入同样内容。
- 跳过提示：未加 `--include-resolved` 且用户只筛选 resolved（`--status resolved`）、选中非空而 Markdown 无正文段时，在标准错误打印 `diffwalk comment export: resolved threads are skipped by the Markdown export (use --json or --include-resolved to see them)`；退出码与 stdout/文件不变；`--json` 同样打印；其它情形不打印。
- 更新 `commentUsage`、README `Comment CLI` 的 export bullet 与示例。
- 不改变 TUI `y` 导出（继续跳过 resolved）。

## Assumptions

- `--include-resolved` 只对 `export` 有效（`list` 已能通过 `--status` 看到 resolved 条目）；outdated 仍按默认规则跳过（只有 `--status outdated` 选中）。
- JSON 中的 `comments` 对默认导出的 `--include-resolved` 同时包含 open 与 resolved（与 `text` 一致），保持 `count`/`ids` 与 `comments` 对齐的不变量。
