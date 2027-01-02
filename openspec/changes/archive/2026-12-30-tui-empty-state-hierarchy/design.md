# Design

## 决策

- 参考：GitHub / VS Code 空状态（标题 + 弱化原因 + 动作）、lazygit/k9s 空面板、Linear 搜索无结果。
- 共享构造 `emptyStateBlock(headColor, head, detail, actions string) []string`：
  - head: `bold(fg(headColor, head))`；
  - detail: `fg(theme.Dim, detail)`；
  - actions: 以 `" · "` 切分 token，每个 token 在第一个空格处切成键与说明，键用 `bold(fg(theme.Body, key))`，说明用 `fg(theme.Faint, desc)`；纯文本与输入串逐字一致（空格数量不变），空 actions 不输出第三行；
  - 每行 `trimWidth(..., width)`（宽 2 时也不溢出）。
- 不新增第 4 行、不加分隔线：现有测试（`checkCenteredEmptyBlock`、`assertVerticallyCentered(...,3,...)`、`view_tree_bounded_test`）把普通页空态块当作 3 行并校验居中；保持 3 行契约。
- 帮助页无匹配说明保留 `wrapTextLines`：对纯文本先换行再着色（避免对带 ANSI 的行换行）；动作行用 `emptyStateWrappedActions` 逐个 token 换行并按宽度拼接 ` · `（放不下时 ` · ` 留在上一行末尾），键帽保持粗体 Body、其余 Faint。
- 评论空态补动作行 `esc back`（仍 3 行，只列评论页真正绑定的键）；评论无匹配为标题 + 说明 + 动作（说明: `comments match path, text and author; !term excludes`，状态过滤/输入态/双过滤各有对应说明，动作保持现有 hint 文案）。
- diff 加载失败块头行保留 `theme.Deleted` 错误语义色，其余空态统一 Accent。
- ref picker 空列是窄列单行提示，保持单行 Dim 不变。

## 边界

- 不改任何文案、键名、页脚 hint、keymap、README 键表（`TestPageHintsByteStable` 与 README 同步测试不受影响）。
- 不改页面框架高度、滚动范围、鼠标坐标映射。
- monochrome 主题仅保留粗体，不输出颜色 SGR。
