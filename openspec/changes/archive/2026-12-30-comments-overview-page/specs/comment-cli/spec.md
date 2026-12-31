# Spec Delta

## ADDED Requirements

### Requirement: README 与帮助记录评论总览页键位

README 键位块 MUST 包含评论总览页小节（`C` 打开、移动/半页/首尾、`/` 过滤、`Enter` 跳转、`x` 解决/重开、`d` 删除、`y` 导出、`Y` 发送、返回键）且由 keymap 单一来源生成（`UPDATE_README=1 go test ./internal/ui -run TestReadmeKeymapUpToDate` 可重现）；帮助页 MUST 新增 `comments` 段展示同样条目；`--help` 键位列表 MUST 含这些条目。

#### Scenario: README 键位块同步
- **WHEN** 运行 `UPDATE_README=1 go test ./internal/ui -run TestReadmeKeymapUpToDate` 后再次运行同一测试
- **THEN** README 键位块包含评论总览页小节且测试通过

#### Scenario: 帮助页与 --help
- **WHEN** 打开帮助页并运行 `diffwalk --help`
- **THEN** 二者都列出评论总览页的键位说明
