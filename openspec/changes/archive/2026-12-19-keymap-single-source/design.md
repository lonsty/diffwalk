# Design

## Context

键位文案分散在 `internal/ui/pagespec.go`（页脚 hint 闭包中的字面量）、`internal/ui/help.go`（`helpLines` 的手写行）、`cmd/diffwalk/main.go`（`usage` 常量里的 keys 段）与 `README.md`（`## Keys` 表格）。页脚与帮助页的键名形式也不统一（页脚 `⏎`/`Space`/`s/t`，帮助 `⏎ l →`/`space`/`s t`），导致同一动作的描述无法自动保持一致。

## Goals / Non-Goals

**Goals:**
- 一张键位表作为键位文案的唯一数据源，页脚、帮助页、`--help`、README 全部由它派生。
- 键位表内的键位 ID 唯一，页脚引用的 ID 若缺失会在测试/运行中立即暴露。
- 统一 `m` 键及其相关的 outdated 模式称谓，不再出现 `reattach` 称呼。

**Non-Goals:**
- 不改变任何按键的实际行为或分发逻辑。
- 不改页脚布局（状态栏重构是后续独立 change）。
- 不把鼠标命中区域与键位表绑定（仍由页面声明与布局计算负责）。

## Decisions

### 一张 `keyEntry` 表
`internal/ui/keymap.go` 定义 `keyEntry`：`ID`、`Sections []string`（帮助页/README 中出现的分区，空表示仅用于页脚上下文）、`Keys`（帮助/README/`--help` 中的键名列）、`HintKey`（页脚键帽形式，空则回退 `Keys`）、`Short`（页脚短说明，空表示不用于页脚）、`Long`（帮助/README/`--help` 的完整说明）、`Note`（空键名的续行说明）、`Usage`（是否出现在 `--help`）。

选择一张平表而不是按页拆多张表：
- 同一动作在多个分区出现时（如 `move`、`?`）可共享一个条目；
- 页脚只关心 `HintKey + Short`，帮助/`--help`/README 只关心 `Keys + Long`，读取方式按用途区分，不用为展示层复制数据。

备选：让帮助页继续手写、仅页脚引用表——不够，帮助页与 `--help` 的 `m` 称谓仍会漂移。

### 页脚按 ID 取条目
`pagespec.go` 中的 hint 闭包不再写 `m.keyHint("i", "comment")`，改为 `m.hintFor("diff-comment", ...)`（上下文动态文案用 `m.hintDesc(id, desc)`，如 tree 的 `show hidden` / `hide hidden`）。`hintFor` 对未知 ID panic，测试中的每次 `View`/`Hint` 调用即覆盖校验。保留 `keyHint` 作为格式化函数。

### 帮助页与 `--help` 由表生成
- `helpLines()` 按分区顺序遍历表，`row(e.Keys, e.Long)`；分区顺序与现有帮助页一致：tree、repo picker、ref picker、diff、comment editor、claude sessions、mouse、common，再附仓库状态图例（非键位，保持现状）。
- `ui.KeymapUsageText()` 导出生成 `--help` 的键位段；`main.go` 的 `usage` 常量删掉手写键位段，打印时拼接 `ui.KeymapUsageText()`。

### README 由测试校验
在 README 的 `## Keys` 中放 `<!-- keymap:start -->` / `<!-- keymap:end -->` 标记，标记之间由表生成的 Markdown 表格填充；`TestReadmeKeymapUpToDate` 比较生成结果与 README 内容，不一致即失败；设置环境变量 `UPDATE_README=1` 时重写该段。这样 README 与键位表在 CI 中保持同步，且不需要额外生成脚本。

## Risks / Trade-offs

- **帮助页行数增加**（加入 arrow move 行与 common 行）→ 帮助页可滚动，且测试不依赖固定行数；可接受。
- **`--help` 输出变长** → 由表中 `Usage` 标记控制；首版将帮助页所有条目纳入 `--help`，保持与 `?` 一致的完整键位清单。
- **`hintFor` panic** → 属于编程错误；测试覆盖了所有页面的 hint 渲染路径，可在合入前暴露。
- **README 生成格式变化** → README 现有 `## Keys` 中的说明文字迁入表的 `Long`，保持语义不变；鼠标段保留原有要点。
