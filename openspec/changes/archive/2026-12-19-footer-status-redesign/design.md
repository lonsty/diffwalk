# Design

## Context

当前状态栏（`internal/ui/layout.go` 的 `scaffold`）只有一个扁平行：左侧是 `statusBarText()` 反馈（确认提示/丢弃提示/页面状态/临时提示）或页面声明的 `Hint`，右侧是页面声明的 `Tail`，用 `m.bar(left, right)` 拼接。`Hint` 里已经混入了模式标签（如 diff 页 outdated 模式 `outdated c1 1/2` + 键帽提示、tree 的 `type n` 输入态），所以模式、反馈、键位提示、位置四类信息挤在主区一段文本里。

已有页面声明契约（`pageSpec`）包含 `Hint`、`Tail`、`Status`，`page-spec` spec 要求框架不硬编码具体页面模式。三处现存要求（统一底部状态栏反馈 / 键帽式键位提示 / outdated 模式状态栏）描述了优先级与文案，但只有两段布局。

## Goals / Non-Goal

**Goals:**
- 状态栏改为三段：`[模式徽章] [主区: 反馈或键帽提示] [右侧: tail]`，三段独立列宽，互不覆盖。
- 模式徽章由页面声明提供（新增可选 `Badge func(m model) string`），空闲为空；outdated 模式、搜索输入态、header 快速栏输入态、评论编辑器/确认态有徽章时显示。
- 模式标签从键帽提示文本中拆出：outdated 模式的 `outdated cX i/n`、header 输入态的 `type n`、搜索输入态的标签进入徽章，主区只保留键帽提示与临时提示。
- 保留全部既有优先级与文案契约、临时提示 3 秒过期、错误/加载语义色与右侧位置读数。
- 新增布局测试覆盖徽章/主区/tail 的位置与裁剪。

**Non-Goals:**
- 不改变任何键位行为、异步流程或持久化。
- 不新增主题色字段（徽章复用现有 `Dim`/`Body`/`Accent` 与 `SelBg` 等已有色）。
- 不改 header 区（title、ref chips、quick bar）。

## Decisions

### 三段布局用宽度预算，而非简单拼接
`bar()` 现在是「右侧先占，左侧裁剪」。三段式需要三段都保持可见：先量出徽章宽度 `bw` 与右侧 `tw`，主区可用宽度 `mw = width - bw - tw - gaps`；若 `mw` 过小（例如窄终端），按优先级让主区先收缩到最小值，右侧位置区与徽章保留（徽章可截断到最小可见宽度）。实现为 `footerLayout{width, badge, main, tail}` 纯函数（返回渲染后的行），便于单测；`scaffold` 调用它。

备选：直接 `badge + " " + main + " " + tail` 再 `clip` 整行——会在窄屏把右侧位置读数裁掉，违背「右侧位置读数保持可见」的既有要求。

### 模式徽章来源：页面声明新增 `Badge`
`pageSpec` 新增可选字段 `Badge func(m model) string`，由页面按状态返回徽章纯文本（如 `outdated c1 1/2`、`search`、`input`、`edit`、`discard?`）。框架负责把徽章放进左侧并施加统一样式（如 `[label]` 或底色块），不在框架里写死页面模式判断——延续 `page-spec` 的「声明驱动」约束。
- 确认提示与编辑器丢弃确认仍由 `statusBarText()` 处理（它们的文案在主区显示，优先级最高），徽章区在确认期间可继续显示模式徽章；确认提示本身不在徽章中重复。
- `outdated` 模式的 `outdated cX i/n` 从 diff 页 `Hint` 闭包里移到 `Badge`；`Hint` 只保留键帽提示。
- 搜索输入态：`/` 输入时徽章显示 `search`；`headerEditing` 时徽章显示 `input`（取代原先键帽里的 `type n`？保留主区键帽 `type n overwrites ⏎ apply esc cancel` 以兼容现有 hint 断言——徽章显示 `input`，键帽提示不变）。
- 帮助覆盖层：`helpPageSpec` 继承底层的 `Badge`（沿用 `base.Badge`），与右块/Chips 的继承方式一致。

### 保持 `Hint` 与 `Tail` 签名
不改 `pageSpec.Hint` / `Tail` 的签名，减少测试与页面声明改动；只有 diff 页的 outdated hint 闭包改为不再前缀 `outdated cX i/n`，那些标签在 `Badge` 返回。既有测试 `TestOutdatedModeFooterHints` 等断言 hint 含 `attach skip resolve delete cancel`，仍通过；`TestReattachModeFlow` 断言 hint 包含 `"outdated c1 1/1"` 与 `"cancel"`——这类测试需同步改为断言徽章，或在徽章文案保留 `outdated c1 1/1`。见 Migration Plan。

## Risks / Trade-offs

- **现有测试断言 hint 含模式标签**：`outdated_test.go`、`comment_counts_test.go`、`reattach_mouse_test.go` 等会检查 `pageSpec().Hint(m)` 含 `outdated c1 1/1` 等 → 把断言改为检查 `m.pageSpec().Badge(m)`（或渲染后的 footer 行），保留其余键帽断言。
- **窄终端裁剪切到主区** → footerLayout 的优先级测试覆盖最小宽度与 80/40 列。
- **徽章样式变化导致颜色断言失败** → 徽章用现有 `theme.Dim`/`theme.Body`，`stripANSI` 文本断言不变。
- **`helpPageSpec` 继承 Badge 时底层无 Badge** → nil 安全，徽章为空。

## Migration Plan

1. `pageSpec.Badge` 字段 + 各页 Badge 实现（只有 diff 页有非空徽章）。
2. `footerLayout` 纯函数替换 `scaffold` 中 hintLine 组装 + `statusBarText` 保持优先级不变。
3. diff 页 Hint 闭包去掉模式标签前缀；outdated 模式 Badge 返回 `outdated cX i/n`。
4. 更新受影响测试的标签断言为 Badge/渲染行断言，并新增 `footer_layout_test.go`。
5. 全量 `go test ./...` 与 preview 渲染确认。
