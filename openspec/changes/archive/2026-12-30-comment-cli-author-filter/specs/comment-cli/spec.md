# Spec Delta

## ADDED Requirements

### Requirement: comment list 与 export 支持 --author 作者过滤

`diffwalk comment list` 与 `diffwalk comment export` SHALL 接受可重复的 `--author NAME`（每次一个完整作者名，不按逗号拆分，支持含逗号的用户名），仅保留根消息作者（`RootAuthor()`，大小写不敏感）匹配任意 NAME 的评论；`--author=` 或只含空白/逗号的值 MUST 以退出码 2 失败并说明需要值；`--author` MUST 可与 `--status`/`--path` 组合并同时满足；因 `--author` 过滤得到空结果时 `list` 输出 `no comments` 且 MUST NOT 输出 `stored scopes` 提示，`export` 只输出 `comments: 0` 范围头；`--json` 的集合与文本过滤结果一致；命令 MUST NOT 修改数据库。

#### Scenario: 按作者过滤与大小写
- **WHEN** 范围中 ann 与 Claude 各有一条评论，用户运行 `diffwalk comment list --author claude`
- **THEN** 只列出 Claude 的评论，退出码 0；`--author ann --author Claude` 列出两条，而 `--author ann,Claude` 视为一个未匹配的名字

#### Scenario: 与状态和路径组合
- **WHEN** 用户运行 `diffwalk comment list --author Claude --status open --path dir` 或 `diffwalk comment export --author Claude`
- **THEN** 只保留同时满足作者、状态与路径的评论；`export --json` 的 `comments`/`ids`/`count` 与该过滤集合一致

#### Scenario: 空值、无匹配与提示抑制
- **WHEN** 用户运行 `diffwalk comment list --author=`、`diffwalk comment list --author " , "` 或 `diffwalk comment list --author missing`
- **THEN** 前两者退出码 2 并提示需要值；后者输出 `no comments`，不出现 `stored scopes` 提示，退出码 0

### Requirement: comment resolve/reopen --all 支持 --author 过滤

`diffwalk comment resolve`/`reopen` SHALL 接受与 `list`/`export` 相同的可重复 `--author NAME` 过滤（每次一个完整作者名，根消息作者、大小写不敏感）；`--author` MUST 仅与 `--all` 一起使用，显式 ID 模式下 MUST 以退出码 2 拒绝并提示仅适用于 `--all`；`--author=` 空值 MUST 退出码 2；`--all` 只处理作者匹配且非 outdated 的目标状态评论（resolve 的 open、reopen 的 resolved）；无匹配时输出 `no open comments`/`no resolved comments` 且不修改数据库；`--json` 的 `ids`/`count` MUST 与过滤后的结果一致。

#### Scenario: 只批量处理指定作者的评论
- **WHEN** 范围内 ann 与 Claude 各有 open 评论，用户运行 `diffwalk comment resolve --all --author Claude --as Claude`
- **THEN** 只有 Claude 的评论变为 resolved，ann 的保持 open，退出码 0

#### Scenario: 显式 ID 与空值错误
- **WHEN** 用户运行 `diffwalk comment resolve id1 --author Claude --as Claude` 或 `diffwalk comment resolve --all --author= --as Claude`
- **THEN** 前者退出码 2 并提示 `--author` 仅与 `--all` 一起使用；后者退出码 2 并提示需要值
