# Spec Delta

## ADDED Requirements

### Requirement: doctor 报告 store 表完整性与书签规模
`diffwalk doctor` SHALL 在 `store` 检查中报告必需表的完整性（旧库缺 `bookmarks`/`marks` 等表时为 `warn` 并在 detail 列出缺失表 `missing: <comma list>`，全部存在时 `ok` 且带 `tables: N/N`），并在 `store` 之后新增 `bookmarks` 检查项：在仓库内且库存在且含 `bookmarks` 表时输出 `<rows> bookmarks in <scopes> scope(s)`（单复数按数量，如 `3 bookmarks in 1 scope`；0 行输出 `no bookmarks`），库不存在输出 `not created yet`，仓库外输出 `no repository`；旧库缺 `bookmarks` 表时 `bookmarks` 为 `warn` 并说明 `missing bookmarks table`；doctor MUST 只读、不创建数据库或表。

#### Scenario: 缺书签表的旧库被 warn
- **WHEN** `$DIFFWALK_HOME/diffwalk.db` 是没有 `bookmarks` 表的旧 schema，运行 `diffwalk doctor --json`
- **THEN** `store` 检查 status 为 `warn`、detail 含 `missing: bookmarks`，`bookmarks` 检查为 `warn` 且 detail 含 `missing bookmarks table`

#### Scenario: 有书签的仓库报告规模
- **WHEN** 当前仓库两个 scope 共有 3 个书签，运行 `diffwalk doctor --json`
- **THEN** `bookmarks` 检查 status 为 `ok`，detail 含 `3 bookmarks in 2 scopes`；只有 1 个 scope 时为 `1 scope`
