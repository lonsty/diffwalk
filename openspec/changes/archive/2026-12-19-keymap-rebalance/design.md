# Design

## Context

- `updateTree`：`case "i"` 设置 `pendingConfirm = confirmIgnoreConfig`，`case "u"` 调用 `jumpNextUnreviewed()`，`case "s"/"t"` 打开 picker。
- `updateDiff`：没有 `s`/`t` 分支（diff 页 header 渲染 `s`/`t` 键帽，`layout.go` 的 `chipKeycap`）。
- `updateReattachKey`：`case "s", "tab"` 下一条、`case "S", "shift+tab"` 上一条；`}`/`{` 在普通 diff 是评论导航，在 outdated 模式没有绑定。
- `updateRepoPicker`：只有 `tab`/`space` 折叠当前目录，没有全展开/全折叠。
- `keymap.go`：`tree-source-target` 缺少 `Short`/`HintKey`，但 `treePage.Hint` 调用 `hintFor("tree-source-target")`，因此页脚只显示加粗的 `s t` 无说明。
- picker 关闭路径：`finishPick()` 设 `m.cur = pageTree`；取消路径由 `backStep` 设 `m.cur = pageTree`；都落在 tree，符合 `c` 的“返回 tree”约定。

## Goals / Non-Goals

**Goals:**
- diff 页 `s`/`t` 打开 picker（与 tree 相同，结束后在 tree）。
- outdated 跳过改为 `}`/`{`，移除 `s`/`S`/`Tab`/`shift+tab` 分支与文案。
- tree 未审阅跳转 `n`/`N`（下/上，循环），移除 `u`。
- tree 忽略配置 `I`（二次确认提示与 confirmKey 同步），移除 `i`。
- repo picker 支持 `shift+down` 全展开、`shift+up` 全折叠。
- `tree-source-target` 补 `Short: "refs"`/`HintKey: "s/t"`，并在 `keymap_single_source_test.go` 增加守卫：任何被 hint 使用的 keymap ID 必须 `Short != ""`；直接从 `Hint` 测试收集所有 hint 输出检查无空描述不现实，改为检查所有带 `Short` 的条目都有 `HintKey` 或 `Keys`（已有）以及在 `TestKeymapHintIDsResolve` 中对每页 hint 断言无“只有键帽”的片段：通过一个导出/测试辅助 `hintIDsForPage` 或直接检查 `keymapByID["tree-source-target"].Short != ""`。更结构化的做法：新增测试遍历所有 `keymap` 中 `HintKey != ""`（即页脚条目）的项，断言 `Short != ""`；并列出各页 `Hint` 引用的 ID 常量（本 change 中已知的），对 `tree-source-target` 断言有 Short。

**Non-Goals:**
- 不引入键位可配置/配置文件（本 change 只改默认表）。
- 不改 keymap dispatch 架构（下一 change `keymap-driven-dispatch`）。
- 不改 picker 的 `s`/`t` 语义（在 picker 内切到另一端 picker）。

## Decisions

### 1. diff 页 `s`/`t`
在 `updateDiff` 加 `case "s": return m.openPicker(targetSource)` / `case "t": return m.openPicker(targetHead)`。`openPicker` 已重置瞬态并切到 `pagePicker`；确认走 `finishPick` → tree，取消走 `backStep` → tree。outdated 模式内 `s`/`t` 会被 `updateReattachKey` 消费（不再跳过），不再触发 picker。

备选：`openPicker` 记录来源页并在取消时返回 diff —— 会与 `c` 的返回 tree 行为分叉，且 diff 在 reload 后要重新加载，复杂度高；不采用。

### 2. outdated 跳过键 `}`/`{`
`updateReattachKey` 将 `case "s", "tab"` 改为 `case "}"`，`case "S", "shift+tab"` 改为 `case "{"`。keymap 中 `outdated-skip` 的 `HintKey` 改为 `}`、`Short: "next"`，新增 `outdated-prev` `HintKey: "{"`、`Short: "prev"`；帮助/README 的 `diff-outdated` Long 更新为 `}`/`{`。

### 3. tree 未审阅跳转 `n`/`N`
`updateTree`：`case "n": m.jumpUnreviewed(1)`，`case "N": m.jumpUnreviewed(-1)`；`jumpNextUnreviewed` 改为接受方向参数，向前/向后循环；删除 `case "u"`。keymap `tree-next-unreviewed` 改为 `Keys: "n N"`，`ReadmeKeys: "`n` / `N`"`，`Long: "jump to the next / previous unreviewed file (wraps)"`。

注意：tree 页 `n`/`N` 与 diff 页 `n`/`N`（搜索命中）同义（下一个/上一个目标），无冲突。

### 4. tree 忽略配置 `I`
`updateTree`：`case "i"` → `case "I"`；`confirmIgnoreConfig.confirmKey()` 返回 `"I"`，`prompt()` 文案中 `i confirm` → `I confirm`；`keymap.go` `tree-ignore` Keys `I`、ReadmeKeys `` `I` ``，Long 不变；空状态提示文案中的 `i generate...`（`emptyTreeLines`）改为 `I generate...`。

### 5. repo picker 全展开/折叠
`updateRepoPicker` 增加 `case "shift+down": expandAllRepo(true)`、`case "shift+up": expandAllRepo(false)`，遍历 `rps.tree` 设置 `Expanded` 并 `refreshRows()`，`rps.cursor` 经 `refreshRows` clamp。keymap `repo-expand-all` 新增条目 `Keys: "shift+↓ shift+↑"`，`Long: "expand all / collapse all"`。

### 6. tree-source-target 页脚描述
`keymap.go`：`tree-source-target` 增加 `HintKey: "s/t", Short: "refs"`，并直接用于 tree idle hint（保持现有位置）。新增单源测试：所有 `keymap` 中 `HintKey != ""` 的条目必须 `Short != ""`。

## Risks / Trade-offs

- [测试大量断言旧键位] `keymap_test.go`、`outdated_test.go`、`reattach_mouse_test.go`、`comment_counts_test.go`、`ignore_ui_test.go`、`tree_filter_test.go` 使用 `s`/`S`/`Tab`/`u`/`i` 操作用例 → 逐个更新为 `}`/`{`/`n`/`N`/`I`。
- [outdated 模式内 `s`/`t` 现在无动作] 明确为意图内：模式内只允许模式键。
- [tree 的 `i` 移除后无动作] 明确为意图内（`i` 在 diff 是评论，tree 不提供评论）。

## Migration Plan

apply 后跑全量测试/vet；`UPDATE_README=1` 重生成 README；归档并 squash 合入 master。
