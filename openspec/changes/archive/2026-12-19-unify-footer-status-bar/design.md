# Design

## Context

- 框架：`layout.go scaffold()` 由页面声明 `pageSpec`（`Title/Right/Quick/Hint/Tail/Status/View/Keys/Hover/Mouse`）驱动；`statusBarText()` 硬编码判断 `pendingConfirm`、`editor.confirmDiscard`、`reattachID`/`hasPreAttach`，再取页面 `Status` 与 `notice`，否则显示 `spec.Hint(m)`；`keyHint(keys, desc)` 用粗体主体色键名 + 暗色说明，各页 `Hint` 拼 `hintGroup(...)`，`Tail` 放右侧统计，`bar()` 拼接。
- 现状问题：`statusBarText()` 对 outdated 模式/预挂载硬编码长句并拼接 `reattachSummary()`（含摘要），导致模式内 notice 被覆盖或与摘要拼接；`m` 在 diff 页 Hint 中是 `reattach`，但功能是 outdated 处理；帮助/README 称谓不一致；上下文提示与页面声明分离，后续模式易继续堆在框架里。
- 各页面现有 Hint 主按键：tree（`↑↓ ⏎ Space a c s/t ?`）、diff（`↑↓ i m y Y ?` + editor/search/mode 上下文）、picker（`↑↓ Tab / ⏎ s/t esc`）、repo（`↑↓ ⏎ Tab r ? q`）、claude（`↑↓ ⏎ r esc`）、help（`esc`/`↑↓`）。
- 主题：`Body/Dim/Faint/Accent` 等颜色在 `style.go`；`modeBadge` 提供 `[2-dot]` 徽标风格；已有 `fg/bgc/bold`。

## Goals / Non-Goals

**Goals:**

- 建立统一的底部状态栏模型：`Status`（错误/加载，语义色）> `notice`（临时提示，主体色，自动消失）> 上下文 hint（模式/输入态，键帽式）> 空闲 hint（键帽式），右侧 `Tail` 始终保留。
- 所有上下文/模式提示由页面声明提供并复用同一键帽渲染，移除 `statusBarText()` 中对 diff 模式的硬编码分支。
- 修正 `m` 键称谓（`outdated`），统一状态栏/信息卡的职责分工：信息卡展示评论内容，状态栏只展示紧凑模式标签 + 键帽提示 + 临时结果。

**Non-Goals:**

- 不改动快捷键功能、鼠标命中逻辑、模式状态机、持久化与数据模型。
- 不引入新的第三方依赖或新的页面；不改变页面框架高度和正文布局。
- 不改变 `notice` 3 秒语义与错误/加载优先级。

## Decisions

### 1. 统一底部状态栏模型

在 `layout.go` 引入显式的 footer 解析顺序，保持现有 `pageSpec` 兼容并新增可选的上下文 hint 回调：

- `pageSpec.ContextHint func(m model) string`（或由 `Hint` 自身在上下文态返回键帽文本，与现有 editor/search 做法一致；推荐扩展 `Hint` 直接返回上下文文本，因为 diff 的 editor/search 已经在 `Hint` 内处理；但 `statusBarText()` 中模式判断需移除，模式/预挂载/确认态交给 diff 的 `Hint`）。
- `statusBarText()` 收敛为纯优先级函数：
  1. `pendingConfirm`（确认弹窗，主体色）
  2. `editor.confirmDiscard`
  3. 页面 `Status`（错误/加载，语义色）
  4. `m.notice`（临时提示，主体色，自动过期）
  5. 页面 `Hint(m)`（上下文或空闲键帽文本；框架原样显示）
- 这样模式中的临时提示（`skipped c1` 等）优先于模式键帽提示显示 3 秒，然后自动回到键帽提示——与所有页面一致。
- 为保持“模式标签”信息：把紧凑模式标签并入 diff 的上下文 hint 文本左侧（如 `outdated 1/2 · c1`，用 `Body`/`Dim` 样式），或利用 `Status` 返回模式标签（但 Status 只在无 notice 时显示，适合作为模式标签）。**决定**：模式标签与键帽提示统一由 diff 的 `Hint(m)` 生成，状态栏不硬编码；`Tail` 仍由 diff 页面提供（评论数/outdated 计数/位置），避免重复。

