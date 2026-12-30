# Design

- `cmdSummary` 改为 `parseFlagsMulti(args, []string{"scope", "base", "head", "compare"}, []string{"json"}, []string{"status", "path", "author"})`：
  - 校验与 `cmdList` 相同顺序：`--status` 空值 → `--status needs a value`；`--path` 空值 → `--path needs a value`；`validateAuthorFilters` → `--author needs a value`；`cliStatusTypes` 非法 → 退出码 2；多余位置参数 → 退出码 2。
  - `resolveCommentScope("summary", pf)` 后：`len(statusFilter) > 0 && !known` → 同 list 的错误文案退出码 1。
  - 过滤：`filtered := filterCommentsByPath(filterCommentsByAuthor(comments, pf.multi["author"]), pf.multi["path"])`；循环时若 `len(filterSet) > 0` 且 `!filterSet[commentStatusType(cm.Resolved, known && outdated[path][id])]` 跳过。其余计数逻辑不变。
  - `commentUsage` 的 summary 行加 `[--status open|resolved|outdated]... [--path PATH]... [--author NAME]...`。
- README 补 dry-run（位置在 resolve/reopen bullet 内）与 summary 过滤说明、summary 行。
- 测试 `TestCommentCLISummaryFilters`：
  - 两路径/两作者/open+resolved 下：`summary --author Claude`、`--path dir`、`--status open`、组合 AND 的文本与 JSON `counts`/`paths` 与 `list --count`/`list --json` 一致；
  - `--status=`/`--path=`/`--author=` 退出码 2；`--status bogus` 退出码 2；`--scope=... --status open` 退出码 1（outdated 未知）；
  - 无过滤输出与旧格式一致（现有 TestCommentCLISummary 仍通过）。
- 文档校对：README dry-run 文案核对 `cmdResolve` 实现（`would be resolved`/`would be reopened` 语法；`--dry-run` 与 `--json` 字段）。

## Review 修正

- 新增 `statusKnownError(sub, pf)`：显式 `--scope` 时提示去掉 `--scope`（或改用 `--base`/`--head` 推导），并用于 list/export/summary，避免建议无效（`--scope` 下加 `--base`/`--head` 无效）。
- `commentUsage` 说明把 summary 纳入 `--status`/`--path`/`--author` 过滤描述；`cmdSummary` 文档注释同步。
- README 的 `--dry-run` 表述改为“不改变评论/范围/标记行”，并注明首次打开共享数据库可能创建并注册。
- delta spec 改为 `## MODIFIED Requirements` 直接修订既有 summary 需求（归档后不会出现旧签名与过滤版本并存）。
- 测试：`checkMatchesList` 逐路径比较 summary 与 `list --json` 的 open/resolved/outdated 拆分和总计；新增 outdated 场景、逗号/重复 `--status` 与组合过滤断言。
