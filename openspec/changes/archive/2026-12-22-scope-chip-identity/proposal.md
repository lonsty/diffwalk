# Proposal

## Why

评论范围身份与 header chip 展示目前是两套语义：`wt@<HEAD>` 让同一 base 下每次提交都换 range 键、`..`/`...` 跟随比较模式而非身份、固定历史提交后的 chip 看不出评论挂在哪个 MR，分隔符点击还会切换比较模式。用户无法从卡片/header 直接知道评论 scope，也不知道 `diffwalk comment --scope` 该填什么。

## What Changes

- **BREAKING** 重定义审阅身份：只有两端是**不同分支**时才生成 MR 键 `<modePrefix><baseBranch>...<featureBranch>`；固定到分支上的历史提交仍属同一 MR。其余一律 range 键 `<baseCommit>..<headKey>`：base 用解析后 commit；head 为 commit 用 hash，head 为 working tree 用 `WT`（不再 `wt@<HEAD>`）；同分支（含 `HEAD~n..HEAD` quick pick）与 detached HEAD working tree、纯 hash 端点都走 range 键。
- **BREAKING** chip 语义改为“身份 + view”：`‹›` 内是 scope 身份，`@hash⇣N`（仅 MR）在 `‹›` 外只是当前观察位置；MR 用 `...`，range 用 `..`，分隔符不再随比较模式变化且不可点击、不可 hover。working tree 用 `󰉋`（`nf-md-folder_open`，`DIFFWALK_ICONS=0` 退回 `wt`）后缀；branch 名优先显示，无分支显示 `detached`。range 端点写精确 `branch@short⇣N` / `short`；窄终端先丢 view 后缀再截分支名，保留 WT 图标。
- 鼠标：base/head 整块（keycap、chip、view 后缀、WT 图标）可点击开对应 picker；分隔符不再有命中与悬停。hover 文案统一槽位 `角色 值 · 状态 · click to open picker · scope <完整键>`，显示在 footer 中间段且优先级低于确认/错误/模板提示；状态只用 `branch tip` / `working tree` / `pinned N behind tip` / `commit` / `commit N behind tip`。
- 导出/发送文本头部加入 `scope: <完整键>` 与 `list with: diffwalk comment list --scope <完整键>`，剪贴板、`.git/diffwalk/comments.md`、发送 Claude 会话三处同源。CLI `list`/`show` 既有 scope 输出保留。
- 本地 `~/.diffwalk/diffwalk.db` 中带 `wt@` 的旧 scope 一次性重挂到 `..WT`（不写应用层兼容迁移）。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `terminal-ui`: chip 身份/view 语义、WT 图标与窄宽度回退、分隔符不可点击/悬浮、chip hover 文案槽位。
- `review-comments`: MR/range 身份规则（不同分支 + `WT`）、导出/发送头部 scope。
- `review-state`: MR/range 条目身份与 `WT` 范围键。
- `comment-cli`: 范围推导与 `WT`、`--scope` 提示。
- `ref-quick-picks`: quick pick 后的 range chip 展示。

## Impact

- `internal/store/store.go`: `ReviewIdentity`、`ResolvedHeadKey`。
- `internal/ui/layout.go`、`internal/ui/quickpick.go`、`internal/ui/mouse.go`、`internal/ui/tree.go`、`internal/ui/pagespec.go`、`internal/ui/model.go`、`internal/ui/style.go`: chip 渲染、命中区、hover footer、图标常量、WT 文案。
- `internal/comment/export.go`、`internal/ui/comment_export.go`: 导出头 scope 与 `list with` 行。
- 测试：身份、chip、hover、footer、导出、CLI；规格与 README。
- 本地 SQLite 一次性重挂旧 `wt@` scope（无应用层迁移）。
