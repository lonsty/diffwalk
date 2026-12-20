# Design

## Context

`pageTitle(segs...)` 生成带 ANSI 样式的整条标题字符串，`renderHeaderWithTitle` 用 `clip(hl.title, max(0, w-rbw-2))` 统一从右侧截断。窄宽度下尾部 `[N-dot]` 徽标被切掉。页面使用 `pageTitleSeg{text, body, raw}` 声明各段，其中 `raw` 用于预着色的模式徽标。

## Goals / Non-Goals

- 目标：标题超宽时先牺牲统计/详情段，保留页面上下文与模式徽标。
- 非目标：不改动右侧 ref chips 的布局与点击区间；不改动 `--help`/readme。

## Decisions

- 给 `pageTitleSeg` 增加 `badge bool` 标记（模式徽标），`pageTitle` 保留现有签名与样式输出。
- 页面声明增加 `TitleSegs func(model) []pageTitleSeg`；各页面的 `Title` 统一指向 `segsTitle`，由同一组 `TitleSegs` 调用 `pageTitle` 生成完整标题，避免正文重复计算。模式徽标段标记 `badge: true`，diff 模式标签标记 `fixed: true`（整体丢弃而非截断）。
- `renderHeaderWithTitle(title)` 先取 `budget = w - rbw - 2`：`vw(title) <= budget` 时直接使用传入的完整标题；否则若声明了 `TitleSegs` 调用 `fitPageTitle(title, budget)`：完整放得下直接返回；否则重建标题——保留第一段与 `badge` 段，先截断 `body` 详情段（用 `ansi.Truncate` 加 `…`，宽度与 `vw` 一致），再省略 `default` 统计段与 `fixed` 段（整段丢弃）；若即使第一段加徽标也放不下，回退为 `clip` 后的第一段。
- `computeHeaderFor` 计算快捷按钮预算时仍按完整标题宽度（与既有行为一致），标题裁剪只发生在渲染处。

## Risks / Trade-offs

- 测试里断言标题包含完整统计（宽终端）不受影响；窄终端断言需更新为新裁剪顺序。
