# Spec Delta

## ADDED Requirements

### Requirement: comment resolve/reopen --all 支持 --path 过滤

`diffwalk comment resolve`/`reopen` SHALL 接受与 `list`/`export` 相同的可重复或逗号分隔 `--path PATH` 过滤（精确路径或目录前缀，归一化 `./`、重复与尾部 `/`）；`--path` MUST 仅与 `--all` 一起使用，显式 ID 模式下 MUST 以退出码 2 拒绝；`--all` 只处理路径匹配且非 outdated 的目标状态评论（resolve 的 open、reopen 的 resolved）；空值 `--path=` MUST 退出码 2；无匹配时 MUST 输出 `no open comments`/`no resolved comments` 且不修改数据库；`--json` 的 `ids`/`count` MUST 与过滤后的结果一致。

#### Scenario: 目录过滤批量解决
- **WHEN** 范围中 `a.txt` 与 `dir/b.txt` 各有 open 评论，用户运行 `diffwalk comment resolve --all --path dir --as Claude`
- **THEN** 只有 `dir/b.txt` 的评论变为 resolved，退出码 0

#### Scenario: 无匹配与空值
- **WHEN** 用户运行 `diffwalk comment resolve --all --path missing.go --as Claude` 或 `--path=`
- **THEN** 前者输出 `no open comments` 并不改数据库；后者退出码 2

#### Scenario: 显式 ID 拒绝 --path
- **WHEN** 用户运行 `diffwalk comment resolve id1 --path dir --as Claude`
- **THEN** 命令以退出码 2 失败并提示 --path 仅与 --all 一起使用
