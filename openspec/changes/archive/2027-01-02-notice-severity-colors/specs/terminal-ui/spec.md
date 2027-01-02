# Spec Delta

## ADDED Requirements

### Requirement: 状态栏临时提示按严重级别着色
状态栏临时操作提示（notice）SHALL 按语义着色：失败类使用错误色 `theme.Deleted`，拒绝/无操作/取消类使用警告色 `theme.Modified`，成功类使用成功色 `theme.Added`，其余使用主体色 `theme.Body`。判定顺序为：句中拒绝（含 ` cannot `）为警告；稳定动词前缀的成功类优先于 `failed`/`error` 关键字（如 `exported ...; copy failed: ...` 仍为成功色，路径含 `error` 的成功提示仍为成功色）；其后错误类、警告类。提示文本、显示优先级、3 秒自动消失与状态栏布局 MUST 保持不变；monochrome 主题 MUST 不输出颜色转义序列；页面级 Status 与确认提示的颜色 MUST 保持原有规则。

#### Scenario: 错误提示红色
- **WHEN** 临时提示含 `failed` 或 `error`，或以 `could not`、`cannot`、`history:` 开头（如 `delete comment failed: ...`、`editor failed: ...`）
- **THEN** 状态栏主区以错误色 `theme.Deleted` 显示该提示文本

#### Scenario: 拒绝与取消黄色
- **WHEN** 临时提示以 `no `、`nothing `、`already `、`not `、`cannot `、`does not ` 开头，或含 ` is not `、` does not exist`、` not found`、`already has`、` cancelled`，或句中含 ` cannot `（如 `no comment on this line`、`already at last hunk`、`nothing to copy on this line`、`delete cancelled`、`this line cannot be commented`、`comment not found`）
- **THEN** 状态栏主区以警告色 `theme.Modified` 显示

#### Scenario: 成功绿色
- **WHEN** 临时提示以一个成功动词前缀开头：`copied`、`exported`、`cleared`、`marked`、`unmarked`、`unreviewed`、`bookmarked`、`unbookmarked`、`reattached`、`updated from editor`、`ignore rules written`、`sent`、`deleted`、`resolved`、`reopened`、`replied`、`edited`、`fetch: refs updated`、`fetch: up to date`（如 `copied a.txt:3 (12 chars)`、`marked 2 files reviewed`、`cleared 2 reviewed marks`）
- **THEN** 状态栏主区以成功色 `theme.Added` 显示

#### Scenario: 中性提示与单色主题
- **WHEN** 提示为其它信息文本或使用 `NO_COLOR`
- **THEN** 其余提示使用主体色 `theme.Body`；mono 主题下不输出颜色转义序列，文案不变
