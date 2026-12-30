# Proposal: 评论编辑器撤销/重做（Ctrl+Z / Ctrl+Shift+Z）

## Why

评论编辑器是多行自研文本框，支持 kill/yank（Ctrl+U/Ctrl+K/Ctrl+W/Ctrl+Y）但没有撤销：误按 Ctrl+U 或大段删除只能重打；成熟编辑器（浏览器文本域、VS Code、vim）都提供撤销，用户默认 Ctrl+Z 可用。当前 Ctrl+Z 在编辑器内未绑定。

## What Changes

- `internal/ui/comment_editor.go`：编辑器维护撤销/重做栈（快照：`lines` 深拷贝 + `curLine` + `curCol`）：
  - 每次修改操作（键入/粘贴、换行、Backspace/Delete、词/行删除、yank）前压入撤销栈；连续键入合并为一步（移动光标、换行、删除、撤销/重做后结束分组），栈上限 200 条（超出丢最旧）；新修改清空重做栈。
  - `Ctrl+Z` 撤销：当前状态压入重做栈并恢复最近快照；`Ctrl+Shift+Z`（经键解码合成）重做；空栈 no-op；撤销/重做后 `dirty()` 仍基于 `orig` 正确判断未保存修改的 Esc 确认。
  - `handleKey` 增加 `tea.KeyCtrlZ`（`Alt` 标记 Shift 合成，与 Shift+Enter 同模式）：`Alt` 为真重做，否则撤销。任何光标垂直/水平移动、新换行、删除与保存取消都会结束键入分组。
- `internal/ui/keys.go`：CSI-u/modifyOtherKeys 解码中 `ctrl+shift+z`（code 122、mods 含 ctrl+shift）映射为合成重做键 `KeyCtrlZ{Alt:true}`；旧终端 Ctrl+Shift+Z 与 Ctrl+Z 同为 0x1a 时只触发撤销（与 Shift+Enter 同样受终端能力限制）。
- 键位单一来源：keymap 新增 `editor-undo`（`ctrl+z`，`Ctrl+Z`）与 `editor-redo`（`ctrl+shift+z`，`Ctrl+Shift+Z`，Long 说明旧终端限制），帮助页/`--help`/README 键位块经生成同步。
- 文档：README 评论编辑器段补充撤销/重做与分组行为。
- 测试：`internal/ui/editor_test.go` 增加撤销/重做覆盖（键入合并、换行/删除/词删/行杀/yank 各自撤销、重做、新编辑清空 redo、栈上限、光标恢复、空栈 no-op、`dirty`/orig 交互、Esc 确认与撤销）、`keys_test.go` 增补 ctrl+shift+z 合成解码测试、keymap 文档一致性。

## Assumptions

- 用户不可达，自行决定 `Ctrl+Z` 撤销、合成 `Ctrl+Shift+Z` 重做（复用 Shift+Enter 的 Alt 合成约定）、键入合并分组与 200 步上限；不引入新依赖，不改 store/CLI；不改变既有编辑键行为。
