# Proposal

## Why

`source`/`target` 命名与 git 语义和 MR 直觉相反：代码里的 `source` 是 git diff 的基线（`git diff A B` 的 A），而 MR 用户直觉里 source 是改动来源（feature），target 是合入目标（master）。实际 diff 的两棵树在 three-dot 下又是 merge-base 与 head；同一个概念在代码里混用 source/target、base/head、`--base`/`--target` 三套词，箭头 `source → target` 也容易被读成合并方向。

## What Changes

- 用户选的两端统一命名为 `base`（基线）与 `head`（被比较端/工作区）；模型字段、reload 管线、store 身份函数（`ReviewIdentity`、`BaselineCommit`、`ResolvedHeadKey`）、评论锚定（`AnchorBlobs.Head`/`Base`）、导出头部、CLI、README 与规格全部改为 base/head，不再保留 source/target 术语。
- 键位改为 `b`（base）与 `h`（head）；tree 页折叠/父级导航去掉 `h` 保留 `←`，picker 列切换去掉 `h` 保留 `Tab`/`←`/`→`/`l`，避免冲突。
- 评论 CLI `--target` 改为 `--head`，导出头 `base: ... | head: ...`。
- chip 键帽改为 `b ‹...› → h ‹...›`。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `git-change-list`: 比较范围术语改为 base/head。
- `terminal-ui`: keymap、chip 键帽与文案、diff 键位改为 base/head。
- `review-state`、`review-comments`、`comment-domain`、`comment-cli`、`ref-quick-picks`: 术语与导出头、CLI 标志同步。

## Impact

- `internal/git`、`internal/comment`、`internal/store`、`internal/ui`、`cmd/diffwalk` 的字段、函数参数、注释、键位与文案。
- 测试、README、OpenSpec 主规格。
