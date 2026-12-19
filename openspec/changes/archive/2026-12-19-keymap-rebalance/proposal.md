# Proposal

## Why

键位表现在存在冲突与反直觉之处：diff 页 header 渲染了 `s`/`t` 键帽却没有绑定；outdated 模式的跳过键 `s`/`S`/`Tab` 与全局 `s`/`t`（选择 source/target）及 `Tab`（折叠/切列）语义冲突；tree 的 `u` 在 vim 用户直觉中是 undo；tree 的 `i` 与 diff 的 `i`（评论）同键异义。同时 tree 页脚的 `s t` 提示缺少说明文字。

## What Changes

- diff 页支持 `s`/`t` 打开 source/target ref picker（确认或取消都回到 tree，与 `c` 切换比较模式返回 tree 一致）。
- outdated 模式的跳过/上一条改为 `}`/`{`（与 diff 页评论导航 `}`/`{` 同义），删除 `s`/`S`/`Tab`/`Shift+Tab` 绑定与文案。
- tree 页未审阅跳转由 `u` 改为 `n`/`N`（下/上一个未审阅文件，循环），删除 `u` 绑定。
- tree 页生成默认忽略配置由 `i` 改为 `I`（二次确认不变），`i` 全应用只表示“编辑/评论”。
- repo picker 补齐 `Shift+↑` 折叠全部 / `Shift+↓` 展开全部（与 tree 一致）。
- 修复 `tree-source-target` 页脚提示缺少说明文字（补 `Short`），并为所有页脚 hint 条目增加“必须有描述”的单源测试守卫。
- 不保留旧键位别名；同步 `keymap.go`、帮助、`--help`、README 与相关规格。

## Capabilities

### New Capabilities

### Modified Capabilities

- `terminal-ui`: 文件树页面（`i`→`I`、`u`→`n`/`N`）、diff 页键位（新增 `s`/`t` 打开 ref picker）、outdated 模式键位（跳过改为 `}`/`{`）、ref picker/仓库选择页键位与页脚提示。
- `ignore-config`: 按需生成默认配置文件快捷键 `i`→`I`（确认键与提示文案同步）。
- `review-comments`: outdated 模式跳过/上一条键 `s`/`Tab`、`S`/`Shift+Tab` 改为 `}`/`{`。

## Impact

- 代码：`internal/ui/tree.go`、`internal/ui/diff.go`、`internal/ui/comment_outdated.go`、`internal/ui/repo_picker.go`、`internal/ui/picker.go`、`internal/ui/keymap.go`、`internal/ui/model.go`。
- 测试：`internal/ui/keymap_test.go`、`internal/ui/outdated_test.go`、`internal/ui/comment_counts_test.go`、`internal/ui/reattach_mouse_test.go`、`internal/ui/ignore_ui_test.go`、`internal/ui/tree_filter_test.go`、`internal/ui/repo_picker_test.go`、`internal/ui/keymap_single_source_test.go` 等。
- 文档：`README.md`（`UPDATE_README=1` 重新生成）。
