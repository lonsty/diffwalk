# Proposal: 帮助页按 section 预索引键表

## Why

`helpKeymapLinesFor(query)`（`internal/ui/keymap.go`）在每次帮助搜索查询变化（`helpCache` miss）时按 `helpSections` 顺序对每个 section 遍历整张 `keymap` 查找匹配条目，复杂度 O(sections × entries)：键表每增加一条，每个 section 都要跳过它。键表是静态常量数据，成熟帮助/命令面板（如 lazygit 的键绑定页）在启动时按分组建立索引并顺序渲染。

## What Changes

- 在包初始化时按 `HelpSec` 把 keymap 条目索引预分组（保持原表提供顺序与 section 顺序），`helpKeymapLinesFor` 只遍历对应 section 的条目索引；`helpEntryMatchesLowered` 仍按原始下标匹配预计算小写字段。
- 输出完全一致（section 顺序、section 内条目顺序、过滤行、空 section 省略）。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 帮助页过滤渲染按 section 预索引键表，查询变化时不再对每个 section 扫描全表，输出不变。
