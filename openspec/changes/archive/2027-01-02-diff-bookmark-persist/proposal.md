# Proposal: diff 页书签持久化到 SQLite

## 背景

`B` 与 `'` 的 diff 页书签（按 `path + old/new 锚点` 记录）目前只存在进程内存里，
退出 TUI 后丢失。审阅大改动时用户经常重开 diffwalk 继续看，书签应像 review marks
与评论一样保存在全局 SQLite（`$DIFFWALK_HOME/diffwalk.db`）并按当前范围（scope）隔离。

## 目标

- 新增 `bookmarks` 表（`repo_key, scope_key, path, anchor_key` 复合主键，外键引用
  `scopes(repo_key, scope_key)` ON DELETE CASCADE）；`DeleteScopes` 显式清理 bookmarks，
  与 marks/comments 一致。
- `store.DB` 新增 `LoadBookmarks(scope) map[string]map[string]bool` 与
  `SetBookmark(scope, mode, kind, baseCommit, path, anchorKey string, on bool) error`；
  读路径只读（`OpenReadOnly` 不建表），写路径 `Open` 时建表并保证 scope 存在。
- `ReviewStore` 暴露 `LoadBookmarks` / `SetBookmark`；模型在 reload 时加载当前 scope
  的书签，`B` 切换时同步写入存储（存储不可用时退回内存，不报错）；scope 切换/刷新后
  书签跟当前范围走。`'` 跳转逻辑不变。
- 文档与键位：`diff-bookmark` 的 Long 改为持久书签说明、README 同步（去掉 “in memory only”），
  更新 `review-state` spec delta；新增存储与 UI 持久化测试。

## 非目标

- 不做书签的 CLI 子命令；不做跨范围共享；不做旧状态迁移。
