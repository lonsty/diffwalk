# Design

- 数据库：直接调用 `db.ListScopes()`（已按 `updated_at DESC` 排序，并带每个 scope 的评论计数与 `BaseCommit`/`UpdatedAt`）。`scopes` 无需发现仓库参数之外的 flags，只接受 `--json` 布尔标志，多余位置参数以退出码 2 报错。
- JSON 结构：`cliScope{Key string "json:\"key\"", Mode string "json:\"mode\"", Kind string "json:\"kind\"", Base string "json:\"base\"", Comments int "json:\"comments\"", UpdatedAt string "json:\"updatedAt\""}`，时间用与 `list`/`show` 一致的 `timeVal`（RFC3339 UTC）；空结果编码为 `[]` 而非 `null`。
- 文本行：`<key>  [<kind>]  <mode>  base <short>  <N> comment(s)  updated <RFC3339>`；kind/mode 为空时显示 `-`，base 短哈希取 `min(8,len)`（空为 `-`），更新时间零值显示 `-`。空结果输出 `no stored scopes`。
- 测试：CLI 集成测试覆盖空仓储（文本与 JSON）、有多个范围时按创建/更新顺序、JSON 字段、未知 flag/多余参数退出码 2、不修改数据库。

- 范围 `updatedAt`：`store` 在评论写事务（`AddReply`/`SetResolved`/`UpdateRoot`/`UpdateAnchor`/`DeleteComment`）内同步更新所属 `scopes.updated_at`，使 `scopes` 的“最近更新降序”真实反映评论活动；`ListScopes` 增加 `scope_key ASC` 作为同毫秒并列时的稳定次序。文本输出仅对 7 位以上十六进制基线提交显示短哈希，否则显示 `-`。
