# Proposal: 新增 diffwalk stats 变更集统计子命令

## Why

`diffwalk --debug-diff` 只打印文件列表与计数，`comment summary` 只算评论，`mark list` 只算审阅状态；脚本/CI/PR 描述常常需要一眼看到本次变更的"体量"：总文件数、增删行数、低关注文件占比、按目录的分布。成熟工具（`git diff --shortstat`、`diffstat`、`git diff --stat`、GitHub PR 的 files changed 摘要）都提供这一视图，而 diffwalk 已有 low-attention 规则与统一的变更列表推导。新增只读子命令 `diffwalk stats`，与 mark/comment 共用相同的范围推导与 ignore 规则。

## What Changes

- 新子命令 `diffwalk stats [--json] [--by-dir] [--base REF] [--head REF] [--compare MODE]`：
  - 从工作树推导范围（与 mark/comment 相同的 compare 模式、base 自动检测与忽略规则）；只读，不打开数据库。
  - 文本摘要（固定顺序、对齐）：
    ```
    files     : 3 (1 low-attention)
    added     : +12
    deleted   : -5
    attention : 2 files · +11 -5      # 非低关注
    low       : 1 file  · +1 -0
    ```
  - `--by-dir` 追加目录分解表（按目录首层聚合，`.` 表示仓库根；行按路径升序）：
    ```
    dir    files  added  deleted  low
    .      2      +11    -5       0
    pkg    1      +1     -0       1
    ```
  - `--json` 输出 `{base,head,compare,files:{total,lowAttention},added,deleted,attention:{files,added,deleted},lowAttention:{files,added,deleted},dirs:[{dir,files,added,deleted,lowAttention}]}`（`dirs` 仅在 `--by-dir` 时出现，否则省略）；无变更文件时文本输出 `no files` 退出 0，JSON 计数全 0、`dirs: []`。
  - `--scope`、未知标志、位置参数退出码 2；帮助 `-h`/`--help` 退出 0。
- `cmd/diffwalk/main.go` 分派 `stats`；usageHead 加一行；completion 表加 `stats`；README 新增 `## Stats` 小节。
- 测试 `cmd/diffwalk/stats_test.go`：文本/JSON、`--by-dir` 聚合、空变更、低关注分类、二进制文件（行数 0 但计入文件）、参数错误、只读不建库。

## Assumptions

- 二进制/未跟踪文件计入 `files` 与目录 `files`，其 added/deleted 为 0（与 FileEntry 一致）。
- 目录按**首层目录**聚合（`a/b/c.txt` 归入 `a`），根文件归入 `.`；不做递归分组（保持简单、可预测）。
- 统计基于 `repo.ListChangedOpts` 带忽略规则的结果（与 TUI/mark 相同，低关注文件已在 FileEntry.LowAttention 中标记）。
