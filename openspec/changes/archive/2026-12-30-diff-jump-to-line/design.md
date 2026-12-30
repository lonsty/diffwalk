# Design

## 状态

```go
// diffState 新增
jumpOpen  bool
jumpInput string // digits typed so far, at most 6
```

- `textInputKind()` 在 `case pageDiff:` 中先判 `m.jumpOpen` 返回 `inputDiffJump`，再判 `m.searchMode`。
- `blurTextInput()`：`case inputDiffJump: m.jumpOpen = false; m.jumpInput = ""`。
- `activeModal()` 已经通过 `textInputActive()` → `modalTextInput`，无需改动；`handleKey` 的 `modalTextInput` 分支调用 `applyTextInput`。
- `resetTransient()` 归零 `jumpOpen/jumpInput`；`closeDiff`（调用 resetTransient）、`openDiff`、`diffReload`、`diffStartSearch` 显式清空。

## 键与输入

- `diffStartJump(k string)`: `m.jumpOpen = true; m.jumpInput = ""; m.searchMode = false`（保持已有 query 不清？清 search 不必要；只确保输入优先级）。返回 nil cmd。
- `applyDiffJumpKey(k string)`：
  - `esc`: 关闭并清空。
  - `enter`: 若 `jumpInput == ""` 关闭并清空；否则 `n, _ := strconv.Atoi(m.jumpInput)`；关闭并清空；`m.jumpToLine(n)`。
  - `backspace`: 去掉最后一个字符。
  - `0`-`9` rune：若 len < 6 追加。
  - 其他：消费并忽略（保持在输入态）。
- `jumpToLine(n int)`:
  - 若 `n <= 0` 或 `len(m.diffLines) == 0`：提示 `line N is not in this diff` 返回。
  - 先扫 `diffMeta`：`!continuation && new == n` 命中；否则扫 `!continuation && old == n`（优先 new）。
  - 命中：`m.diffCur = m.logicalLine(i)`；`m.ensureDiffCursorVisible(m.diffVisibleRows())`；`m.setNotice("")`。
  - 未命中：`m.setNotice("line " + itoa(n) + " is not in this diff")`。

## 页脚与提示

- diffPage.Badge: 在 `diffOutdatedActive` 之后、`diffSearching` 之前加 `case m.jumpOpen: return "line " + m.jumpInput`（空时为 `"line"`）。
- diffPage.Hint: 最前加 `if m.jumpOpen { return m.hintGroupItems(hint("jump-type"), hint("jump-backspace"), hint("jump-apply"), hint("jump-cancel")) }`。
- keymap footer-only：`jump-type`（HintKey "type", Short "line number"）、`jump-backspace`（"⌫", "delete"）、`jump-apply`（"⏎", "jump"）、`jump-cancel`（"esc", "cancel"）。
- keymap 主表：`{ID: "diff-goto-line", HelpSec: secDiff, ReadmeSec: rmDiff, Keys: ":", ReadmeKeys: "`:`", Long: "jump to a line by file line number (new side first, then old side)", Usage: true, Ctx: ctxDiff, Bindings: []keyBinding{bindKey(model.diffStartJump, ":")}}`。

## 测试

- `diff_jump_test.go`：`:` 后键入 "3" Enter → diffCur 指向 new 3 对应行（用 unifiedLines）；old 侧命中（TWO 行 new 2 / old 2；构造只 old 匹配的行）；多行/continuation 归一化；不存在行号提示；Esc 取消保持光标；空 Enter 取消；输入 "a1b2" 只接受数字；搜索输入态按 `:` 不打开跳转（输入字符）；editor 打开时 `:` 进文本；badge 文本 `line 1`；hint 含 `line number`/`jump`；关闭/重载后 jumpOpen 清除。
- 更新 `keymap_dispatch_test.go` 的 ctxDiff 键列表加入 `":"`。