### 2. diff 页上下文 hint

- 空闲：`↑↓ move  i comment  m outdated  y export  Y send  ? help`（`m` 的说明改 `outdated`；键帽格式当前 `keyHint` 默认）。
- outdated 模式非预挂载：`outdated 1/2 · c1  ↑↓ move  ⏎ attach  s skip  x resolve  d delete  Esc cancel`（`outdated i/n · cX` 用 `modeBadge`/粗体，后续键帽复用 `keyHint`；不展示评论摘要，信息卡已有）。
- 预挂载：`pre-attach 1/2 · c1  ⏎ attach  Esc cancel`（或 `outdated 1/2 · c1 · pre-attach`）。
- 确认删除：`d confirm  other cancel`（`pendingConfirm` 提示优先，或 diff hint 返回确认键帽；沿用 `pendingConfirm` 的 `statusBarText` 第一优先级显示 `delete comment? d confirm · any other key cancel`，diff hint 同时给出键帽）。
- editor/search 保持现有键帽。
- 模式摘要函数 `reattachSummary()` 可简化为位置标签（去掉正文摘要）；信息卡/预览卡负责正文展示。

### 3. 视觉与布局

- 所有 hint 通过 `keyHint`/`hintGroup` 渲染（键名粗体 Body，说明 Dim，组间两空格）；模式标签用 `fg(Dim/Faint)` 或 `modeBadge` 风格（`outdated 1/2`），与 header 的 `[2-dot]` 徽标一致。
- `bar()` 保持左侧 hint + 右侧 `Tail`（文件统计、评论计数、位置 `N/M`）；窄终端先裁剪左侧说明文字，保留键帽与右侧计数；`statusBarText()` 临时提示与错误也走 `bar()`。
- 各页面迁移：确保 `Hint` 在上下文态（tree header `n` 输入、diff editor/search/outdated/预挂载、确认态）返回键帽文本；`statusBarText()` 不再出现页面特判（仅全局 `pendingConfirm`/`editor.confirmDiscard` 可保留或一并移入声明——**决定**：确认态提示仍由框架以 `pendingConfirm.prompt()` 显示，因为它跨页面且与输入屏蔽强耦合；`editor.confirmDiscard` 移到 diff 的 `Hint` 或保留在框架，保持最小改动：保留全局确认态，移除 reattach/outdated 特判）。

### 4. 文案与帮助

- `pagespec.go` diff 空闲 hint：`m outdated`。
- `help.go`：diff 节 `m` 行保持 `process outdated comments: Enter reattach, s/Tab skip, x resolve, d delete`，补充鼠标操作行（已存在）与状态栏说明；`--help` 同步。
- `README.md` 更新 `m outdated` 与状态栏描述。
- `comment.go` `setOutdatedNotice` 文案 `N comment(s) outdated · m outdated`（替代 `m reattach`），测试同步。

### 5. 兼容性与迁移

- `pageSpec` 不新增必填字段，已有页面声明无需结构变更；仅修改各页 `Hint` 文案与 diff 上下文分支。
- 删除 `statusBarText()` 中 `reattachID`/`hasPreAttach` 分支后，模式状态栏改由 diff `Hint` 输出，测试需更新（现有 `TestReattachModeFlow`、`TestOutdatedMode*`、`TestPreAttach*` 断言状态栏文本/页脚提示）。

## Risks / Trade-offs

- [模式中 notice 与键帽提示竞争] → 由统一优先级 `notice > hint` 处理；notice 3 秒后自动恢复键帽提示，符合各页一致体验。
- [窄终端下模式标签+键帽过长] → 模式标签只保留 `outdated 1/2 · c1`，不拼接摘要/原行标签/鼠标说明（这些在信息卡/预览卡/帮助页）；`clip` 保证不溢出。
- [删去 `statusBarText` 特判影响确认态] → 确认态（`pendingConfirm`、`editor.confirmDiscard`）保留框架优先级，仅移除 reattach/outdated 特判；`pendingConfirm` 提示与模式确认态同时存在时确认提示优先。
- [测试广泛更新] → 批量更新涉及状态栏文案的断言，新增统一 footer 优先级单测覆盖各页面与模式。

## Open Questions

（无）
