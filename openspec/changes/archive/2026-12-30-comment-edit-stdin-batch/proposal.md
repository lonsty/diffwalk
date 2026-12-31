# Proposal: comment edit --stdin 批量 JSONL 编辑消息

## Why

`comment add/ move/ reply` 均已支持 `--stdin` JSONL 批量输入并用单事务保证原子性，但 `comment edit` 仍需逐条调用。脚本/代理在同一批评论上修正措辞（例如把模板化的 root 消息替换为各自内容）时需要一条命令完成；半途失败会留下部分已编辑的线程。本轮为 `comment edit` 增加 `--stdin`，沿用统一的行级校验、逐行行号错误与单事务回滚。

## What Changes

- `diffwalk comment edit --stdin --as NAME [--json]`：
  - 从标准输入读取 JSONL，每行 `{"id": "c-...", "seq": N, "message": "..."}`（空行跳过；每行只接受一个 JSON 值并拒绝尾部多余内容）；`id` 必填、`message` 去空白后非空、`seq` 省略时默认为 1（root 消息）、给出时必须为正整数；批内重复的 `(id, seq)` 拒绝并指明冲突行号；
  - `--stdin` 与位置 id、`--message`、`--seq` 互斥（退出 2）；缺少 `--as` 或输入为空退出 2；输入错误带 `line N:` 前缀退出 2；
  - 全部行先校验，再以单个事务写入 store 新增的 `EditMessages`；任一 id 不存在或消息 seq 不存在时整批回滚并以退出码 1 失败，错误指明行号；不留下部分编辑；
  - 文本每行输出 `edited <id> (message N, open|resolved)`，`--json` 输出 `cliComment` 数组（outdated 按当前 work tree 派生，同 reply --stdin）；
  - 不改变单条 `comment edit <id> [--seq N] --message ...` 的既有行为。
- `internal/store/store.go` 新增 `MessageEdit` 与 `EditMessages(edits)`（单事务按行更新，保留作者/来源/时间戳与 seq，刷新评论 `updated_at` 与 scope 活跃时间，`MissingCommentError` / `MessageNotFoundError` 回滚）。
- completion（`edit` 加 `--stdin`）、`commentUsage`、README、spec delta（`comment-cli`）更新；新增 `comment_edit_batch_test.go` 与 store 单测。

## Assumptions

- 与单条 `edit` 一致，编辑不改变作者、来源、创建时间与 seq，只替换 body。
- `--stdin` 不再接受命令行 `--seq`（每行携带自己的 seq，省略即 1）。
