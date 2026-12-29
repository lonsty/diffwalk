# Proposal: 差异行元数据单遍探测格式

## Why

`parseDiffMeta`（`internal/ui/comment_meta.go`）在决定渲染格式时对 `plain` 做多遍扫描：先扫描是否 side-by-side，否则扫描是否 delta unified（`parseUnifiedMeta` 对每行做字符串查找/TrimSpace/数字校验），最后再 `parseUnifiedMetaLines` 对每行重新 `parseUnifiedMeta`（同一行解析两遍）。加载一个文件时元数据解析是 O(多次行数) 且首行探测与正式解析重复工作。成熟 diff 解析器先探测格式再单遍解析，避免重复扫描。

## What Changes

- `parseDiffMeta` 改为单遍探测与解析：扫描 `plain` 时同时记录是否出现 `│` 前缀行与首个可解析 unified 行（或直接判断统一格式条件），随后只对选定格式做一次解析，消除 unified 行的重复 `parseUnifiedMeta`。
- 输出 `[]diffLineMeta` 与旧实现完全一致（各格式判定优先级：side-by-side 优先；其次 unified；否则 raw unified）。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `diff-viewer`: 差异行元数据解析单遍完成，结果与多遍探测/解析一致。
