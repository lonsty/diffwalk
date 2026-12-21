# Design

Claude Code 的 `claude plugin marketplace add <repo>` 在仓库根查找 `.claude-plugin/marketplace.json`（已用临时配置本地验证：移动后 `marketplace add`、`install diffwalk@diffwalk` 成功，插件从 `<repo>/claude-plugin` 读取）。

- 新路径：`.claude-plugin/marketplace.json`，plugin 条目 `source: "./claude-plugin"`。
- 删除 `claude-plugin/.claude-plugin/marketplace.json`，避免两个清单重复。
- 本地安装可继续用 `claude plugin marketplace add <repo-root>` 或 `claude --plugin-dir <repo>/claude-plugin`。
- 校验：`claude plugin validate --strict claude-plugin` 与 `claude plugin validate .claude-plugin/marketplace.json`。

## 风险与取舍

- [已有用户从 `claude-plugin/` 路径添加 marketplace] → 兼容性不要求（个人项目）；文档改为仓库根。
- [根目录多了 `.claude-plugin/` 目录] → 仅放 marketplace 清单，不影响 Go 构建与现有 `.claude/worktrees` 隔离目录。
