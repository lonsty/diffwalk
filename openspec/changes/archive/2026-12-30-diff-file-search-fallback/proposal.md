# Proposal: diff 搜索无匹配时回退检索整个文件并切换到整文件视图

## Why

diff 页 `/` 搜索只在当前显示的行里找匹配。默认视图只显示改动 hunk（周围 3 行上下文），所以用户搜一个只存在于文件其他位置（未改动区域）的符号时，只会看到 `no match`，即便文件里确实有匹配。成熟工具（编辑器 find、IDE diff viewer）搜索的是整个文件；这里可以沿用已有的 `f` 整文件视图作为回退。

## What Changes

- `refreshSearch` 在当前查询非空、当前 diff 行没有任何命中且未处于整文件视图（`!diffFull`）时，异步读取 head 侧完整文件行（工作区文件直接读磁盘，命名 ref 用 `git show <rev>:<path>`），按同一大小写不敏感子串规则统计匹配行数。
- 全程内存缓存当前文件行的读取结果（key = head rev + path）：文件内容缓存期间只读一次进程，之后每次查询变化同步重算匹配行数；diff 重新加载、切换文件、关闭 diff 时失效缓存并丢弃在途结果（generation + key + scope 三重校验）。
- 页脚尾部：无 diff 命中且有整文件命中时显示 `/q  no match in diff · N lines in file  `；没有整文件命中时保持现有 `/q  no match  `。整文件命中只对当前查询生效，清空查询、改查询或离开 diff 页后不再显示。
- 搜索输入态：当整文件有命中时，把 `⏎ keep` 提示换成 `⏎ whole file`（`hintWithDesc` 覆盖 `search-keep` 描述，无命中时提示字节不变）。
- `Enter` 回退动作：搜索输入态下查询无 diff 命中且整文件有命中时，保持查询并切换到整文件视图（`diffFull = true`，清空偏移与光标、重载当前文件），加载完成后 `applyDiffLoaded` 重跑搜索并自动定位到首个匹配；状态栏提示 `no match in diff · showing whole file`。若整文件也无命中则仍按旧语义仅保留查询。
- 搜索状态清理统一走 `clearDiffSearch`，确保所有清空查询路径（打开/关闭 diff、重新加载、再次搜索、Esc、返回键）同时清空整文件命中与查询标记。
- 单一来源键位表更新 `diff-search` 描述提及回退；README 与 `diff-viewer` spec 同步。

## Assumptions

- 只检索 head 侧（新侧）完整文件：diff hunk 已包含所有增删行，未改动的旧侧行在 head 侧同样存在；删除文件的全部行都在 diff 内，不需要旧侧回退。
- 整文件行读取走异步命令，不在渲染或按键热路径里同步启动 git 进程。
