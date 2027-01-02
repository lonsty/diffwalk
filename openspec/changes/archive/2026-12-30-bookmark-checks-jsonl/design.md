# Design

## 决策

- `cmd/diffwalk/bookmark.go` 内扩展：
  - `bookmarkStatus` 常量 `ok`/`stale-file`/`stale-line`；`evaluateBookmark(spec, path, oldLine, newLine) (status, reason string)` 复用
    `ListChanged` + `FileDiff` + `parseUnifiedDiffAnchors`（与 `validateBookmarkAnchor` 共用一次变更集遍历 + 按路径缓存 FileDiff/anchors，bulk 场景避免 N 次 git 调用）：
    先查变更集（`ListChanged` 一次），路径缺失 → `stale-file`（reason `path is not in the change set`）；
    再查该文件 diff 的 anchor（按路径缓存 `parseUnifiedDiffAnchors(FileDiff(...))`），新侧 `a.new` / 旧侧 `a.old` 缺失 → `stale-line`（reason `line new:5 is not in this file's diff`）。
    check 期间 git 错误 → 该条目 status=`error`、reason=错误文本（不中止其余条目；全失败仍退出 1 由 checks 统一判定：仅 git 执行失败退出 1，stale 属于正常结果退出 0）。
  - `cmdChecks(args)`：只读打开；`--scope KEY` 显式作用域（与 `--base/`--head/`--compare` 互斥 exit 2，与 list 一致）；`--path` 可重复（复用 `extractMarkPaths`/`validateMarkGlob`/`matchMarkGlob`）；`--sort path|line` 与 `--reverse` 可选（默认 path）；输出 `bookmarkCheckEntryJSON{Embed bookmarkEntryJSON + Status, Reason}`；JSON `{scope,base,head,compare,stale,bookmarks,...}`（status!=`ok` 的数量为 stale；显式 scope 时 `stored:true` 且跳过锚点校验：每个条目 status=`stored`、reason 空，因为无法派生 diff）；
    文本行 `<status>  <path>:<line>  <label>`，无书签 `no bookmarks`；JSONL 每行 entry。
  - `cmdPrune(args)`：先只读打开并计算 checks（派生 scope 必填；`--scope` 拒绝 exit 2）；`staleEntries` 为空或 `--dry-run`：直接输出（不建库）；
    否则 `store.Open` 后调用 `DeleteBookmark(scope, path, anchorKey) (bool, error)` 逐条删除（store 新方法：单行 DELETE，返回是否删除行；不 touch scope 当 0 行）或在一个 `DeleteBookmarksByKeys(scope, rows []BookmarkRow) ([]BookmarkRow, error)` 事务中删除并返回真实删除行。选后者：
    `DeleteBookmarksByKeys(scope string, rows []BookmarkRow) ([]BookmarkRow, error)` 事务内逐条 DELETE ... 返回被删行（实际 rows >0 才 touch updated_at），空 rows 返回空。prune 报告真实删除集（与 round 295 DeleteBookmarks 一致语义）。
    输出与 clear 一致风格：文本 `<path>:<line>  new N|old M  pruned` / `would be pruned`，无 stale `no stale bookmarks`；JSON `{action:"pruned",scope,paths,count,dryRun?}`（复用 bookmarkClearResult 字段形状，新建 `bookmarkPruneResult{Action,Scope,Paths,Count,Stale int,DryRun?}`）。
  - `--stdin` 批量 add/remove：`bookmarkSetInput` JSONL row 解析（`path` 可带 `:LINE` 后缀；`new`/`old` 正整数互斥；`anchorKey` 可与 new/old 互斥或省略；`path`+`anchorKey` 组合）；解析失败收集错误 `{"line":N,"error":...}` 并整体 exit 2（不写任何行——先全量解析校验再执行，保持原子性）；
    执行逐条：规范化路径、evaluateBookmark，不合法记 `error` 行（不写）；合法则按存在性写 `SetBookmark`/`DELETE`（批量时每行独立写，与 mark add --stdin 的逐条语义一致）；
    JSON `{action,scope,results:[...],changed,unchanged,failed,dryRun?}`；文本每行 `bookmarked|unbookmarked|already bookmarked|already unbookmarked|would be ... <path>:<line>`，错误行写 stderr；有 failed 时退出 1，否则 0。`--stdin` 与 `PATH:LINE`/`--path`/`--new`/`--old` 互斥 exit 2；`--dry-run` 只读不建库。
  - `list --side new|old`：filterBookmarkEntries 后按 `Old==0` / `New==0` 过滤；未知值 exit 2；completion 加 `completionEnum("--side","new","old")`。
- `store`：新增 `BookmarkRow{Path,AnchorKey}`（round 295 已有）与 `DeleteBookmarksByKeys(scope string, rows []BookmarkRow) ([]BookmarkRow, error)`；`DeleteBookmarks` 保持。
- completion：`bookmark` 组 subs 加 `checks`、`prune`；list/add/remove 项补 `--side`/`--stdin`；usage 的 `usageHead` 行与 `bookmarkUsage` 同步；`completionUsage` 不变（无分组列表）。
- README：`## Bookmark CLI` 增补 list --side、checks、prune、add/remove --stdin 小节与示例。
- 测试：`cmd/diffwalk/bookmark_test.go` 增 checks（ok/stale-file/stale-line/JSON/JSONL/--path/--scope stored）、prune（dry-run/真实/无 stale 不建库/--scope 拒绝）、stdin add/remove（合法/坏锚点继续+exit1/坏 JSON exit2 不写/dry-run 不建库/互斥）、list --side；`internal/store/bookmarks_test.go` 增 DeleteBookmarksByKeys 事务/空 rows/scope 隔离测试。

## 边界

- 只新增读取与删除书签能力，不改 TUI 行为；checks/prune 的 stale 判定与 round 295 add/remove 校验逐字一致（`path is not in the change set` / `line <side>:<n> is not in this file's diff`）。

- `prune` 不提供 `--path`：清理对象是整个派生 scope 的 stale 书签，与 mark prune 一致；需要选择性清理时先用 `checks --path` 查看再逐条 `remove`。
