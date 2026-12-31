# Spec Delta

## ADDED Requirements

### Requirement: comment reply --stdin 批量 JSONL 回复

`diffwalk comment reply --stdin` SHALL 从标准输入读取 JSONL（每行 `{"id","message"}`，空行跳过；`id` 必填、`message` 非空；同一 id 可多行按序追加），校验全部行后以单个存储事务批量追加回复。成功时文本每行输出 `replied to <id> (message N, open|resolved)`，`--json` 输出 `cliComment` 数组（outdated 按当前 work tree 派生，无法派生时 `outdatedUnknown` 为 true）。单条 `comment reply <id> --message ...` 行为不变。

#### Scenario: 批量回复成功
- **WHEN** 标准输入为两条合法 JSONL 行（可含同一 id 重复），运行 `diffwalk comment reply --stdin --as Claude`
- **THEN** 每条评论追加回复（seq 递增），文本输出对应行，退出 0

#### Scenario: resolve 整批生效
- **WHEN** 运行 `diffwalk comment reply --stdin --resolve --as Claude`，标准输入含两条评论
- **THEN** 两条评论追加回复并全部标记 resolved，输出行状态为 resolved，退出 0

### Requirement: comment reply --stdin 校验与回滚

`--stdin` MUST 与位置 id、`--message` 互斥（退出 2），`--resolve`/`--reopen` 仍互斥且作用于整批，缺少 `--as` 或输入为空 MUST 退出 2，输入错误 MUST 带 `line N:` 前缀退出 2；任一 id 不存在或不属于本仓库时 MUST 整批回滚、不留下部分回复，以退出码 1 失败并指明行号。

#### Scenario: 互斥与输入错误
- **WHEN** `--stdin` 同时给位置 id 或 `--message`，或某行缺少 id/空 message、JSON 非法，或标准输入为空
- **THEN** 以退出码 2 失败，输入错误带 `line N:` 前缀

#### Scenario: 缺失 id 整批回滚
- **WHEN** 某行 id 在当前仓库不存在
- **THEN** 不写入任何回复，以退出码 1 失败并指明行号
