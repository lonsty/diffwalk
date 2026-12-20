# Proposal

## Why

帮助页的键位列固定为 15 列（`helpKeyCol`），但 `shift+↓ shift+↑` 占 16 列，导致该行描述直接紧贴键位（`shift+↓ shift+↑expand all / collapse all`），与其余行描述列不一致，看起来像排版损坏；`--help` 的键位块也使用固定的 14 列填充，`expire`/`shift+↓ shift+↑` 同样溢出对齐。

## What Changes

- 帮助页键位列宽 MUST 从键位表中最宽的键位字符串计算（至少 15 列），而不是写死 15 列，使所有行描述起始列一致且键位与描述之间至少一个空格；`shift+↓ shift+↑` 行不再与描述粘连。
- `--help` 的键位块使用同一最宽键位计算列宽（加分隔空格），不再固定 14 列。
- 保持键位表为唯一数据源，不修改任何键位字符串本身。

## Capabilities

### New Capabilities

无。

### Modified Capabilities

- `terminal-ui`: 帮助页与 `--help` 键位列对齐按最宽键位自适应，键位与描述不粘连。
