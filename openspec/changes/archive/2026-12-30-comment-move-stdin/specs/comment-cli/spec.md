# Spec Delta

## ADDED Requirements

### Requirement: comment move --stdin 批量 JSONL 移动锚点

`diffwalk comment move --stdin` SHALL 从标准输入读取 JSONL（每行 `{"id","path","new"|"old"}`，空行跳过），先解析校验全部行再以单个存储事务批量移动，任一校验、scope、冲突或写入失败时 MUST 不留下部分移动并以退出码 1 或 2 失败；`--stdin` MUST 与位置 id、`--path/--new/--old/--scope` 互斥（退出 2），写入事务失败（并发删除等）MUST 整批回滚并在错误中指明输入行号，无有效行 MUST 退出 2，错误 MUST 带 `line N:` 前缀。成功时文本每行输出 `moved <id> (<path> <loc>)`，`--json` 输出 `cliComment` 数组。

#### Scenario: 批量移动成功
- **WHEN** 标准输入为两条合法 JSONL 行，运行 `diffwalk comment move --stdin --as ann`
- **THEN** 两条评论锚点均被更新，文本输出两行 moved，退出 0

#### Scenario: 行级与冲突错误整批拒绝
- **WHEN** 某行重/缺字段、id 重复、目标锚点批内重复、评论不属于当前 scope 或与其它评论锚点冲突
- **THEN** 整批不写入并以退出码 1 或 2 失败并指明行号

#### Scenario: 互斥参数与空输入
- **WHEN** `--stdin` 同时给位置 id 或 `--path/--new/--old/--scope`，或标准输入为空
- **THEN** 以退出码 2 失败
