# Design

## 状态

`searchState` 增加：

```go
fileSearchKey   string   // "rev\x00path"：缓存的 head 侧文件行对应的文件
fileSearchLines []string // 缓存的 head 侧完整文件行
fileSearchReady bool     // 该 key 的行已读取完成（可能为空文件）
fileSearchGen   int      // 整文件行读取的 generation，失效/重载时递增
fileHits        int      // 当前查询在整文件中匹配的行数
fileSearchQ     string   // fileHits 对应的已小写查询
```

## 读取与缓存

- `fileHeadKey() = m.head.Rev() + "\x00" + m.diffPath`。
- `startFileLinesFetch()`：缓存 key 置为新 key、清空旧行、`ready=false`、`gen++`，返回异步 `tea.Cmd` 执行 `repo.FileLines(rev, path)`，结果通过 `diffFileSearchMsg{key, gen, scope, lines}` 返回。
- `Update` 的 `diffFileSearchMsg` 分支：`gen == m.fileSearchGen`、`scope == m.rangeKey()` 且 `key == fileHeadKey()` 时安装 `fileSearchLines`、`ready=true`，再调用 `updateFileSearchHits()` 按当前查询重算 `fileHits`；不匹配的结果直接丢弃。
- `refreshSearch` 在算出 diff 命中后：查询为空或已有 diff 命中或整文件视图或非 diff 页/无 repo/无路径时，清空 `fileHits`/`fileSearchQ` 并返回 nil；否则若缓存 ready 且 key 匹配就同步调用 `updateFileSearchHits()`，若同 key 正在读取则不重复发进程，仅保留空命中，否则发起 `startFileLinesFetch()`。
- 匹配规则与 diff 搜索一致：`strings.Contains(strings.ToLower(line), q)`，q 已小写；统计匹配行数（与 `searchHits` 按行计数一致）。
- `applyDiffLoaded` 开头重置整文件缓存（key 清空、`gen++`、`ready=false`、`fileHits=0`、`fileSearchQ=""`），因为重新加载可能带来文件内容或路径变化；随后它调用 `refreshSearch` 按需重新读取。`openDiff`/`closeDiff`/`diffReload` 经 `clearDiffSearch` 一起清理。

## 回退动作

- `searchFallbackAvailable()`：`cur==pageDiff && !diffFull && searchQuery != "" && len(searchHits)==0 && fileHits>0 && fileSearchQ == strings.ToLower(searchQuery)`。
- `applyDiffSearchKey` 的 `enter` 分支：先退出输入态（保留查询与高亮），若 `searchFallbackAvailable()` 则 `diffFull=true`、`diffOff=0`、`diffCur=0`、`diffHOff=0`、`diffFile=fileAt(diffPath)`、`setNotice("no match in diff · showing whole file")` 并返回 `loadCmd(diffPath)`；加载完成后 `applyDiffLoaded → refreshSearch(true)` 自动定位到首个命中。
- `applyDiffLoaded` 改为返回 `tea.Cmd`（`refreshSearch` 的返回值），`diffLoadedMsg` 分支把该命令返回给 bubbletea。既有测试以语句方式调用 `applyDiffLoaded`/`refreshSearch` 仍可编译。

## 展示

- `diffPage.Tail`：当 `searchQuery != "" && len(searchHits)==0 && searchFallbackAvailable()` 输出 ` /<q>  no match in diff · <countNoun(fileHits,"line")> in file  `；否则保持原 ` /<q>  no match  `。
- `diffPage.Hint`：搜索输入态且 `searchFallbackAvailable()` 时使用 `hintWithDesc("search-keep", "whole file")`，其余提示不变；默认态字节不变（`TestPageHintsByteStable` 保护）。
- 键位表 `diff-search` 的 `Long` 补充回退说明，重新生成 README 键位块。

## 测试

`internal/ui/diff_search_fallback_test.go`：真实 git 仓库（head 侧文件含未改动区域匹配）覆盖：
1. 输入只存在于未改动区域的关键词：diff 零命中、异步读取后 `fileHits>0`、尾部显示 `no match in diff · 1 line in file`、输入提示含 `whole file`；`Enter` 切到整文件并重载后命中并跳转、提示出现。
2. 文件与 diff 都无命中：保持 `/q  no match`，`Enter` 不切换整文件、不重载。
3. 缓存与失效：同一文件第二次查询不重复执行 `git show`（用 `repo.OnCommand` 计数）；切换查询同步重算；`r` 重载后缓存失效重新读取；过期 `diffFileSearchMsg`（旧 gen/key/scope）被丢弃。
4. 整文件视图与关闭/切文件：整文件视图下不回退；关闭 diff 后状态清空，迟到结果不污染。
