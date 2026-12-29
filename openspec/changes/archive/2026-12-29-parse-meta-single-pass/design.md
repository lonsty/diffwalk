# Design

## Context

`parseDiffMeta(plain, width)`:
- 第一遍找 `│` 前缀 → sideBySide；
- 否则第二遍用 `parseUnifiedMeta(ln)` 找首行可解析 → hasUnified；
- hasUnified 时 `parseUnifiedMetaLines(plain)` 对每行再调 `parseUnifiedMeta`；否则 `parseRawUnifiedMeta(plain)`。
最后 `markGroupEnds(out)`。

## Goals / Non-Goals

**Goals:**

- 去掉 unified 行二次解析（探测+产出合一）与额外全表扫描。
- 输出完全一致。

**Non-Goals:**

- 不改解析规则/精度、不改 side-by-side/raw 解析器。

## Decisions

- 单遍实现：遍历 plain 一次，检测 `strings.HasPrefix(ln, "│")` 置 sideBySide；同时维护 `hasUnified` 与 UI 解析结果（首次成功解析 unified 的行）——但若发现 sideBySide，最终走 side-by-side 而忽略 unified 结果。为了不浪费，可：
  - 快速先探测 side-by-side（只扫描前缀 `│`，很便宜）——若发现则直接 `parseSideBySideMeta`；
  - 否则单遍解析 unified：`parseUnifiedMetaLines` 过程中记录是否有任一行解析成功；若一个都没有（hasUnified false）则回退 `parseRawUnifiedMeta(plain)`（第二遍仅在 raw 形态时发生）。这样 unified 常见路径只有一次全解析 + 一次轻量前缀扫描；raw 路径多一次 raw 解析。
  - 更优：探测与解析合并：对每行先 parseUnifiedMeta 得 m/ok；保存到 out；记 hasUnified。若 hasUnified 为 false，丢弃 out 用 parseRawUnifiedMeta。这样一次遍历覆盖探测+解析，无 sideBySide 时仅一次；若有 sideBySide 则前面工作浪费——但 side-by-side 检测为每行前缀检查，若先做一次 `hasPrefixSideBySide` 扫描（很快）再决定，常见 unified 路径总代价 = 前缀扫描 + 1 次 parseUnifiedMetaLines。保持原侧面判断顺序（sideBySide 优先）且不浪费。
- 选择：保留第 1 遍 `strings.HasPrefix(ln,"│")` 快速判断（原逻辑），然后 unified 解析合并探测与产出（如果最终无任何行解析成功则走 raw）。这消除原来第二遍探测 + unified 两次 parse，改为 1 次。
- 注意 `len(plain)>0 && hasUnified == false` 时原来使用 raw；合并后相同。

## Risks / Trade-offs

- [行为微差] → 原 hasUnified 在遇到首个可解析 unified 行即停，且 `parseUnifiedMeta` 纯函数无副作用；合并结果等价。测试对比旧算法输出。
