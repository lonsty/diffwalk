# Spec Delta

## ADDED Requirements

### Requirement: comment move 支持 --dry-run 预览

`comment move <id>` 与 `comment move --stdin` SHALL 接受 `--dry-run`：完成与真实移动相同的全部校验（actor、comment 存在且属于当前 scope、目标行可解析、重复锚点与 anchor 冲突）但不修改数据库（存储以只读方式打开）。文本输出每个将移动的评论为 `would move <id> (<path> <anchor>)`（批量按输入顺序）；`--json` 对单条输出原评论对象、对批量输出按输入顺序的评论对象数组（anchor 保持旧值，outdated/outdatedUnknown 与 `show --json` 一致）。

#### Scenario: 单条 dry-run 不写入

- **WHEN** 用户运行 `diffwalk comment move <id> --path a.txt --new 2 --as Claude --dry-run`
- **THEN** 输出 `would move <id> (a.txt new 2)` 且数据库中该评论 anchor 不变

#### Scenario: 批量 dry-run 与冲突校验

- **WHEN** 用户运行 `comment move --stdin --dry-run` 提交含未知 id 或目标锚点冲突的行
- **THEN** 以退出码 1 失败且不修改任何评论；全部有效时输出按输入顺序的 `would move` 行

#### Scenario: JSON 形态

- **WHEN** 用户运行单条或批量 `--dry-run --json`
- **THEN** 分别输出原评论对象或按输入顺序的评论对象数组，anchor 为移动前值，outdated 与 `show --json` 一致
