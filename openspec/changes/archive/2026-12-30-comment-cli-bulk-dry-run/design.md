# Design

- `cliBulkResult` 增加 `DryRun bool \`json:"dryRun,omitempty"\``；`writeBulkJSON(action, scope string, ids []string)` 保持，新增 `writeBulkJSONMode(action, scope string, ids []string, dryRun bool)`（原函数委托 `dryRun=false`），dry-run 时设置 `DryRun: true`（`omitempty` 保证正常 JSON 逐字节不变）。
- `cmdResolve`：`parseFlagsMulti(..., []string{"all", "json", "dry-run"}, ...)`；`dryRun := pf.bools["dry-run"]`。
  - 显式 ID：dry-run 时用 `db.GetComment(id)` 逐个读取（缺失走 `failLookup`，文案 `comment "<id>" not found in this repository`，与批量 MissingCommentError 文案一致——注意 MissingCommentError 文案也是 `comment "<id>" not found in this repository`；用 `failLookup` 即可），得到 `cms` 后统一走输出分支。
  - 文本输出：正常 `<id> resolved by <actor>`；dry-run `<id> would be resolved by <actor>`（resolved → action="resolved"→"would be resolved"；reopened→"would be reopened"）。
- `cmdResolveAll`：计算 `ids` 后，若 `len(ids)>0 && !dryRun` 才调 `SetResolvedMany`；dry-run 的 `cms` 由 ids 构造成 `[]string` 输出（JSON 的 ids = ids，action/scope 相同）；文本 `<id> would be resolved by <actor>`。无匹配分支 JSON 也带 `dryRun: true`（dry-run）。
- 帮助文本：resolve/reopen 行加 `[--dry-run]`；说明加一句 `--dry-run previews the batch (and prints would-be changes) without modifying the database`。
- README：命令行块加 `[--dry-run]`；resolve/reopen bullet 补充。
- 测试（`comment_test.go` 追加 `TestCommentCLIBulkDryRun`）：
  - 范围 2 open + 1 resolved（不同作者）：`resolve --all --dry-run` 输出 `would be resolved`、列出 open ID、数据库评论与 scopes 不变（`list --json --status open` 仍 2 条；范围排序/updatedAt 不变可用再次 `scopes` 对比或直接 `list`）；`--json` 含 `dryRun:true, action:"resolved", count:2, ids:[...]`。
  - 随后正常 `resolve --all` 不含 `dryRun` 字段（raw map 检查），`would` 不出现。
  - `reopen --all --dry-run --author Claude` 只列 Claude 的 resolved；空匹配 `resolve --all --dry-run`（全部已 resolved 后）输出 `no open comments`，JSON 含 `dryRun:true, ids:[], count:0`。
  - 显式 ID：`resolve id1 id2 --dry-run --as Claude` 两行 `would be resolved`、数据库仍 open；缺失 ID `id1 missing` 退出码 1 且 stderr 含 `not found`，id1 仍未变更；`--dry-run` 与 `--resolve` 无关（reply 不支持）。
  - dry-run 不更新范围 `updatedAt`：在另一范围更新后运行 dry-run，scopes 顺序不变。

## Review 修正

- 删除未被调用的 `writeBulkJSON` 包装，统一调用 `writeBulkJSONMode`。
- dry-run 显式 ID 缺失直接用 `failLookup`，去掉无意义的 `errors.As` 重赋值。
- 测试：空选择 JSON 使用新的 map 变量并检查错误；updatedAt 断言改为比较 `scopes --json` 前后完整快照（不依赖 sleep）。
