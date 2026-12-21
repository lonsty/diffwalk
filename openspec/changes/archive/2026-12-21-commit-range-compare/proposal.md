# Proposal

## Why

查看单个 commit 或连续几个 commit 的 diff 是常见审阅场景，但当前必须先分别选择 source、target 两个 ref，且 diffwalk 的模型只有 ref 对，无法把 commit 区间表达为一等比较对象。

## What Changes

- 模型新增 commit / commits 比较对象：单 commit 为 `commit^..commit`（根提交用空树，merge commit 取第一父），连续 commit 为 `oldest^..newest`；各自拥有独立的 scope key、评论、审阅标记与基线 commit，始终按 two-dot 直接比较。
- 统一比较选择器：`s`/`t` 打开的 picker 增加顶部模式（`1` range / `2` commit / `3` commits），`v` 或拖动 / `Shift+点击` 在提交列选择连续区间，`Enter` 应用并在模式头实时预览；双击提交应用单 commit。原 range 模式（分支列 + 提交列、`Enter` 设当前端、双击分支设默认项）保持不变。
- header 对 commit / commits 比较显示单个 chip：`commit <short>` 或 `<oldest>..<newest>`，带 `r` 键帽，点击重新打开对应模式；标题徽标显示 `[commit]` / `[commits]`。
- 评论 CLI 新增 `--commit REF` 与 `--commits OLDEST..NEWEST`，与 TUI 推导出相同的 scope key。
- 不做非连续 cherry-pick 子集；不改 header 快捷栏（保持 `¹ ²`）。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `git-change-list`: 提交范围解析（`commit^..commit` / `oldest^..newest`、空树与第一父）。
- `terminal-ui`: 统一比较选择器的三种模式、选择与预览、chip 与标题徽标。
- `review-state`: commit / commits 比较对象拥有独立 scope 与 kind。
- `comment-cli`: `--commit` / `--commits` 范围推导。

## Impact

- `internal/git/git.go`：`CommitRange`、`CommitParent`、`RangeCommits`、`Ref.Rev` 对仅 commit ref 的处理。
- `internal/ui/model.go`、`pick_layout.go`/`layout.go`、`picker.go`、`pagespec.go`、`mouse.go`、`back.go`、`tree.go`、`quickpick.go`、`comment.go`、`diff.go`：range kind、统一 picker 模式、chip、持久化 kind。
- `cmd/diffwalk/comment.go`：`--commit` / `--commits`。
- 测试、README 与规格更新。
