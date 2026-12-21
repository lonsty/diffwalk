# Design

`claude plugin update` 比较的是 `plugin.json` 的 `version` 字段。仓库已多次改动插件脚本，但版本一直为 `0.1.0`。

- 升级到 `0.2.0`（与本次多后端、去重、argument-safe 行为匹配）。
- `TestPluginFilesAndManifest` 增加断言：`plugin.json` 的版本是语义化版本且为 `0.2.0`；marketplace 条目（如声明版本）与之一致。
- README（根与插件）的安装/升级小节补充：
  - 升级：`claude plugin marketplace update diffwalk && claude plugin update diffwalk@diffwalk`，然后 `/reload-plugins`。
  - 直接安装：`claude plugin marketplace add lonsty/diffwalk && claude plugin install diffwalk@diffwalk`。
- 本地开发用 `claude --plugin-dir ./claude-plugin` 可直接读工作副本，不受 cache 版本限制。

## 风险与取舍

- [升级后卡片显示的版本不同] → 正常，0.2.0 就是新版本。
- [已安装用户不运行 update] → 文档写清；marketplace 声明本身不再需要版本号重复。
