# Proposal

## Why

CLI 与 TUI 共用同一份评论状态，但 TUI 的写前重读 `rereadComments` 会把数据库中已不存在的内存评论重新合并回 `m.comments`：外部进程（CLI）删除一条评论后，TUI 的 `r`、写操作或重读路径会让它「复活」，与数据库再次不一致。同时 outdated 处理模式（`m`）持有 `reattachID` 时，如果外部删除了当前评论（或全部 outdated 评论），模式会停留在已不存在的 ID 上；当前评论被外部删除后按 `x` 只会提示 `cannot resolve outdated comment` 而不会自动前进或退出。

## What Changes

- `rereadComments` 区分「从数据库加载过的评论」与「仅存在于内存的会话评论」：数据库中已消失的已加载评论 MUST 从内存移除，不再复活；仅会话内创建（例如存储不可用或测试直接注入）且从未持久化的评论保留。重读后更新已加载集合。
- outdated 处理模式在重读后校验当前 `reattachID`：若当前评论已不存在或不再 outdated，MUST 自动切到下一条剩余 outdated 评论（优先未解决，保持当前顺序），没有剩余时退出模式；外部删除/移动后按 `x`/`}`/`{`/`Enter` 不会停在失效条目。
- 外部新增的评论在重读后进入当前范围视图，并在当前 diff 文件重载（`r`/打开文件）时通过既有 `ComputeOutdated` 路径判定 active/outdated，不把新评论错误当作 outdated 或丢失。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `comment-storage`: TUI 写前重读语义明确：外部删除的评论不被复活，仅保留未持久化的会话评论。
- `review-comments`: 外部删除/新增评论时 TUI 与 outdated 循环保持一致。
- `terminal-ui`: outdated 处理模式在外部变更导致当前评论失效时自动前进或退出。

## Impact

- `internal/ui/comment.go`：`rereadComments` 的已加载集合与合并逻辑；`commentState` 增加已加载 ID 集合。
- `internal/ui/model.go` / `diff.go`：reload 与 diff load 维护已加载集合。
- `internal/ui/comment_outdated.go`：重读后校验/修复 `reattachID`。
- 测试：`internal/ui/comment_thread_test.go`、`internal/ui/outdated_mode_ux_test.go`、`internal/ui/outdated_test.go`。
