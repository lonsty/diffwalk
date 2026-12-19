# Spec Delta

## ADDED Requirements

### Requirement: --help 环境变量说明完整性
`diffwalk --help` 的环境变量说明 MUST 列出 `DIFFWALK_HOME`（覆盖全局 SQLite 数据目录，缺省 `~/.diffwalk`），与 README 的配置表保持一致。

#### Scenario: --help 列出 DIFFWALK_HOME
- **WHEN** 用户运行 `diffwalk --help`
- **THEN** 环境变量说明包含 `DIFFWALK_HOME` 及其对全局数据目录的覆盖与默认路径
