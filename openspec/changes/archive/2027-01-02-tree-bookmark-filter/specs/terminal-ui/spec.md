# Spec Delta

## ADDED Requirements

### Requirement: 树页显示书签计数 token
树页文件行状态区 SHALL 在当前 scope 下该文件有书签时显示书签 token `b N`（N 为该书签数），位于评论计数之后、low-attention 之前、diff stat 之前；无书签的文件 MUST NOT 显示该 token；token 颜色使用主题 accent 色，宽度在窄终端下与其它 token 一起按现有裁剪规则从左侧丢弃。

#### Scenario: 有书签与无书签
- **WHEN** 当前 scope 的 bookmarks 中 `a.txt` 有 2 个书签、`b.txt` 无书签，树页渲染这两行
- **THEN** `a.txt` 行状态区出现 `b 2`，`b.txt` 行不出现 `b`

### Requirement: 树页审阅状态过滤支持 bookmarked
树页 `u`/`U` 审阅状态过滤 SHALL 增加 `bookmarked` 状态（至少有一个书签的文件），循环顺序 all → unreviewed → reviewed → commented → outdated → bookmarked → all（`U` 反向）；标题计数、目录计数与过滤后行数一致；无匹配时显示 `no bookmarked files` / `the tree shows only bookmarked files` / `u show all files`；在 diff 页用 `B` 切换书签或 reload 后，处于 `bookmarked` 过滤时树 MUST 重建并反映最新书签集合。

#### Scenario: 过滤只显示有书签文件
- **WHEN** 当前 scope 中只有 `a.txt` 有书签，树页按 `u` 切到 bookmarked 过滤
- **THEN** 树只剩 `a.txt` 行，footer 显示 `filter: bookmarked`

#### Scenario: 切换书签后过滤刷新
- **WHEN** bookmarked 过滤下在 diff 页对 `b.txt` 某行按 `B` 加书签并返回树页
- **THEN** `b.txt` 出现在树中；再次按 `B` 取消后树中不再显示 `b.txt`
