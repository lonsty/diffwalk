# Spec Delta

## ADDED Requirements

### Requirement: comment edit --stdin 批量 JSONL 编辑消息

`diffwalk comment edit --stdin` SHALL 从标准输入读取 JSONL（每行 `{"id","seq","message"}`，空行跳过；每行只能含一个 JSON 值，尾部多余内容按非法 JSON 拒绝；`id` 必填、`message` 非空、`seq` 省略时为 1、给出时为正整数），校验全部行后以单个存储事务批量替换消息正文，保留评论作者、来源、时间戳与 seq。成功时文本每行输出 `edited <id> (message N, open|resolved)`，`--json` 输出 `cliComment` 数组（outdated 按当前 work tree 派生，无法派生时 `outdatedUnknown` 为 true）。单条 `comment edit <id> [--seq N] --message ...` 行为不变。

#### Scenario: 批量编辑成功
- **WHEN** 标准输入含两行合法 JSONL（一行省略 seq 编辑 root，一行带 seq 编辑回复），运行 `diffwalk comment edit --stdin --as Claude`
- **THEN** 两条消息正文被替换，文本输出对应行，退出 0

#### Scenario: 批内重复与输入错误
- **WHEN** 两行针对同一 `(id, seq)`，或某行缺少 id/空 message/非法 JSON/seq 非正，或 `--stdin` 同时给位置 id、`--message`、`--seq`，或标准输入为空
- **THEN** 以退出码 2 失败，输入/重复错误带 `line N:` 前缀

#### Scenario: 缺失 id 或消息整批回滚
- **WHEN** 某行 id 不存在或该评论没有对应 seq 的消息
- **THEN** 不修改任何消息，以退出码 1 失败并指明行号
