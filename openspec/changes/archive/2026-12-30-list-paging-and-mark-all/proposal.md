# Proposal: 列表页翻页与一键全部已审阅

## Why

文件树、ref picker、仓库选择与 Claude 会话选择页目前只有逐行移动与 g/G，面对几十上百行时（大改动集、多仓库扫描、多会话）只能反复按 j/k；成熟 TUI（lazygit、fzf、less、vim、k9s）都支持 PgUp/PgDn 与 Ctrl+U/Ctrl+D 翻页。diff 页与帮助页已经支持半页滚动，列表页缺位造成跨页不一致。

审阅大改动集时，文件树只能逐个文件按 Space 标记已审阅；GitHub PR Files changed 等成熟审阅工具提供“全部标记为已查看”的一键切换。需要补一个整批切换，同时保持逐文件 Space、过滤与目录计数、指纹校验和持久化语义不变。

## What Changes

- `internal/ui`：列表页（tree、repo picker、Claude 会话选择、ref picker 两个列）新增半页移动：`PgDn`/`Ctrl+D` 向下、`PgUp`/`Ctrl+U` 向上，每次移动 `max(1, 可见列表行数/2)` 行并夹紧边界；ref picker 分支列翻页后按现有路径重载提交，提交列翻页接近末尾时沿用现有分页触发。
- `internal/ui`：文件树新增 `V` 键整批切换审阅标记：存在未审阅文件时把变更集内全部文件标记为已审阅，否则清空全部已审阅标记；只对实际变化的路径刷新指纹并持久化，目录计数同步更新，过滤视图随之重建，状态栏提示变更数量（`marked N files reviewed` / `cleared N reviewed marks`）。
- `internal/ui/keymap.go`：新增 `tree-review-all`、`tree-half-down/up`、`repo-half-down/up`、`claude-half-down/up`、`picker-half-down/up` 条目（帮助页、`--help`、README 自动生成，不占默认页脚宽度）。
- 文档与测试：README 树说明补充 `V`；`internal/ui` 新增翻页与整批标记测试，更新 keymap 分发表测试。

## Assumptions

- 用户不可达，自行决定键位：列表翻页复用 `PgDn`/`PgUp`/`Ctrl+D`/`Ctrl+U`（与 diff/帮助一致，均为半页），全部已审阅用未占用的 `V`；不写入存储之外的新状态。
- 默认页脚不新增提示，避免 100 列终端挤压现有键帽；入口在 `?` 帮助页、`--help` 与 README。
