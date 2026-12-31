# Spec Delta

## ADDED Requirements

### Requirement: 评论批量 store 包装

TUI 的 `ReviewStore` SHALL 提供 `SetResolvedMany` 与 `DeleteCommentsMany` 包装，将批量解决与批量删除委托给 store 的单事务实现；store 不可用时 MUST 返回 errStoreUnavailable，由调用方降级为内存更新并提示。

#### Scenario: store 不可用时降级
- **WHEN** store 不可用（db 为 nil）调用 SetResolvedMany/DeleteCommentsMany
- **THEN** 返回 errStoreUnavailable，调用方仍更新内存状态
