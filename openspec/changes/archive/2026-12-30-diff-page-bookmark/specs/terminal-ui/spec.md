# Spec Delta

## ADDED Requirements

### Requirement: diff 页书签 B 与 ' 跳转
diff 页 SHALL 支持 `B` 切换当前可注释行的书签（按 path + 锚点内存记录，不持久化），
切换后状态栏显示 `bookmarked <path>:<line>` / `unbookmarked <path>:<line>`，不可注释行
显示 `nothing to bookmark on this line`；书签行在 diff 渲染中 MUST 带可见书签标记。
`'` MUST 按 path 升序、行号升序循环跳到下一个书签（必要时切换到目标文件并把光标
定位到该书签行），无书签时 MUST 显示 `no bookmarks` notice 且不移动。

#### Scenario: 切换并跳转
- **WHEN** 在 a.txt 第 2 行按 `B`，然后按 `'`
- **THEN** notice 显示已标记，按 `'` 后光标仍在该书签行

#### Scenario: 无书签
- **WHEN** 没有任何书签时按 `'`
- **THEN** notice 为 `no bookmarks`，光标不变
