# Proposal: 帮助搜索复用键表小写字段缓存

## Why

`helpEntryMatches` → `helpMatch` 每次帮助搜索过滤都对每个 keymap 条目的每个字段（Keys、Long、Short、Notes）调用 `strings.ToLower`，每个查询按键都重新遍历整张静态键表并逐字段转换。键表是静态常量数据，成熟搜索 UI（如 fzf、命令面板）会预先规范化可搜索文本再按查询匹配。

## What Changes

- 为静态 keymap 表预计算每行的小写匹配字段（在包初始化时一次构建或 sync.Once），`helpEntryMatches` 复用预计算字段进行子串匹配；查询本身仍 ToLower 一次。
- repo status legend 行的匹配保持一致（也可复用共享 helper）；帮助搜索过滤结果、排序与 no-match 判定不变。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 帮助搜索复用键表预计算小写字段，查询输入时不再对整表逐字段大小写转换，匹配结果不变。
