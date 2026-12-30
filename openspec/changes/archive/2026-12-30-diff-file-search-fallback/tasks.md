# Tasks

## 1. 实现

- [x] 1.1 `internal/ui/model.go`：`searchState` 增加整文件搜索缓存字段；新增 `diffFileSearchMsg`；`Update` 处理 `diffFileSearchMsg` 与 `diffLoadedMsg` 返回 `applyDiffLoaded` 的命令。
- [x] 1.2 `internal/ui/diff.go`：`fileHeadKey`/`refreshFileSearch`/`updateFileSearchHits`/`fileSearchFallbackEligible`/`searchFallbackAvailable`/`performSearchFallback`/`resetDiffSearch`/`clearDiffSearch`/`resetFileSearchCache`；`refreshSearch` 返回 `tea.Cmd` 并接入整文件读取与小写行缓存；`applyDiffLoaded` 返回命令且不因纯重渲染清缓存；`diffStartSearch`/`diffReload`/`openDiff`/`closeDiff` 走对应清理并复位回退整文件视图。
- [x] 1.3 `internal/ui/textinput.go`：`setPageLineInput` 返回 `refreshSearch` 的命令；`applyDiffSearchKey` 的 `enter` 在回退可用时切整文件并重载、读取在途时记住回退意图，Esc 走 `resetDiffSearch`（保留同一文件缓存）。
- [x] 1.4 `internal/ui/back.go`：diff 返回路径清查询时同步清整文件状态。
- [x] 1.5 `internal/ui/pagespec.go`：尾部与输入提示按整文件命中显示；`internal/ui/keymap.go` 更新 `diff-search` 描述并重新生成 README 键位块。

## 2. 测试与文档

- [x] 2.1 `internal/ui/diff_search_fallback_test.go` 覆盖回退命中、无命中保持、Enter 切换整文件、缓存与 `git show` 次数、重载失效、过期消息丢弃、整文件视图与关闭清理。
- [x] 2.2 README diff 搜索说明补充整文件回退；同步 `openspec/specs/diff-viewer/spec.md`。
- [x] 2.3 CI 等价检查 + `openspec validate diff-file-search-fallback --strict` + `/code-review medium` 修正。

## Workflow follow-up

- worktree → `/code-review` medium → 修正 → spec 同步/归档 → squash push → 清理。
