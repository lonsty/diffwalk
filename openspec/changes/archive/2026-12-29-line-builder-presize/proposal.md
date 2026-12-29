# Proposal: 行构造器按行宽预分配 buffer

## Why

`renderRow`、`renderRepoRow`、`renderClaudeRow` 每帧对每个可见行都新建一个零容量 `lineBuilder`，随后 `add`/`addColored`/`padTo` 把若干片段写入 `strings.Builder`；`strings.Builder` 零值内联 buffer 只有极小空间，一行几十个片段会触发多次扩容拷贝（pprof 分配显示 `Builder.WriteString` 占全部堆分配约 43%）。成熟行渲染器会按目标行宽（含 SGR 转义余量）预分配行 buffer，一次分配写完。

## What Changes

- `lineBuilder` 增加 `prealloc(width int)` 方法：按 `width` 加一段转义余量 `Grow` 预分配 `sb`（方法而非返回值构造函数，避免复制已 `Grow` 的 `strings.Builder`）。
- 三个行渲染器（文件树、仓库选择器、Claude 会话）在构造后先 `prealloc(width)`；输出字节与行宽不变。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 行构造器按目标行宽预分配缓冲区，减少每行多次扩容；渲染输出不变。
