## ADDED Requirements

### Requirement: 从仓库根 marketplace 安装插件
系统 SHALL 在仓库根提供 `.claude-plugin/marketplace.json` marketplace 清单，列出 `diffwalk` 插件且其 `source` 指向 `./claude-plugin`，使 `claude plugin marketplace add <repo>` 可从仓库根（包括 GitHub 仓库 `lonsty/diffwalk`）发现并安装插件。`claude-plugin/` 插件目录 MUST 保持自身 `.claude-plugin/plugin.json` 清单可被 `claude plugin validate` 校验。

#### Scenario: 从 GitHub 仓库根添加 marketplace 并安装
- **WHEN** 用户运行 `claude plugin marketplace add lonsty/diffwalk` 后运行 `claude plugin install diffwalk@diffwalk`
- **THEN** marketplace 从仓库根 `.claude-plugin/marketplace.json` 加载，插件从仓库的 `claude-plugin/` 目录安装成功

#### Scenario: 本地仓库根安装
- **WHEN** 用户在本地 diffwalk 仓库根运行 `claude plugin marketplace add /path/to/diffwalk`
- **THEN** marketplace 成功添加，`claude plugin install diffwalk@diffwalk` 安装 `claude-plugin/` 中的插件
