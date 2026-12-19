# Proposal

## Why

`confirmReattachTarget`、`reattachCurrent` 与 outdated 模式内的 `x` 等处理在写前调用 `rereadComments`，但若当前 `reattachID` 已被外部进程删除或不再处于 outdated 列表，`confirmReattachTarget` 只报 `cannot reattach here` 并停留在模式中，而不是像按键入口那样自动切到下一条或退出；重读后进入 pre-attach 的状态也可能指向已失效的当前评论。

## What Changes

- `confirmReattachTarget` 在 `rereadComments` 后先校验当前 `reattachID` 是否仍有效：失效时调用 `revalidateOutdated()` 并返回（自动选下一条剩余 outdated 评论或退出模式），不再只在目标校验失败时给出误导性的 `cannot reattach here`。
- `toggleResolveCommentByID` 与 `deleteCommentByID` 的重读路径在未找到当前评论时由调用方（outdated 模式按键）触发 `revalidateOutdated`，避免停在已删除条目上。
- 重校验统一清空失效的 pre-attach 预览。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `review-comments`: outdated 模式下外部变更导致当前评论失效时，挂载确认路径同样自动前进或退出，不报误导性错误。

## Impact

- `internal/ui/comment_outdated.go`
- 测试：`internal/ui/outdated_mode_ux_test.go`
