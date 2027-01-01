# Spec Delta

## ADDED Requirements

### Requirement: diff 页审阅键位与文档同步

diff 页键位表 SHALL 新增 `v`（切换当前文件 reviewed）与 `V`（切换全部 reviewed）；diff 页 footer hint MUST 含 `v reviewed`（放在 export/send 之后，窄终端裁剪时保留导出/发送提示）；README 键位块 MUST 含两行（`| \`v\` | mark the current file reviewed / unreviewed |`、`| \`V\` | toggle all files reviewed (mark every file in the change set, or clear all marks) |`），README Reviewing 段落 MUST 说明 diff 页可直接切换审阅标记。

#### Scenario: 键位与 hint
- **WHEN** 文件在 diff 页打开（非搜索/编辑/outdated 模态）
- **THEN** footer hint 含 `v reviewed`，按 `v` 切换当前文件 reviewed，按 `V` 切换全部文件

#### Scenario: 文档一致
- **WHEN** 运行 `UPDATE_README=1 go test ./internal/ui -run TestReadmeKeymapUpToDate`
- **THEN** README 键位块包含 `v` 与 `V` 两行
