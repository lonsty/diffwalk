# Design: delete --seq / --stdin --dry-run 预览

## 决策

- 预览校验复用存储读取而非复制 SQL：逐行 `db.GetComment`，整线程行（Seq==0）直接通过；消息行要求 seq 在 `cm.Messages` 中，否则按 `store.MessageNotFoundError` 同文案（Count/MaxSeq 由当前消息集合算出）报错。
- 预览按输入顺序模拟整批效果：同一线程先被整线程删除后，后续行按「评论不存在」失败（与真实 `DeleteMessages` 在同一事务内删除后查不到一致）；同线程多行 seq 删除累计已删集合，剩余消息数 `count` 为模拟后的 `len(messages)`，与真实输出 `deleted <id> message N (M messages)` 的 M 一致。批量行输出中的 `count` 均为该线程删除后剩余消息数。
- 文本预览：
  - 单条 `--seq`：`<id> message <N> would be deleted by <actor> (<count> messages)`
  - 批量整线程：`<id> would be deleted by <actor>`（与 `delete --all --dry-run` 一致）
  - 批量消息行：`<id> message <N> would be deleted by <actor> (<count> messages)`
- 错误与退出码和真实路径一致：单条 `--seq` 缺失评论退出 1、消息不存在退出 2；批量缺失评论或消息退出 1，带 `line N:` 前缀与 `nothing deleted` 文案（替换 `batch rolled back, nothing deleted`）。
- `--json` 用 `encodeCLIComment` / `encodeCLICommentsScoped`，与真实模式一致。
