# Spec Delta

## ADDED Requirements

### Requirement: comment add 支持 --dry-run 预览

`comment add` 与 `comment add --stdin` SHALL 接受 `--dry-run`：执行与真实创建相同的全部校验（actor、目标行可解析、重复锚点与 anchor 冲突），以只读方式打开存储且不创建评论。文本对每条将创建的评论输出 `would add (<path> <loc>, open)`（批量按输入顺序）；`--json` 对单条输出 `id`/时间戳为空、`resolved` 为 false 的预览评论对象、对批量输出按输入顺序的预览对象数组。

#### Scenario: 单条 dry-run 不创建

- **WHEN** 用户运行 `diffwalk comment add --path a.txt --new 1 --as Claude --message hi --dry-run`
- **THEN** 退出码 0，输出 `would add (a.txt new 1, open)` 且存储中没有新评论

#### Scenario: 批量 dry-run 与冲突校验

- **WHEN** 用户运行 `comment add --stdin --dry-run` 提交合法行或含冲突的行
- **THEN** 合法时按输入顺序输出 `would add` 行且不写入；冲突时以退出码 1 失败且不创建任何评论

#### Scenario: JSON 形态

- **WHEN** 用户运行单条或批量 `--dry-run --json`
- **THEN** 分别输出预览评论对象或按输入顺序的对象数组，anchor 与目标行一致，`id` 为空
