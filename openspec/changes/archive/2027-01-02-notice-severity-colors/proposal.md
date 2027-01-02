# Proposal

## Why

状态栏临时提示（notice）目前无论内容都使用主体色 `theme.Body`：`delete comment failed: ...`、`send to x failed: ...`、`editor failed: ...` 等错误提示与 `copied a.txt:3 (12 chars)`、`marked 2 files reviewed`、`exported 2 comments → ...` 等成功提示、以及 `no comment on this line`、`already at last hunk` 等拒绝/无操作提示看起来一模一样，用户必须逐字读文案才能分辨结果。页面级错误已经有 `theme.Deleted` 红色，而临时操作结果没有严重级别区分。

成熟应用背书：VS Code 通知中心 / JetBrains 通知 / gh / lazygit 的状态消息按严重级别着色（error 红、warning 琥珀、success 绿、info 中性）；Neovim 的 `echohl ErrorMsg/WarningMsg` 同理。本项目状态栏已有语义色（Deleted/Modified/Added），应让临时提示复用同一套配色。

## What Changes

- 在 `internal/ui/layout.go` 新增 `noticeColor(text) string`：按前缀/关键字把 notice 分为
  - 错误（`theme.Deleted`）：含 `failed`、`error`，或以 `could not`、`cannot`、`history:` 开头；
  - 警告/拒绝（`theme.Modified`）：以 `no `、`nothing `、`already `、`not `、`does not exist`、`is not `、`does not `、`cannot ` 开头，或包含 ` is not `、` does not exist`、` cancelled`；
  - 成功（`theme.Added`）：以 `copied`、`exported`、`marked`、`unmarked`、`unreviewed`、`bookmarked`、`unbookmarked`、`reattached`、`updated from editor`、`ignore rules written`、`sent`、`deleted`、`resolved`、`reopened`、`replied`、`edited`、`fetch: refs updated` 开头；
  - 其余信息（`theme.Body`）。
- `statusBarText()` 对临时提示返回 `noticeColor`（页面 Status 与确认提示的既有语义色不变）。
- `internal/ui/notice_severity_test.go` 覆盖分类表、状态栏颜色、mono 无颜色、宽度裁剪不变、文案不变。
- `cmd/diffwalk/main.go` 新增 `checkTopLevelRef`：首个位置参数既不是可解析引用（`git.Repository.IsRef`）也不是已知子命令（如拼错的 `commet`）时，报 diffwalk 自身的 `unknown subcommand or ref` 错误并给出近似子命令建议，退出码 2，不再让 git 的 `ambiguous argument ... unknown revision` 与 git usage 泄露到 stderr；与子命令同名的真实分支/标签仍作为 base ref 接受。
- 更新 `terminal-ui`、`cli-help` spec 与 README 说明。

## Impact

临时提示仅颜色变化（文案、显示优先级、3 秒消失、状态栏三段布局、页面 Status 与确认提示颜色不变）；首个位置参数的非法引用改为 diffwalk 自身错误，其余合法引用/分支行为不变。
