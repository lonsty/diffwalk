# Design

## 决策

- 参考：lazygit 红色确认条、k9s 危险确认、GitHub destructive action 确认、VS Code 二次确认对话框。
- 徽章：确认态把左侧模式徽章设为 `confirm`。危险类动作（删除评论、批量删除）用 `theme.Deleted` 红色；非破坏类（写 ignore 配置、编辑器丢弃、编辑器退出）用 `theme.Modified` 琥珀色。徽章渲染复用 `footerBadge` 的方括号粗体结构，颜色按确认类别传入。
- 主区：问句使用 `theme.Deleted`（危险）或 `theme.Modified`（普通）警示色，后面紧跟确认键键帽（bold Body）与弱化 Faint 的 `confirm · <tail>`，纯文本与既有提示逐字一致：
  - `delete comment? d confirm · any other key cancel`
  - `delete 3 comments? d confirm · any other key cancel`
  - `write default ignore config? I confirm · any other key cancel`
  - `discard unsaved comment? Esc confirm · any other key keep editing`
  - `quit diffwalk? Ctrl+C confirm · any other key keep editing`
- 结构化来源：`confirmKind.parts()` / `confirmParts()` 返回问句、确认键、tail 三段，渲染器直接使用三段，不解析显示文本；`prompt()` 由三段拼出。
- `statusBarText` 仍返回完整纯文本（供测试与裁剪逻辑使用），样式由 `scaffoldLinesMode` 在确认态下用专用渲染函数生成；不改变 `footerLine` 的布局算法，只在入参处替换 main 与 badgeLabel/颜色。
- mono 主题：不加颜色，保留粗体键帽。

## 边界

- 不改确认状态机、确认键、取消键与取消 notice。
- 不改页面 Hint/Tail、帮助键表、CLI。
- 不改窄终端裁剪优先级（徽章、tail 优先，主区裁剪）。

- 确认提示改为结构化三段（`confirmKind.parts()` / `confirmParts()` 返回问句、确认键、tail），不再解析显示文本；`confirmMain` 渲染问句（警示色）+ 确认键（粗体 Body 键帽）+ `confirm · <tail>`（Faint），纯文本与 `confirmPrompt()` 逐字一致。
