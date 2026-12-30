# Proposal: comment resolve/reopen --all 支持 --path 过滤

## Why

`list` 与 `export` 已支持 `--path` 文件/目录过滤，但批量 `resolve --all`/`reopen --all` 只能作用于整个范围；agent 修复单个文件后想只解决该文件下已修的评论线程，只能逐个传 ID。为批量操作复用同一套 `--path` 过滤规则，与成熟 CLI 的路径范围语义一致。

## What Changes

- `diffwalk comment resolve/reopen` 接受与 `list`/`export` 相同的可重复/逗号分隔 `--path PATH`；显式 ID 模式下 `--path` 必须被拒绝（与 `--scope` 等一致，退出码 2），`--all` 模式只处理路径匹配（`filterCommentsByPath`、归一化规则一致）的 open/resolved 非 outdated 评论。
- `--path=` 等空值退出码 2；`--path` 与 `--all` 无匹配时仍输出 `no open comments`/`no resolved comments` 且不修改数据库。
- 更新 `commentUsage`、README Comment CLI 说明、`comment-cli` 规范，并补测试（目录/文件/逗号/归一化/无匹配/与显式 ID 互斥/JSON count）。

## Assumptions

- 行为与 `list`/`export --path` 完全一致：精确路径或目录前缀，大小写敏感、root-relative。
