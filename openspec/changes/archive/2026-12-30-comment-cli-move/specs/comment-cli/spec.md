# Spec Delta

## ADDED Requirements

### Requirement: comment move 子命令重新锚定评论

`diffwalk comment move <id> --path PATH (--new N | --old N) --as NAME [--json] [--base REF] [--head REF] [--compare MODE]` SHALL 把既有评论线程重新挂载到当前范围 diff 的目标行，保留评论 id、全部消息与 resolved 状态。范围 MUST 由工作树推导（显式 `--scope` 以退出码 1 拒绝），`--path` MUST 在变更集内，行号 MUST 出现在该文件 raw unified diff 中（与 `add` 相同的锚点与匹配规则），`Quote` 与 `Blob` MUST 取自目标行。

#### Scenario: 重新锚定保留线程与状态
- **WHEN** 评论已在 a.txt new:2 且有一条回复并已 resolved，用户运行 `diffwalk comment move <id> --path a.txt --new 1 --as Claude`
- **THEN** 退出码 0，标准输出 `moved <id> (a.txt new 1)`，`comment show <id> --json` 返回 new=1、old=1、quote 为目标行原文、非空 blob、resolved 仍为 true，消息与 id 未变

#### Scenario: 目标锚点冲突
- **WHEN** 目标锚点已有另一条评论，用户运行 move
- **THEN** 命令以退出码 1 失败，标准错误点名既有评论 id，原评论锚点与数据库不变

### Requirement: comment move 的输出与错误处理

`comment move` 文本输出 MUST 为 `moved <id> (<path> new N)`（old 侧为 `old M`），`--json` MUST 输出与 `show --json` 相同的单个评论对象。缺失 id MUST 以退出码 1 失败；显式 `--scope`、路径不在变更集或行号不在 diff 中 MUST 以退出码 1 失败；缺 `--path`/`--new`/`--old`、同时给出 `--new`/`--old`、非正整数行号、空值、未知标志或多余位置参数 MUST 以退出码 2 失败；所有失败 MUST NOT 修改数据库。

#### Scenario: 参数错误
- **WHEN** 用户缺少 `--new`/`--old`、同时给出两者、给非正整数行号、缺 `--as`、传 `--scope` 或目标行不在 diff 中
- **THEN** 参数错误以退出码 2 失败，范围/目标错误以退出码 1 失败，评论的锚点、消息与状态均未改变

#### Scenario: JSON 与删除行锚点
- **WHEN** 用户对删除行运行 `--old M --json` 成功 move
- **THEN** JSON 可解析为与 `show --json` 同构的评论对象，new=0、old=M，quote 为该删除行原文
