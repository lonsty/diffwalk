# Proposal

## Why

diff 页与共享框架的模态优先级（评论编辑器、确认态、outdated 处理模式、帮助覆盖层、header 内联输入）散布在 `internal/ui/model.go` 的 `update()` 鼠标分支、`dispatchKey()`、`handleKey()` 三处各自的条件判断里；新增一种模态或调整优先级时必须同时改多处，并靠肉眼保证它们在按键、鼠标、提示之间一致。上一轮已抽出 `modal.go` 的四个判断函数，但顺序与分发路径仍未集中。

## What Changes

- 在 `internal/ui/modal.go` 增加单一的模态优先级解析：`activeModal()` 返回当前拥有输入的模态层（编辑器 > 确认 > outdated 模式 > 帮助覆盖层 > header 输入 > 无），`pointerModal()` 返回鼠标事件的模态层（编辑器 > outdated），两者按同一优先级顺序定义。
- `handleKey()` 按键分发、`dispatchKey()` 的原始按键路径与 `update()` 的鼠标分支改为先查解析结果再分发到各自处理函数（`handleConfirmKey`、`handleOutdatedKey` 等），不再分别重复 `pendingConfirm != confirmNone`、`diffOutdatedActive()`、`showHelp`、`hdr != headerIdle` 的条件。
- 保持所有既有优先级与行为不变：确认提示最高、编辑器丢弃确认不变、outdated 模式拦截普通快捷键、帮助覆盖层在 outdated 之上、header 输入未消费的键继续下传。

## Capabilities

### New Capabilities

### Modified Capabilities

- `terminal-ui`: 新增「模态优先级统一解析」要求，规定模态优先级由单一解析函数给出，按键、鼠标与提示分发 MUST 复用它，MUST NOT 在多个分发点各自书写同一条件；并保持既有优先级顺序与行为不变。

## Impact

- `internal/ui/modal.go`（新增 `modalKind`、`activeModal`、`pointerModal`）
- `internal/ui/model.go`（`dispatchKey`、`handleKey`、`update` 鼠标分支改为解析驱动）
- 测试：`internal/ui/modal_precedence_test.go`（新增，覆盖优先级顺序、各层拦截与穿透、行为不变）。
