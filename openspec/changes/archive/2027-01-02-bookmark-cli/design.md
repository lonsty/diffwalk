# Design

## 决策

- 新文件 `cmd/diffwalk/bookmark.go`：`bookmarkCLI{stdout,stderr,dir}`、`bookmarkUsage`、
  `runBookmarkCLI`、`run` 分派 list/add/remove/clear/help；`main.go` 在 `mark` 分派后加
  `bookmark`。
- 复用现有辅助：`discoverFromDir`、`deriveScope`（comment.go）、`parseFlags`、`parsePageFlags`、
  `extractMarkPaths`/`validateMarkGlob`/`matchMarkGlob`（mark.go）、`store.OpenReadOnly`/`store.Open`。
- 书签锚点格式：`anchorKey` 为 `n:<new>` / `o:<old>`；CLI 输入接受 `--path PATH --new N` 或
  `--old M`（互斥，正整数，等价 `add` 的 anchorToken 风格），或位置参数 `PATH:LINE`（new 侧；旧侧用 `--path PATH --old M`）。`<path>:<line>` 解析：最后一个 `:` 后为整数；
  `<line>` 必须 > 0；找不到 `:` 或非正整数退出 2。
- `store.DB` 新增 `DeleteBookmarks(scope string) ([]BookmarkRow, error)`：在事务内先读出
  该 scope 的 (path, anchor_key) 再删除并返回被删行（并发增删时报告真实删除集），行数为 0 时
  不写不 touch scope；有删除时顺带更新 scope 的 updated_at 以匹配 scope activity 语义。list
  直接从 `LoadBookmarks` 的 path->key map 派生排序行。
- `list` 输出排序：默认 `path`（path 升序，再 old、new）；`--sort line`（line 升序，line=new 或 old，
  再 path）。`--reverse` 反转。`line` 字段：new>0 取 new，否则 old。
- JSON 形状：`bookmarkEntryJSON{Path, Old, New, Line, AnchorKey}`；`bookmarkListResult{Scope,Base,
  Head,Compare,Bookmarks []bookmarkEntryJSON}`（显式 `--scope` 时省略 base/head/compare，
  `Stored: true` 标志）；`bookmarkSetResult{Action,Scope,Path,Old,New,AnchorKey,Changed,DryRun?}`；
  `bookmarkClearResult{Action,Scope,Paths,Count,DryRun?}`。`--jsonl` list 每行即 `bookmarkEntryJSON`
  `{path,old,new,line,anchorKey}`（不含 stored 标志）。
- 写命令先校验目标：路径必须在派生变更集内、行号必须在对应侧 diff 的 anchor 中（新侧 anchor 要求
  head blob 含该行，旧侧要求 base blob 含该行），与 `comment add` 的 `resolveLineTarget` 一致，
  确保 CLI 写入的书签一定能在 TUI diff 页渲染与跳转；`add` 先 `LoadBookmarks` 判断是否已存在→`changed`；`remove` 同理；写用
  `db.SetBookmark(spec.key, mode.String(), kind, spec.base, path, key, on)`；`--dry-run` 不写且
  store 只读打开。派生范围与 `mark` 一致（`DIFFWALK_BASE`/`DIFFWALK_COMPARE` 默认）。
- `clear` 用 `DeleteBookmarks`（返回被删行并排序输出），无书签时只读即可（不创建数据库）；
  `--dry-run` 只读预览。
- `--scope KEY` 仅 `list` 支持（add/remove/clear 拒绝 exit 2）；list --scope 不派生范围，
  读 `LoadBookmarks(key)`，输出 base/head/compare 省略，且与 `--base`/`--head`/`--compare`
  互斥（exit 2，与 mark list 一致）。
- completion.go：新增 `bookmark` 组 `subs: list add remove clear help`，各子命令选项声明；
  `completionTopWords` 加 `bookmark`；`main.go` usageHead 增加一行；README 新增 `## Bookmark CLI`
  段；completion_test 的期望子命令列表同步补上。
- 测试：`cmd/diffwalk/bookmark_test.go` 复用 `newCLIRepo`；另在 store 测 `DeleteBookmarks`。

- 文本输出语义：`add`/`remove` 幂等时文本为 `already bookmarked|unbookmarked <path>:<line>`，
  dry-run 仅在会发生变化时输出 `would be bookmarked|unbookmarked`；`clear` 每行为
  `<path>:<line>  new N|old M  cleared`（dry-run 为 `would be cleared`），JSON `paths` 为
  `<path>:<line>` 有序列表。
- 通用测试更新：`TestAllUsageConstantsFitAtWidth` 加入 `bookmarkUsage`，
  `TestSubcommandHelpFlag` 加入 bookmark 子命令，completion 测试的 `wantSubs`/`top words`
  加入 `bookmark`。

## 边界

- 只读写 `bookmarks` 表，不影响 marks/comments；`comment scopes --prune` 仍会随 scope 删除书签。
