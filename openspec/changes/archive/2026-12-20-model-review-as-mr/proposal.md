# Proposal

## Why

当前评论按 `source.Rev()..target.Rev()` 的 range key 存储。当 source 是分支引用、target 是 working tree 时，key 形如 `origin/master..`：目标侧的 feature 分支身份丢失，source 分支前进后 key 也不变。结果是同一分支对的评论缺少稳定身份，且评论只按当前行号和引用文本判定 active/outdated，基线前进或行偏移后可能静默锚错行，导出的行号与引用文本指向错误代码行。

## What Changes

- 引入审阅（MR）身份：当源端是分支引用、目标端是 working tree（feature 分支的检出）或分支引用时，评论集按 `(比较模式, 源端分支名, feature 分支名)` 归为同一个 MR；同一分支对在所有入口（working tree 或该分支 tip）选择的评论都落到同一个 MR。源端为固定提交、detached HEAD 等非分支对比较退回按解析后 commit 的稳定 range key，且不与 MR 共享评论。
- MR 条目记录上次加载时生效的比较基线 commit（two-dot 为源端解析 commit，three-dot 为 merge-base）；基线变化时在状态栏给出可见提示并重新校验评论。
- 每条评论记录创建时锚定侧文件的 blob hash（新侧评论记目标侧文件，旧侧评论记源端/基线侧文件）；加载时锚定侧 blob hash 变化即标记为 outdated，即使当前行文本碰巧与保存的引用一致，也不再静默保持 active。
- 继续保留 two-dot 与 three-dot 两种比较模式，模式作为 MR 身份的一部分继续隔离评论与审阅标记。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `review-comments`: 评论持久化改为按 MR 身份隔离；评论锚定 blob hash 参与 outdated 判定；新增基线前进提示与重新校验行为。
- `review-state`: 持久化状态键与元数据改为 MR 身份、基线 commit 与锚定 blob hash，审阅标记与评论共享 MR 身份隔离。
- `comment-domain`: 评论模型增加锚定侧 blob hash 字段，outdated 推导同时校验锚定侧 blob hash。

## Impact

- `internal/ui/store.go`：`rangeKey`、`ReviewStore` 的读写结构与查找逻辑改为 MR 身份 + 基线元数据。
- `internal/ui/model.go`、`internal/ui/diff.go`：reload/performReload 解析 MR 身份与生效基线，检测基线变化并提示。
- `internal/comment/comment.go`、`internal/comment/outdated.go`：`Comment` 增加锚定 blob 字段；`ComputeOutdated` 增加锚定侧 blob hash 校验。
- `internal/ui/comment.go`、`internal/ui/comment_outdated.go`、`internal/ui/comment_editor.go`：创建与重新挂载评论时写入锚定 blob hash。
- 状态文件 `.git/diffwalk/state.json` 结构变化。
- 规格 `review-comments`、`review-state`、`comment-domain` 及 README 持久化说明更新。
