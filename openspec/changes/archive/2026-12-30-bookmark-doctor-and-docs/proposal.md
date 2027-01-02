# Proposal

## Why

第 295–299 轮把书签做成了完整的持久化功能（TUI `B`/`'`、`diffwalk bookmark` 全套子命令、树页 token/过滤、`comment review`/`scopes`/`stats` 集成），但收尾还缺：
1. `diffwalk doctor` 只检查 store 文件是否损坏，不知道 `bookmarks`/`marks` 表是否存在（旧库缺表时各命令读路径会静默返回空），也不报告当前仓库的 scope 书签规模，无法诊断书签功能是否可用。
2. `docs`（README）尚缺书签功能总览入口与 CLI 端到端示例，`## Mark CLI` 之后有 `## Bookmark CLI` 但前面缺少快速上手；TUI diff 页书签键位与树页 token 的说明没有在 diff 页面板提示（footer hint）中体现书签计数状态。
3. 收尾轮：把 doctor 的书签诊断、TUI footer 书签计数提示、README/使用文档与 spec 同步补齐，并确保所有门禁与归档一致。

## What Changes

- `cmd/diffwalk/doctor.go`：
  - `checkStore` 在数据库存在时额外报告表状态：`store  ok  <path>; tables: 10/10`（或缺失表名 `missing: bookmarks` 为 `warn`），不新建表。
  - 新增 `bookmarks` 检查项（在 `store` 之后、`claude` 之前）：在仓库内且库存在时报告 `ok  N bookmarks in M scopes`（按 repo_key 汇总所有 scope 的 bookmarks 行数与有书签的 scope 数）；库不存在/不在仓库内 `ok  none`（不建库、只读打开）。
- `internal/ui`：diff 页（或树页）footer 在书签数 > 0 且非过滤状态时显示 `bookmark: N` 提示？——保持克制：diff 页 footer 的提示组对当前文件有书签时追加 `N bookmarks` 描述在 `B` 键提示后（`B bookmark (N)`），并在 `pageSpec` 的 diff Hint 中按当前文件书签数变化；keymap `diff-bookmark`/ `diff-bookmark-next` 的长描述提到计数。
- `README`：`## Doctor` 段与 `## Bookmark CLI` 段补充 doctor 书签诊断与 quick start 示例；`### Keys` 表更新（如提示变化）。
- spec delta：`cli-diagnostics`（doctor store tables 与 bookmarks 检查项）与 `terminal-ui`（diff footer 书签计数提示）。
- 测试：`doctor` 表缺失 warn 与 bookmarks 计数测试；UI footer 书签计数提示测试。

## 影响

纯增量诊断与提示；无新依赖。
