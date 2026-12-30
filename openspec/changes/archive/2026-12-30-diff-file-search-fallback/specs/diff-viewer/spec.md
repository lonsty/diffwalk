# Spec Delta

## ADDED Requirements

### Requirement: diff 搜索无匹配时回退检索整个文件
diff 页搜索 SHALL 仅在以下全部成立时回退检索 head 侧完整文件（工作区读磁盘，命名 ref 用 `git show <rev>:<path>`）：当前查询非空、当前显示行无任何命中、未处于整文件视图（`!diffFull`）、diff 加载无错误、当前文件非二进制且 diff 实际渲染出 hunk 内容（`diffHasContent` 且存在 hunk 行）。匹配 MUST 与 diff 搜索一致（大小写不敏感子串、按匹配行数计数）。整文件行 MUST 以 head rev + 路径为 key 缓存于内存并在读取成功时预计算小写行，随后查询变化 MUST 基于缓存同步重算而不重复启动 git 进程；读取失败 MUST 不缓存空结果且后续刷新可重试；diff 重载、切换文件或关闭 diff MUST 失效缓存，过期异步结果（generation/key/scope 不匹配）MUST 被丢弃并允许重试。

#### Scenario: 未改动区域命中时回退整文件
- **WHEN** 文件未改动区域含 `marker` 而当前改动 hunk 不含，用户在 diff 页按 `/` 输入 `marker`
- **THEN** diff 命中为 0，整文件读取完成后页脚显示 `/marker  no match in diff · 1 line in file`，输入提示显示 `⏎ whole file`

#### Scenario: 缓存复用与失效
- **WHEN** 同一文件先搜索 `zzz` 再搜索 `marker`，按 `Esc` 清查询后重新输入，随后按 `r` 重新加载并再次搜索
- **THEN** 第二次查询与 Esc 后重输复用缓存行、不新增 `git show` 进程；重新加载后缓存失效并重新读取，旧 generation/key 的迟到结果被丢弃

#### Scenario: 无 hunk 的 diff 与整文件视图不回退
- **WHEN** 当前文件是二进制、纯重命名、`w` 下仅空白改动（无 hunk 内容）、diff 加载失败，或用户已处于整文件视图，搜索无命中查询
- **THEN** 不调度整文件读取，`fileHits` 为 0，页脚显示 `/q  no match`，不提供整文件回退

#### Scenario: 读取失败可重试与离开页面清理
- **WHEN** 整文件读取返回失败，或用户在无命中搜索后关闭 diff 再打开其他文件
- **THEN** 失败不会缓存空文件、后续刷新重新读取；关闭后整文件命中、缓存与在途结果清空，不显示在其他文件页脚

### Requirement: 搜索无 diff 命中时 Enter 切到整文件视图
搜索输入态下，查询无 diff 命中且整文件有命中时，页脚尾部 MUST 显示 `no match in diff · N lines in file` 且保留键提示显示 `⏎ whole file`；按 `Enter` MUST 保留查询、切换整文件视图并重载当前文件，加载完成后重跑搜索并定位到首个匹配，状态栏提示 `no match in diff · showing whole file`。若整文件读取仍在途，`Enter` MUST 退出输入态并记住回退意图，读取落地且有命中时自动执行切换。整文件也无命中时页脚 MUST 保持 `/q  no match  `，`Enter` MUST 仅保留查询而不切换视图。由回退进入的整文件视图 MUST 只对当前文件生效：打开其他文件或关闭 diff 时 MUST 恢复为 changed hunks 视图，手动按 `f` 切换后不再视为回退视图。清空查询或返回 MUST 清空整文件命中与查询标记但保留同一文件的缓存行。

#### Scenario: Enter 切到整文件并定位
- **WHEN** 搜索 `marker` 且 diff 零命中、整文件命中，用户按 `Enter`
- **THEN** 视图切为 whole file 并重载，加载完成后定位到 `marker` 行，状态栏显示 `no match in diff · showing whole file`；随后打开其他文件回到 changed hunks 视图

#### Scenario: 读取未完成时按 Enter
- **WHEN** 输入 `marker` 后整文件读取尚未返回用户即按 `Enter`
- **THEN** 输入态退出且不立即重载；读取返回命中后自动切到整文件视图并重载定位，返回无命中则不切换

#### Scenario: 整文件也无命中保持原行为
- **WHEN** 查询 `zzz` 在 diff 与整文件都没有命中，用户按 `Enter`
- **THEN** 页脚保持 `/zzz  no match`，视图仍为 changed hunks 且不触发重载，查询按旧语义保留
