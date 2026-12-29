# Proposal: 比较范围键缓存避免渲染与持久化重复 rev-parse

## Why

`m.rangeKey()` 每次调用都经过 `reviewIdentity` → `ResolvedCommit` → 对非 MR 的 base/head 分支各执行一次 `git rev-parse --verify <branch>^{commit}`。渲染悬停 chip（`displayScope`）、持久化 reviewed 标记（`persist` → `SaveMarks`）、评论创建/重读、diff 加载及 stale 检查都调用它，每次按键/悬停可触发多次 git 子进程。成熟应用（lazygit、gitui）会缓存 ref 解析结果直到 ref/模式变化。

## What Changes

- 在模型状态中缓存 `rangeKey` 计算结果及其输入指纹（repo、compare 模式、base/head ref 身份、headBranch、repo 指针）；输入不变时直接复用缓存，MISS 时按原逻辑计算并回填。
- 输入（base/head/compare/headBranch）变化、模型复制按值语义仍安全（缓存为值字段或缓存键包含所有输入），不改变 `rangeKey` 输出语义与所有调用点行为。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 比较范围键按输入缓存，避免渲染与标记持久化路径重复解析 rev。
