# Proposal

## Why

用户从 GitHub 仓库安装插件时使用 `claude plugin marketplace add lonsty/diffwalk`，Claude Code 会在仓库根查找 `.claude-plugin/marketplace.json`。当前 marketplace 清单位于 `claude-plugin/.claude-plugin/marketplace.json`，从仓库根添加会失败（`Marketplace file not found at .../.claude-plugin/marketplace.json`）。

## What Changes

- 将 marketplace 清单从 `claude-plugin/.claude-plugin/marketplace.json` 移到仓库根 `.claude-plugin/marketplace.json`，其 plugin `source` 指向 `./claude-plugin`。
- 更新根 README 与 `claude-plugin/README.md` 的安装说明：GitHub 安装使用 `claude plugin marketplace add lonsty/diffwalk` + `claude plugin install diffwalk@diffwalk`；本地目录安装仍可用仓库根。
- 更新 `internal/plugin` 布局测试与插件 `claude plugin validate` 校验路径。

## Capabilities

### New Capabilities

（无）

### Modified Capabilities

- `claude-code-plugin`: 插件清单/校验要求补充仓库根 marketplace 清单位置。

## Impact

- 移动 `.claude-plugin/marketplace.json`；更新 README、插件 README、测试与 `claude-code-plugin` 规格 delta。
