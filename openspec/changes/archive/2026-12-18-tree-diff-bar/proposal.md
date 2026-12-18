# Proposal

## Why

文件树行尾目前只有数字统计（`+57 -11`），要比较多个文件的改动量只能逐个读数字；`git diff --stat`、delta 等工具用 `++++----` 一类的字符条直观表达每个文件的增删比例。同时当前评论图标 `nf-fa-comments`（U+F086）语义偏“多人群聊”，用户要求从 `fa-comment_dots`(U+F27B)、`md-comment_processing_outline`(U+F0185)、`md-comment_text`(U+F0188)、`md-comment_text_outline`(U+F0189) 中选更常用的一个。

## What Changes

- **文件改动量条**：文件行最右端新增按比例绘制的增删条（`+`/`-` 字符，如 `++++----`），展示该文件相对当前变更集最大改动量的比例；新增/删除的语义颜色沿用 `Added`/`Deleted`。条形占据行最右端的固定列宽列槽（左对齐、宽行 16 列上限、窄行按终端宽度约五分之一收缩），不参与 ` · ` 平铺 token 列表；状态区右对齐到条形列左侧。
- **对齐与显示优先级**：变动量条 + 状态区（`✓`、评论计数、`low`、差异统计）在行尾形成稳定的右侧列；空间不足时按“保留尾部、优先当前页/当前行”的原则裁剪：先截断文件名，再丢弃状态区左侧次要 token，变动量条在极窄时整体隐藏，保证不溢出、行宽稳定。
- **性能取舍**：每次按键只重绘变化的行（沿用现有行宽稳定 + `lineBuilder` 增量宽度）；改动量条依赖整份变更集最大值，在加载变更列表时一次计算并缓存，MUST NOT 每帧重算遍历；滚动/移动光标不改变各文件条宽（不随视口变化），保证行复用与不彻底重绘。
- **评论图标**：`iconComment` 改为 `nf-md-comment_text_outline`（U+F0189，Material 风格的评论气泡+文字线，是评论/注解语义最通用的选择）；`DIFFWALK_ICONS=0` 时仍回退 `◆`。
- **文档与测试**：README 描述改动量条与图标；新增/更新测试覆盖条形比例、对齐、窄宽度裁剪与鼠标行映射不变。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 文件树行增加按比例绘制的改动量条并与右侧状态区对齐成列；极窄时按既定优先级裁剪而不溢出；加载变更集时一次计算最大值缓存；评论图标改为 `md-comment_text_outline`（关闭图标时仍回退 `◆`）。

## Impact

- `internal/ui/render.go` / `internal/ui/tree.go`：新增改动量条渲染（固定宽度、按全局最大改动量比例分配 `+`/`-`）、右侧列对齐；`renderRow` 文件分支组合条形与状态区。
- `internal/ui/model.go` / `reload`：加载变更列表后计算并缓存最大改动量（新增/删除/修改的增删行数上限），供渲染直接读取。
- `internal/ui/style.go`：`iconComment` 改为 `nf-md-comment_text_outline`（U+F0189）。
- `internal/ui/chrome_test.go`、`hover_test.go`、`viewport_test.go` 等：更新行宽/对齐/裁剪断言，新增条形比例、极窄裁剪、行复用相关测试。
- `README.md`：树示例、状态区说明与评论图标说明更新。
- OpenSpec delta：`terminal-ui`。
