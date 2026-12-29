# Proposal: hunk 索引复用已剥 ANSI 的纯文本行

## Why

`applyDiffLoaded` 先通过 `plainTexts(text)` 逐行剥 ANSI 生成 `m.diffPlain`，随后又调用 `findHunks(text)` 对原始行逐行 `stripANSI`（且每行最多调用两次 `stripANSI`）来定位 `@@ ` hunk 标题。同一批行被重复剥 ANSI，且 hunk 检测本可直接读取已剥好的纯文本。成熟实现避免对同一渲染输入做重复的转义解析。

## What Changes

- `findHunks` 改为接收（或新增基于纯文本行的）版本：在 `applyDiffLoaded` 中复用 `m.diffPlain` 判定 hunk 行，不再对 `text` 重新 `stripANSI`。
- 保留旧 `findHunks(lines []string)` 的语义与签名兼容（或让 `findHunks` 对输入仍做剥 ANSI 以兼容测试直接调用），新增 `findHunksPlain(plain []string)` 供加载路径使用；结果与旧实现一致。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `diff-viewer`: hunk 定位复用加载时已剥 ANSI 的纯文本行，结果与逐行剥 ANSI 判定一致。
