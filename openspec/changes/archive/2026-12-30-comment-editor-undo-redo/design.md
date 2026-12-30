# Design

## 数据结构

```go
type editorSnapshot struct {
    lines          []string
    curLine, curCol int
}

// commentEditor 新字段
undo []editorSnapshot
redo []editorSnapshot
typingGroup bool // 上一次修改是连续键入且中间没有边界
```

- `snapshot()`：复制 `lines` 切片（字符串不可变，仅复制头）与光标。
- `pushUndo(groupTyping bool)`：若 `groupTyping && e.typingGroup` 则跳过（合并）；否则 push `snapshot()` 到 `undo`，超过 200 丢弃最旧；清空 `redo`；设置 `typingGroup = groupTyping`。
- `endTyping()`：`typingGroup = false`（在移动键、换行、删除、撤销/重做、保存/取消后调用）。
- 各修改函数入口：`insertRunes`/`insertString`（仅实际插入时）走 `pushUndo(true)`（粘贴多行也作为一个键入组直到边界？`insertString` 内部调用 insertNewline/insertRunes，需要内部不重复 push：把快照放在最高层 public 函数——`insertString` 先 pushUndo(true) 再调用内部 `insertStringRaw`；`handleKey` 的 KeyRunes/Space/粘贴都经 `insertRunes`/`insertString`，由它们各自入口负责一次 pushUndo）。`insertNewline` 单独由 Shift+Enter/Ctrl+J 调用时 pushUndo(false)。`backspace`/`deleteForward`/`deleteRange` 相关（deleteWordBackward/Forward/killToLineStart/End）各自在入口 pushUndo(false)；`deleteRange` 不自己 push（被上层调用），但 `deleteForward`/`backspace` 直接调；实际封装：给每个对外修改方法加 `pushUndo`，内部实现抽取为 `xxxRaw`。`yank` 调 `insertString`——为避免二次 push，`yank` 用 `insertStringRaw` 且入口 pushUndo(false)。
- `undo()` / `redo()`：空栈 no-op；push 当前到对侧栈；恢复；`endTyping()`。

## 键位与解码

- `handleKey`：
  ```go
  case tea.KeyCtrlZ:
      if msg.Alt { e.redo() } else { e.undo() }
  ```
- `keys.go` `keyFromCSI` 的 ctrl 分支：`if ctrl && shift && code == 'z' { return tea.KeyMsg{Type: tea.KeyCtrlZ, Alt: true}, true }`（放在普通 ctrl 映射前，仅 z；其他 ctrl+shift 保持现状）。
- keymap：
  - `{ID: "editor-undo", HelpSec: secEditor, ReadmeSec: rmEditor, Keys: "ctrl+z", ReadmeKeys: "`Ctrl+Z`", Long: "undo the last edit (consecutive typing is one step)", Usage: true}`
  - `{ID: "editor-redo", HelpSec: secEditor, ReadmeSec: rmEditor, Keys: "ctrl+shift+z", ReadmeKeys: "`Ctrl+Shift+Z`", Long: "redo the undone edit (needs a terminal that reports Ctrl+Shift+Z separately)", Usage: true}`

## 测试

`editor_test.go`：直接构造 `commentEditor` 或经 model 按键测试（现有 editor_test 辅助）。覆盖：
- 键入三步 → 一次 Ctrl+Z 恢复全部；再按一次回到空。
- 移动光标后键入 → 独立步。
- Shift+Enter 换行各自一步；Backspace/Delete/Ctrl+W/Ctrl+U/Ctrl+K/Ctrl+Y 各自可撤销。
- Ctrl+Z 后 Ctrl+Shift+Z 恢复；再输入清空 redo。
- 栈上限 200（循环 250 次修改后撤销次数 = 200）。
- 空栈 Ctrl+Z/no-op 不 panic；dirty 判断与 orig 在撤销回原文本后 false。
- `keys_test.go`：`\x1b[122;6u` 解出 `KeyCtrlZ`+Alt。
- keymap 文档一致性（UPDATE_README 后 TestReadmeKeymapUpToDate 通过）。
