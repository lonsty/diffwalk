# Spec Delta

## ADDED Requirements

### Requirement: stats 汇总包含书签分布
`diffwalk stats` SHALL 在当前 scope 有书签时把书签分布纳入输出：`--json` 对象新增 `bookmarks: {total, files}`（files 为有书签的变更文件数），`--by-dir`/`--by-status`/`--by-file` 的每个 JSON 行与 `--jsonl` 行新增 `bookmarks` 计数；text 输出在 bookmarks.total>0 时追加 `bookmarks: N (M files)` 汇总行与表格 `bookmarks` 列；`--sort bookmarks` 按书签数降序排序（ties 按现有规则），无分组时拒绝 exit 2；stats MUST 只读打开数据库且不创建数据库，无书签或数据库不存在时各计数为 0 且旧文本输出逐字节不变。

#### Scenario: 按文件与分组统计书签
- **WHEN** 当前 scope 在 `a.txt` 有 2 个书签、`b.txt` 有 1 个书签，运行 `diffwalk stats --by-file --json` 与 `diffwalk stats --by-dir --json`
- **THEN** 汇总 `bookmarks` 为 `{total:3, files:2}`，fileRows 中 a.txt `bookmarks: 2`、b.txt `bookmarks: 1`，dirs 行 `bookmarks` 为分组内合计

#### Scenario: 无书签保持旧输出
- **WHEN** DIFFWALK_HOME 指向空目录，运行 `diffwalk stats` 与 `diffwalk stats --by-file`
- **THEN** 文本输出与旧版本一致（无 bookmarks 行/列），`--json` 的 bookmarks 各项为 0，且未创建数据库
