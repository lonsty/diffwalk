# Design

## 布局类型与环境

```go
type diffLayout int
const (
    layoutAuto diffLayout = iota // width >= 150 -> side-by-side
    layoutUnified                // always unified
    layoutSplit                  // always --side-by-side
)
```

- `parseDiffLayout(s string) (diffLayout, bool)`：仅接受 `auto`/`unified`/`split`（trim+lower），未知返回 false（不提供未文档化别名）。
- `Options.Layout diffLayout`；`OptionsFromEnv` 读取 `DIFFWALK_LAYOUT`，未知值回退 `layoutAuto`。`DefaultOptions` 的 Layout 为零值 `layoutAuto`。
- `diffState` 增加 `layout diffLayout`；`New` 从 `opts.Layout` 初始化。
- `deltaArgs(width int, themeName string, layout diffLayout) []string`：原有逻辑保留，仅把 `if width >= 150` 换成 `if layout == layoutSplit || (layout == layoutAuto && width >= 150) { args = append(args, "--side-by-side") }`。`renderWithDelta(raw, width, theme, noColor, layout)` 透传。
- 两个调用点捕获局部 `layout := m.layout`（不能事后读 `m`，闭包异步执行）。

## 键位与重渲染

- keymap.go 增加 `{ID: "diff-layout", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: "s", ReadmeKeys: "`s`", HintKey: "s", Short: "layout", Long: "cycle diff layout: auto / unified / split", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffLayoutKey, "s")}}`。
- `diffLayoutKey`：`m.layout = m.layout.next()`。若 `m.diffRaw != ""` 且 `m.diffShowing()` 返回 `m.rerenderCmd()`；若 `diffRaw == ""` 且 `m.diffLoading || m.diffErr != ""`（加载在途或上次失败），置 `diffLoading=true`、清 `diffErr` 后返回 `m.loadCmdModeOpt(m.diffPath, m.diffOpened, false)` 重发当前加载（`diffGen` 递增使旧结果失效，不重算 outdated）；其余情况（非 diff 页或无加载可重发）返回 nil，仅切换状态。同步修正 spec：加载中按 `s` reset 在途请求并按新布局重新加载。
- 标题 badge：`diffPage.TitleSegs` 已有 `{text: m.modeBadge(m.compareLabel()), raw: true, badge: true}`；新增 `{text: m.modeBadge(m.layout.label()), raw: true, badge: true}`。`fitPageTitle` 在多个 badge 放不下时从右侧逐个丢弃（先丢布局 badge），保留 compare badge 的既有窄屏存活行为；宽度足够时两个 badge 都显示，测试断言宽标题含 `[2-dot]` 与 `[auto]`、窄标题保留 `[2-dot]`。
- 页脚 idle hint 增加 `hint("diff-layout")`（在 diff-send / diff-help 附近），README/help 由 keymap 表生成。

## 切换后的状态保持

- `applyDiffLoaded`：`m.diffCur = m.logicalLine(clamp(m.diffCur, 0, max(0, len(m.diffLines)-1)))`，再 `rebuildDiffDisplay` + `ensureDiffCursorVisible` + `refreshSearch(true)`。unified→split 行号会变，`logicalLine` 会把光标映射到最近的可评论逻辑行；测试断言切换后光标仍在该文件合法范围内、搜索命中数一致、折叠状态不变。
- side-by-side 下 `parseDiffMeta` 通过 `┆│` 行首探测；delta 在窄宽也会输出 side-by-side，`parseSideBySideMeta` 用 `width/2` 定位中线，测试覆盖 width=80 的强制 split（delta 真实输出）；没有 delta 时回退 raw unified，布局仅影响 delta 参数。

## 文档

- README 配置表新增 `DIFFWALK_LAYOUT` 行；「f switches...」段落补充 `s` 与 auto/unified/split 说明；keys 块通过 `UPDATE_README=1 go test ./internal/ui -run TestReadmeKeymapUpToDate` 重新生成。
- `--help` usageTail 环境变量说明新增 `DIFFWALK_LAYOUT`（满足 `--help 环境变量说明完整性` 需求思路；该需求只强制 DIFFWALK_HOME，但保持文档一致）。
- 主 spec 同步：diff-viewer 的「异步 diff 加载与渲染」保持不变（仍满足）；新增 requirement 描述布局切换与 DIFFWALK_LAYOUT；terminal-ui 键位表由 keymap 自动进入帮助页/README。

## 测试

- `diff_layout_test.go`：
  - `parseDiffLayout`/`OptionsFromEnv` 对 auto/unified/split/未知/大小写/空值的解析。
  - `deltaArgs` 三态 × width(80/160)：auto 仅在 >=150 加 `--side-by-side`；unified 永不加；split 恒加；其余 flags 不变。
  - `diffLayoutKey` 循环 auto→unified→split→auto；有 `diffRaw` 时返回非 nil cmd 且 `diffLoading` 置 true、gen 递增，执行 cmd 得到 `diffLoadedMsg`；无 raw 时返回 nil 并已切换状态。
  - 真实 delta（若安装）窄宽强制 split 输出的 `parseDiffMeta` 有 commentable 行、`commentCard` 锚点一致；否则跳过。
  - 标题含 `[auto]`，按 s 后 `[unified]`、`[split]`；页脚 idle hint 含 `layout`。
  - 切换后 `diffCur` 合法、`searchHits` 数量不变、`foldedComments` 保留。
  - `fitPageTitle` 窄预算先丢布局 badge、保留 compare badge；宽预算两者都保留。
  - 加载中/失败状态按 `s` 重发 `loadCmdModeOpt(..., false)` 且 `diffGen` 递增、清错误。
  - 模态隔离：编辑/搜索/outdated 模式下 `s` 不触发切换（`KeyMsg{'s'}` 进编辑器或搜索串）。
