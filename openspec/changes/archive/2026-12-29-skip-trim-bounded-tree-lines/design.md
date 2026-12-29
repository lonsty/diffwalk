# Design

- `scaffoldLines` 目前流程：展开嵌入换行 → 补齐/截断到 `bodyH` 行 → 每行 `trimWidth(ln, m.width)` → 状态栏/页眉/页脚拼装。
- 新增 `scaffoldLinesNoTrim`：相同流程但跳过每行 `trimWidth`（仍展开换行与补齐行数）。`scaffoldLines` 调用共用的内部实现 `scaffoldLinesMode(lines, trim bool)`，`viewTree` 传 `trim=false`。
- `viewTree` 产出的行：`treeRootLine(w)`（两个分支都 `trimWidth` 后 `fill` 到 w 列）、`centerBlock` 空状态行（是否可能超宽？`emptyStates` 行由 `centerLines`/短文案组成，但长文案在窄宽度可能超宽——需要确认！`emptyTreeLines` 在 filter 模式下包含 `no files match "<filter>"`，filter 可能很长，`centerBlock` 不一定裁剪。为安全，viewTree 的 `emptyTreeLines` 路径仍走原 trim；或 `scaffoldLinesNoTrim` 只在无空状态时使用。简单做法：`viewTree` 中空状态行也先 `trimWidth`，或给 `centerBlock` 输出逐行 `trimWidth`。检查 `centerBlock` 实现后再定。）
- `renderRow` 末尾：`line := b.StringPadded(width); if b.Width() > width { line = trimWidth(line, width) }`。`b.Width()` 是构造时按 token 累加的宽度（`widthOf` 口径），与 `trimWidth` 判断口径一致；若宽度已满足则完全等同旧输出。
