# Proposal: diff 页 bm 书签（B 键切换当前行书签、marks 列表跳转）

## 背景

长 diff 评审时需要临时记住多处行号，再回到树/其他文件后继续看；目前只有
搜索高亮与 `:` 行号跳转，没有跨文件的"稍后再看"标记。成熟编辑器（Vim marks、
VS Code bookmarks）提供轻量书签 + 跳转列表。

## 目标

- diff 页新增 `B` 键：切换当前行书签（anchorKey old/new 存于内存 map，
  显示书签标记）；同一文件内多次切换；在 diff 行/树行上显示 `⚑` 前缀
  （或 `*` 无图标时）；文件切换保留书签。
- 新增 `'` 键循环跳到下一个书签（跨文件：跳到该文件对应行，必要时打开
  该文件的 diff）；无书签时 notice `no bookmarks`。
- 书签只存内存（不持久化，避免误写文件）；与现有 `C` 复制、注释锚点不冲突；
  keymap/help/README 更新，dispatch 测试补 b/'。
- 新增 `internal/ui/diff_bookmark_test.go` 覆盖切换/渲染标记/跨文件跳转/
  无书签 notice。

## 非目标

- 不持久化书签、不新增 CLI 命令。
