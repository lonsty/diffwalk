# Design

- `cmdShow`：
  - 解析后 `ids := splitIDArgs(pf.pos)`；`if len(ids) == 0` → `need at least one comment id` 退出码 2。
  - `openRepoDB` → defer Close。
  - 先解析评估范围 `spec`（同现在：`--scope` 或 `deriveScope`）；注意现在顺序是先 `GetComment` 再 deriveScope；保持错误优先级：先校验所有 ID 存在（逐个 `db.GetComment` + `db.CommentScope`），缺失立刻 `failLookup` 并退出 1（与现单 ID 一致：未知 ID 先报错而不是先报范围推导错误）。然后 resolve spec（错误退出 1）。
  - 对每个 ID 计算 `outdated`/`outdatedUnknown`：仅当 `spec.key == commentScope` 时 `outdatedMap(spec, LoadComments(spec.key))`（可按 spec.key 缓存一次 — 多 ID 同一范围时避免重复加载）。注意现有实现只加载 `spec.key` 的评论，全部 ID 同一 `commentScope`（每个评论一个 scope）；可为每个不同 `commentScope == spec.key` 共用一次加载。
  - JSON：
    - len(ids)==1 → encode 单个 `toCLIComment(...)`（现状）。
    - len(ids)>1 → encode `[]cliComment` 切片（每项按 ids 顺序）。
  - 文本：对每个 id 生成块（复用现有打印代码，抽成 `printShowComment(c, cm, scopeOut, status)`? 直接在循环内写）。块间 `fmt.Fprintln(c.stdout)`（空行）；单 ID 无空行，与现状字节一致。
- 帮助文本：`show <id>...`；README show 行与 bullet 补充多 ID 与 JSON 数组。
- 测试（`comment_test.go` 追加 `TestCommentCLIShowMultipleIDs`）：
  - 两条评论（不同 path/作者），`show id1` 文本 == 旧单 ID 输出（已由现有测试覆盖）；`show id1 id2` 输出包含两块的 `id:` 行且顺序为 id1 后 id2、块间有空行；`show id1,id2` 同结果；重复 ID 去重；
  - `show id1 id2 --json` → `[]cliComment` 数组 len 2，顺序一致，字段与单 ID 一致；
  - `show id1 missing` → 退出码 1、stderr 点名 missing、stdout 无部分输出；
  - 无位置参数 → 退出码 2 并提示 need at least one comment id（现存测试 `show` 无参数可能检查 `need exactly one`？检查现有测试并更新）；
  - 跨范围：id2 属于另一范围（用 store 在 3dot scope 创建）时 `show id1 id2` 中 id2 的 scope 输出其自身 scope，`outdatedUnknown=true`（JSON）。

## Review 修正

- 增加 `store.DB.LoadCommentsChecked(scope) (map, error)`（`LoadComments` 保持容错契约委托它）；`cmdShow` 用 checked 版本，快照加载失败、`outdated` 未知或评论不在快照中时返回 `outdatedUnknown=true`，不再把缺失条目当作 `outdated:false`。
- `[]cliComment` 仅在 `--json` 分支构建，文本模式不重复复制全部消息。
- 测试：单/多 ID JSON 断言退出码；README 放松 `outdatedUnknown` 描述（另一范围、显式 `--scope` 或快照缺失）。
- 跨范围测试沿用（id2 在另一范围 `outdatedUnknown=true`）。
