# Proposal: 内联注释卡片渲染一次取行列表

## Why

`renderCommentCardRow` 为一张内联注释卡片的每一行（body 行、分隔行）都调用 `m.commentCardBodyRows(c, inner)`，该方法即使命中缓存也会重新构造 `cardContentKey`（遍历全部 message 拼接长度前缀串 + fmt.Sprintf 分配）并做一次 map 查找。一张 N 行的卡片一帧内就构造 N 次相同的 key；可见卡片多时，每帧的 key 构造与哈希成为渲染热路径上的重复工作。成熟渲染器按卡片实例一次取出换行结果再逐行渲染。

## What Changes

- 在内联卡片渲染中对同一 `diffDisplay` 卡片的 body 行行渲染复用一次 `commentCardBodyRows` 结果（或让 `renderCommentCardRow` 接收已取的 rows / 通过 `diffDisplay` 缓存的 rows 指针避免重复 key 构造），保持每行内容不变。
- 缓存语义不变（内容/宽度变化时 `commentCardBodyRows` 仍按 key 失效）。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 内联注释卡片逐行渲染复用同一次取行结果与缓存查找，显示与换行行为不变。
