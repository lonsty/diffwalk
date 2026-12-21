## ADDED Requirements

### Requirement: 插件版本随行为升级且与清单一致
`claude-plugin/.claude-plugin/plugin.json` MUST 使用语义化版本，并在插件行为变更时提升版本号，使 `claude plugin update diffwalk@diffwalk` 能检测到更新；marketplace 清单中的插件条目 MUST 与该版本一致。插件 README 与根 README MUST 说明升级流程（`claude plugin marketplace update diffwalk`、`claude plugin update diffwalk@diffwalk`、`/reload-plugins`）。

#### Scenario: 已安装插件升级到新版本
- **WHEN** 仓库插件版本提升后，用户运行 `claude plugin marketplace update diffwalk` 和 `claude plugin update diffwalk@diffwalk`
- **THEN** 插件 cache 更新到新版本目录，`/diffwalk:open` 使用新版脚本

#### Scenario: 清单版本一致
- **WHEN** 对插件目录运行 `claude plugin validate --strict claude-plugin`
- **THEN** 校验通过，`plugin.json` 版本为合法的语义化版本
