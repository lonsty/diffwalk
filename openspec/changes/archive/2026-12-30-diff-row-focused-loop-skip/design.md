# Design

- `applyBg(line, bg)`：
  - `open := sgrBgOpen(bg); if open == "" { return line }` 不变。
  - 新增 `if strings.IndexByte(line, '\033') < 0 {` 快路径：`var b strings.Builder; b.Grow(len(open)+len(line)+len("\033[49m")); b.WriteString(open); b.WriteString(line); b.WriteString("\033[49m"); return b.String()`。
  - 否则走现有循环（逐字节拷贝普通字节、处理 CSI m/K、其余 CSI 原样写出、最后写 `\033[49m`）。
  - 快路径与旧实现一致性：旧循环对无 ESC 行从不进入 CSI 分支，`b.WriteByte(line[i])` 逐字节拷贝（完整保留 UTF-8），循环结束写 `\033[49m`；故输出为 `open+line+"\033[49m"`。
- 测试：`refApplyBg` 复制旧实现；覆盖 `""`、`"hello"`、含空格/tab、`"中文 🚀 alpha"`、长行；含 ESC 但非 CSI 的行（如 `"a\x1bXb"`）验证仍走慢路径且一致；`\x1b[31m`、`\x1b[0m`、`\x1b[0K` 等维持现测试。
- 性能：大多数选中行来自 delta 输出（含 ESC），快路径主要惠及测试/纯文本行与无颜色主题（NO_COLOR 下 delta 不输出颜色时全部行无 ESC，收益明显）。benchmark 用无 ESC 行与含 ESC 行分别测量。
