# Design

## Scope 排序

- `cmdScopes` 的 flag 扫描扩展为 `parseFlags(args, []string{"as", "sort"}, []string{"json", "empty", "prune", "dry-run", "reverse"})`。
- 新增 `cliScopeSortKeys = []string{"updated", "comments", "key"}`，复用 `cliSortKey` 校验（错误文案 `unknown --sort "x" (use updated, comments, key)`）。
- 新增 `sortScopes(scopes []store.ScopeInfo, key string, reverse bool)`：
  - `updated`（默认）：`UpdatedAt` 降序、同时间 `Key` 升序（与 `ListScopes` SQL 顺序一致）；
  - `comments`：`Comments` 降序、并列 `Key` 升序；
  - `key`：`Key` 升序。
  - 最后若 `reverse` 则原地翻转整个切片（并列也反转）。
- 在 `--empty` 过滤之后、JSON/文本输出之前调用 `sortScopes`，两种输出天然同序。
- `--prune` 与 `--sort`/`--reverse` 组合：退出码 2，`--sort`/`--reverse` 只用于列出（与 `--as`/`--dry-run` 仅用于 `--prune` 对称）。`--sort=` 空值由 `parseFlags` 统一报 `flag --sort needs a value`。

## Picker 分页测试 flake

- `makeCommitRepo` 提交主题改为 `commit-c<N>`（含非十六进制字符 `m`/`-`，不可能出现在短哈希、作者或时间列中），测试断言同步更新。
- `TestPickerPagesByVisibleHeightAndWheel` 等待目标行出现时匹配 `commit-c<N>`，消除哈希子串误命中导致的提前 break。
