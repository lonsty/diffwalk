# Design

## Context

`scaffoldLines(lines []string)` 在补齐/限宽后返回 `header + "\n" + rule + "\n" + strings.Join(lines, "\n") + "\n" + rule + "\n" + hintLine`。`renderHeaderWithTitle`、`rule`、`hintLine` 各自返回字符串；`strings.Join` 再分配 body 串；`+` 链又多次分配中间串。

## Goals / Non-Goals

**Goals:** 一个预分配 builder 一次写出完整帧，去掉 body 的中间串与 `+` 链中间分配；输出逐字节一致。

**Non-Goals:** 不改行限宽、补齐逻辑与页眉/页脚内容；不改 `renderHeaderWithTitle`/`rule`/`footerLineMode`。

## Decisions

- 在处理 `lines` 的 `trimWidth` 循环里顺便累计 `bodyLen += len(trimmed)`，预分配 `Grow(len(title) + len(hintLine) + bodyLen + bodyH + 2*(m.width+16))` 之类的估计值（不会导致溢出或错误，只是减少扩容）。
- 写入顺序：header、`\n`、rule、`\n`、每行（行间 `\n`，不写尾随 `\n` 后再写 body 结尾的 `\n`——原实现是 `Join` 后加 `\n`，需要精确匹配：`header+"\n"+rule+"\n"+joined+"\n"+rule+"\n"+hintLine`。逐行写时在每行后（包括最后一行）写 `\n` 即可精确等于 `joined + "\n"`；但当 `lines` 为空时 `strings.Join` 得 `""`，原串为 `"\n"`（即 header+"\n"+rule+"\n"+""+"\n"+rule+...），逐行写 0 行后仍需写一个 `\n`。注意 `bodyH >= 1` 且补齐逻辑保证 `len(lines)==bodyH >= 1`，所以不会为空；但为了保险按“每行之后写 `\n`”处理即可，因为 bodyH 恒 >= 1）。
- 校验：测试对比新旧实现的输出字节，含窄宽、选中/悬停、嵌入换行、bodyH 最小 1 的情况。

## Risks / Trade-offs

- [byte 等价] 仅把 `Join lines` 换成逐行 `WriteString(ln); WriteByte('\n')`，语义等价于 `strings.Join(lines,"\n")+"\n"`（当 `len(lines)>0`）；`bodyH>=1` 由 `bodyHeight()` 保证最小 1 且补齐分支覆盖。
- [预分配估计] 估计偏小只导致一次扩容，不影响正确性。
