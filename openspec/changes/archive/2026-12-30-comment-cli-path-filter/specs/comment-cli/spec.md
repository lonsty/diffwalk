# Spec Delta

## ADDED Requirements

### Requirement: comment list 与 export 支持 --path 路径过滤

`diffwalk comment list` 与 `diffwalk comment export` SHALL 接受可重复或逗号分隔的 `--path PATH`，仅保留路径等于 PATH 或位于 PATH 目录前缀下的评论（如 `dir`、`dir/`、`dir//`、`./dir` 均匹配 `dir/b.txt`，不匹配 `dirty.txt`；仅 `/` 或空白等清空后为空的过滤值不匹配任何评论）；`--path` 与 `--status` MUST 可组合（同时满足）；`--path=` 空值 MUST 以退出码 2 失败；无匹配时 `list` 输出 `no comments`（MUST NOT 输出 stored scopes 提示）、`export` 只输出范围头（`comments: 0`）；命令 MUST NOT 修改数据库。

#### Scenario: 按文件与目录过滤
- **WHEN** 范围中 `a.txt` 与 `dir/b.txt` 各有评论，用户运行 `diffwalk comment list --path a.txt` 与 `--path dir`
- **THEN** 前者只列出 `a.txt` 评论，后者只列出 `dir/b.txt` 评论，退出码 0；`--path a.txt,dir` 列出两者

#### Scenario: 无匹配不提示范围
- **WHEN** 用户运行 `diffwalk comment list --path missing.go`
- **THEN** 输出 `no comments` 且不出现 `stored scopes` 提示，退出码 0；`export --path missing.go` 只含 `comments: 0` 范围头

#### Scenario: 空值与组合过滤
- **WHEN** 用户运行 `diffwalk comment list --path=` 或 `diffwalk comment list --path dir --status open`
- **THEN** 前者退出码 2 并提示需要值；后者只列出 `dir` 下 open 评论
