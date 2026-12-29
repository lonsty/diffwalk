# Design

## Context

`ignoreRule{segs []string, negate, dirOnly, anchored}`；`Match` 自后向前找首个匹配规则；`matchFrom` 用 `matchSegs(pat, p)`，其中 `path.Match(pat[0], p[0])` 处理每段，`**` 递归。`path.Match` 对于无 `*?[\\` 的字面量或单 `*` 模式是纯字符串操作，但每次都解析语法。

## Goals / Non-Goals

**Goals:**

- 常见简单模式（字面量、`*x`、`x*`、`*x*`）匹配不用 `path.Match`；结果一致。

**Non-Goals:**

- 不改 `**`/`dirOnly`/anchored/negate 语义，不改规则解析语法。

## Decisions

- 在解析时为每个 segment 预编译：定义 `segKind`（literal, prefixStar `*x`, suffixStar `x*`, containsStar `*x*`, glob 其余）。
  - 判断 `strings.ContainsAny(seg, "?[\\")` → glob；否则统计 `*` 数量：0 → literal；1 且位置 0 → suffixStar("x")；1 且位置 len-1 → prefixStar；2 且位置 0 与 len-1 → containsStar；其它（多个 `*` 或中间 `*`）→ glob。
  - 注意 `*` 可匹配空串：`*x` 匹配任何以 x 结尾（包括空前）；`path.Match("*x", s)` 与 `strings.HasSuffix(s, "x")` 等价（对于无其它元字符的 x）。`x*` 等价 HasPrefix。`*x*` 等价 Contains。literal 等价 `s == x`。
  - 各 segment 编译结果存 `ignoreRule.segs []compiledSeg`；`matchSegs` 用 `matchSeg(c, p[0])`。
- `**` 保持特殊处理（`**` segment 在解析时标记为 `segDoubleStar`，matchSegs 递归）。
- 备选：global `sync.Map` path.Match memo —— 规则数少、模式固定，预编译更直接且无锁。

## Risks / Trade-offs

- [等价性细节] → `path.Match` 对 `*` 匹配任意非 `/` 字符，这里按段匹配无 `/`，与 HasPrefix/HasSuffix/Contains 等价（空串匹配：`*` 匹配空；HasSuffix("", "x") false 与 path.Match("*x","") false 一致；`*` alone: Contains(s,"") true 与 path.Match("*", s) true 一致——注意 `*` 时 containsStar(空) 对任何 s 为 true，正确）。逐条测试对照 `path.Match` 随机/边界输入。
- [解析规则非法模式] → `path.Match` 可能返回 ErrBadPattern；编译为 glob 走原路径，错误行为不变。
