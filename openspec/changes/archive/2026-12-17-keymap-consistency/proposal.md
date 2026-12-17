# Proposal

## Why

页面框架稳定后，键位仍有几处与成熟 TUI（vim/less、lazygit）习惯不一致：diff 页的 `n`/`N` 同时承担搜索跳转与文件切换，未搜索时会意外切文件；`d` 直接删除评论、`i` 直接写入用户全局配置，破坏性/写文件操作没有二次确认。此外帮助、`--help` 与 README 对这些键位的描述仍沿用旧行为。

## What Changes

- **`n`/`N` 仅用于搜索匹配跳转**：diff 页有活动搜索（有查询且有匹配）时 `n`/`N` 跳到下/上一个匹配；没有搜索时 `n`/`N` 不再回退为切文件（no-op）。文件切换只由 `J`/`K` 负责（保留现有按键与行为）。
- **删除评论需确认**：diff 页光标在带评论的行上按 `d` 进入确认态，状态栏显示确认提示（如 `delete comment? d confirm · any other key cancel`），再次按 `d` 才删除并提示 `comment deleted`；按其他任意键取消并提示 `delete cancelled`。
- **生成忽略配置需确认**：tree 页按 `i` 进入确认态，状态栏显示确认提示（如 `write default ignore config? i confirm · any other key cancel`），再次按 `i` 才生成并保持现有成功/已存在/失败提示；其他任意键取消并提示 `ignore generation cancelled`。
- **确认态统一**：两者复用同一个轻量确认状态（挂在 model 上，随 `?` 帮助、页面切换、编辑态等清理），不新增弹窗、不改变框架高度。
- **帮助/文档同步**：`?` 帮助、`--help` 文案与 README 的键位表更新：`n N` 描述为 next/previous match（仅搜索）；`J K` 为 next/previous file；`d`、`i` 标注需按两次确认。
- 不改 `y`/`Y`、不新增菜单/命令面板；不改变 diff 正文、header/footer 布局。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `diff-viewer`: 搜索导航键 `n`/`N` 仅在存在搜索匹配时跳转，不再在无搜索时切换文件；相邻文件切换仍由 `J`/`K` 承担。
- `review-comments`: 删除当前行评论 `d` 需二次确认，确认前按其他键取消。
- `ignore-config`: 生成默认忽略配置文件 `i` 需二次确认，确认前按其他键取消（不覆盖已有配置的语义不变）。
- `terminal-ui`: 帮助、`--help` 与页脚键位提示随新键位语义更新（`d`/`i` 确认提示）。

## Impact

- `internal/ui/model.go`：新增确认态字段与统一确认/取消分发（按键入口先处理确认态；页面切换、打开帮助、进入编辑器时清理）。
- `internal/ui/diff.go`：`n`/`N` 去掉无搜索时的文件切换回退；`d` 改为二次确认后删除；`updateDiff` 接收确认态结果。
- `internal/ui/tree.go`：`i` 改为二次确认后生成；empty-tree 提示文案同步。
- `internal/ui/pagespec.go`：tree/diff 页 `Hint` 在确认态下显示确认提示；diff 主提示仍含 `m comment  y export  Y send  ? help`。
- `internal/ui/help.go`、`cmd/diffwalk/main.go`、`README.md`：键位表与 `--help` 文案更新。
- 测试：`ui_test.go`（搜索导航/无搜索 n 不切文件）、`editor_test.go`（`d` 二次确认删除与取消）、`ignore_ui_test.go`（`i` 二次确认生成与取消）、新增确认态在页面切换/帮助/其他按键时清理的测试；`pagespec_test.go` 补确认态 footer 断言。
- OpenSpec delta：`diff-viewer`、`review-comments`、`ignore-config`、`terminal-ui`。
