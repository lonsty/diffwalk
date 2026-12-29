# Proposal: 帮助页键列宽预计算缓存

## Why

`helpKeyWidth()`（`internal/ui/keymap.go`）每次调用都遍历整张 `keymap` 表计算最宽键列（`vw(e.Keys)+1`），而键表是编译期固定的常量数据。帮助页渲染每个 key 行（`helpRow`）与每次描述宽度计算（`helpDescWidth`）都会重复扫描全表；帮助页一帧内出现数十次 O(键表大小) 扫描。成熟应用（如 lazygit、less）把静态键表布局宽度在启动时算好复用。

## What Changes

- 将 `helpKeyWidth()` 改为对静态表一次性预计算（`sync.Once` 或包级 `var` 初始化）并缓存结果，后续调用 O(1)。
- 保持返回值与旧实现完全一致（含 `helpKeyCol` 下限和跳过无 HelpSec/Keys 的条目）。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `terminal-ui`: 帮助页键列宽对静态键表预计算并复用，帮助页渲染不再逐行扫描键表。
