# Design

## 决策

- 参考：VS Code 通知中心（error/warning/info）、JetBrains 状态消息、gh CLI 的 `!` 警告与 `✓` 成功语义、Neovim `echohl` 组。
- 分类集中在 `noticeColor(text string) string`（model 上的方法，使用当前主题）：按顺序匹配错误 → 警告 → 成功 → 默认 Body。匹配用 `strings.Contains` 的关键字与 `strings.HasPrefix` 的前缀；文案本身不修改。
- 复用主题已有语义色：错误 `Deleted`、警告 `Modified`、成功 `Added`、信息 `Body`。mono 主题这些字段为空，`fg` 退化为纯文本。
- 确认取消提示（`delete cancelled`、`ignore generation cancelled`）归入警告（琥珀），与“操作未执行”语义一致。
- `statusBarText` 的返回文本不变，只改第二个返回值；`scaffoldLinesMode` 已用 `fg(statusColor, status)` 渲染，无需改布局。

- 首个位置参数先校验：`git.Repository.IsRef` 用 `rev-parse --verify --quiet <name>^{commit}` 判断是否为合法引用；不是时用 `suggestNearest` 对顶层子命令名单给建议，输出 `unknown subcommand or ref: "<arg>"` 并退出 2。仓库存在同名分支时该分支优先作为 base ref，避免误伤合法引用。

## 边界

- 不改页面 Status/确认提示的颜色与优先级。
- 不改 notice 文案、TTL 或三段布局/裁剪逻辑。
- 不改 CLI 输出颜色；不改合法 base/head 引用的比较逻辑。
