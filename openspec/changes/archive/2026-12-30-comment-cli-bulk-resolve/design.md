# Design

- `store.SetResolvedMany(ids []string, resolved bool, actor Actor) ([]comment.Comment, error)`：`d.inTx`，对每个 id `UPDATE comments SET resolved=?, resolved_by=?, resolved_source=?, resolved_at=?... WHERE repo_key=? AND id=?`；`RowsAffected()==0` 返回 `ErrCommentNotFound`（事务回滚，前序更新全部撤销）。成功后 `touchScopeTx` 每个 id 并返回 `GetComment` 列表。单条 `SetResolved` 保留现状（或委托 Many 单元素，但需保证错误与返回一致）。
- `cmdResolve` 解析：位置参数可多个，每个参数按逗号拆分（去空白，去重保持首次顺序）；若 `pf.bools["all"]` 与任何 id 同时出现则退出码 2；若既无 id 又无 `--all` 退出码 2。`--all` 分支：`resolveCommentScope(sub, pf)`（需要范围推导；`--scope` 显式范围时 outdated 未知 → 退出码 1，与 `--status` 一致），`comments := filterCommentsByPath`?（不需要 --path），筛选目标：resolve → `open`（!Resolved && !outdated）；reopen → `resolved`（Resolved && !outdated）。空 → 文本 `no open comments`/`no resolved comments`，JSON `{"action":..., "scope":..., "ids":[], "count":0}`。非空调用 `SetResolvedMany`。
- 输出：文本模式多 id 时逐行 `<id> resolved by <name>`（与现有单条一致，脚本友好），最后不额外汇总（保持简单，每条 id 一行）；JSON：`cliBulkResult{Action, Scope, IDs, Count}`（`--json` 是新增 flag 到 resolve/reopen）。
- `--all` 的 `--json` 需要 `parseFlags` 改为 `parseFlagsMulti`? 只需 `json` bool 与范围 flags：`parseFlagsMulti(args, []string{"scope","base","head","compare"}, []string{"json","all"}, nil)`。
- 测试：store 层 `TestSetResolvedManyAtomic`（两个有效 + 一个缺失 → 全回滚）；CLI `TestCommentCLIResolveManyAndAll`：多 id、逗号拆分、缺失回滚、`--all` 文本与 JSON、互斥、空范围、`--scope` 未知 outdated 失败。

- 评审修正：显式 ID 模式拒绝 `--scope`/`--base`/`--head`/`--compare`（退出码 2）；`SetResolvedMany` 在事务内读回评论（新增 `querier`/`messagesQ`/`getCommentTx`，避免 MaxOpenConns=1 死锁与提交后并发删除导致假失败），缺失 ID 返回 `*MissingCommentError`（实现 `Unwrap() error` 兼容 `ErrCommentNotFound`）并点名该 ID；`--all` 的未知 outdated 提示区分 `--scope`；显式 ID `--json` 在所有 ID 同范围时输出该 scope。
