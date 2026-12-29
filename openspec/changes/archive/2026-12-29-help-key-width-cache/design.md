# Design

## Context

`helpKeyWidth()` 遍历 `keymap`（包级静态 slice）计算最大 `vw(e.Keys)+1`，跳过 `HelpSec=="" || Keys==""`，下限 `helpKeyCol`。调用点：`helpRow`（每行一次）、`helpDescWidth`（每行一次）、长帮助拼接（每行一次）。

## Goals / Non-Goals

**Goals:**

- 静态键表宽度一次计算，帮助页渲染复用。
- 返回值完全不变。

**Non-Goals:**

- 不改键表内容/帮助页布局/搜索。

## Decisions

- 用 `var helpKeyWidthOnce sync.Once` + `helpKeyWidthVal int` 或直接在包级 `var helpKeyWidthValue = computeHelpKeyWidth()` 初始化。因为 `keymap` 是包级变量并在 `init`/声明时固定，包级变量初始化顺序在 `keymap` 之后声明即可（Go 按依赖排序，`helpKeyWidthValue` 引用 `keymap` 会先初始化 keymap）。用函数 `func helpKeyWidth() int { return helpKeyWidthCached }` 保持签名。
- 注意：Go 变量初始化依赖只追踪直接引用 var；`computeHelpKeyWidth()` 内部引用 `keymap`，初始化器会先初始化被引用的包级变量。安全。为稳妥可用 `sync.Once` 在首次调用计算，避免所有导入成本与潜在测试覆盖（测试不改 keymap）。

## Risks / Trade-offs

- [测试修改 keymap？] 搜索确认测试不改 keymap；若未来改，可调用重置函数（不暴露）。
