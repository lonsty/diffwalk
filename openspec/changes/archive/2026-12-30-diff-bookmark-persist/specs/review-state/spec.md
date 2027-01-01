# Spec Delta

## ADDED Requirements

### Requirement: diff 页书签持久化到范围存储
diff 页的 `B` 书签 SHALL 持久化到全局 SQLite 的 `bookmarks` 表，按仓库与当前范围 scope 隔离（`repo_key`、`scope_key`、`path`、`anchor_key` 主键），切换书签时写入或删除对应行；加载/刷新范围时 MUST 读取当前 scope 的全部书签恢复书签集合与 `'` 跳转；`DeleteScopes`（`comment scopes --prune`）MUST 一并删除该 scope 的书签。存储不可用时 TUI 书签 MUST 仍以内存方式工作且不报错；读路径（`OpenReadOnly`）MUST NOT 创建表或写数据库。

#### Scenario: 重新加载恢复书签
- **WHEN** 用户在 diff 页对 `a.txt` 第 2 行按 `B` 加书签，随后重载或重建模型并再次打开该文件
- **THEN** 该行仍显示书签标记，`'` 能跳转到该书签

#### Scenario: 取消书签删除持久行
- **WHEN** 用户对已加书签的行再次按 `B`
- **THEN** 存储中对应的 `bookmarks` 行被删除，重载后书签不再出现

#### Scenario: scope 隔离与清理
- **WHEN** 用户在范围 A 加书签后切换到范围 B，或运行 `comment scopes --prune` 删除范围 A
- **THEN** 范围 B 看不到范围 A 的书签；范围 A 被删除后其书签行一并清除
