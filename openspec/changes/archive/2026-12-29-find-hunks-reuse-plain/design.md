# Design

## Context

`applyDiffLoaded` 调用 `m.diffPlain = plainTexts(text)`（逐行 `stripANSI`），随后 `m.diffHunks = findHunks(text)` 又重新对 `text` 逐行 `stripANSI`。`findHunks` 也被测试直接以原始行调用。

## Goals / Non-Goals

**Goals:**

- 加载路径不再对 `text` 重复剥 ANSI；结果与旧 `findHunks` 一致。

**Non-Goals:**

- 不改 hunk 行判定规则，不改 hunk 跳转逻辑。

## Decisions

- 新增 `findHunksPlain(plain []string) []int`：直接检查 `strings.HasPrefix(pl, "@@ ") || pl == "@@"`。
- `findHunks(lines)` 保留（对每行 `stripANSI` 后调用 `findHunksPlain` 的逻辑），供测试与外部调用兼容。
- `applyDiffLoaded` 使用 `findHunksPlain(m.diffPlain)`。`m.diffPlain` 由 `plainTexts` 生成，与对每行 `stripANSI` 等价。

## Risks / Trade-offs

- [diffPlain 与 text 长度不一致] → plainTexts 一一对应；测试覆盖。
